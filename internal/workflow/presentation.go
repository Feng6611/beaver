package workflow

import (
	"context"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/Feng6611/beaver/internal/model"
	"github.com/Feng6611/beaver/internal/report"
)

// Preserve every finding, including those outside the supported edit boundary.
func (s Service) PreparePath(ctx context.Context, snap Snapshot) (Plan, error) {
	p := Plan{}
	if snap.Report.ScanStatus != "partial" {
		var err error
		p, err = s.PrepareFix(ctx, snap, FixOptions{Only: map[string]bool{"links": true, "path": true}})
		if err != nil {
			return Plan{}, err
		}
	}
	matched := map[ActionID]bool{}
	manual := PlanGroup{Title: "Manual review"}
	for i, f := range snap.Report.Findings {
		covered := false
		for _, g := range p.Groups {
			if covered {
				break
			}
			for _, v := range g.Rows {
				if matched[v.ID] {
					continue
				}
				a := v.action
				if a.Action == "trash-path" && f.Kind == "path-broken-link" && a.Path == f.Path ||
					a.Action == "rc-disable-line" && a.Edit.Directory == f.Path && a.Edit.Reason == f.Kind && slices.Contains(f.SourceLocations, fmt.Sprintf(report.StaticPathSource, a.Path, a.Edit.Line)) {
					covered = true
					matched[v.ID] = true
					break
				}
			}
		}
		if covered {
			continue
		}
		reason := "No verified standalone zsh edit"
		switch f.Kind {
		case "path-broken-npm":
			reason = "Check npm package " + f.Owner
		case "path-broken-brew":
			reason = "Check the Homebrew installation"
		case "path-broken-link":
			reason = "Could not verify link identity"
		}
		if snap.Report.ScanStatus == "partial" {
			reason = report.IncompleteWriteScan
		}
		manual.Rows = append(manual.Rows, PlanRow{ID: ActionID(fmt.Sprintf("manual:%d", i)), Title: f.Path, Subtitle: f.Kind + " · " + f.Source, DisabledReason: reason, ReadOnly: true, Details: f.SourceLocations})
	}
	p.Groups = slices.DeleteFunc(p.Groups, func(g PlanGroup) bool { return len(g.Rows) == 0 })
	if len(manual.Rows) > 0 {
		p.Groups = append(p.Groups, manual)
	}
	return p, nil
}

func removalPreview(v *PlanRow) {
	a := v.action
	v.Recovery = "Reinstall via package manager"
	if len(a.Argv) > 0 && filepath.Base(a.Argv[0]) == "brew" {
		v.Recovery = "Reinstall with Homebrew · version may differ"
	} else if !a.Reversible {
		v.Recovery = "No undo · reinstall with npm"
	} else if a.Before.Version != "" {
		v.Recovery = "Try reinstalling " + a.Before.Version + " via npm"
	}
	if a.Before.Version != "" {
		v.Details = append(v.Details, "Installed version "+a.Before.Version)
	}
	v.Details = append(v.Details, "Reference checks are limited. Project and script use may be missed.")
}

// ReviewRows predicts resolution after the entire selection, including when
// several selected installations supply the same executable.
func ReviewRows(rows []PlanRow, r model.Report) []PlanRow {
	removed := map[string]bool{}
	for _, v := range rows {
		if v.action.Action == "uninstall-unit" {
			removed[v.UnitID] = true
		}
	}
	if len(removed) == 0 {
		return rows
	}
	for i := range rows {
		v := &rows[i]
		if !removed[v.UnitID] {
			continue
		}
		v.Details = slices.Clone(v.Details)
		for _, t := range r.Tools {
			affected := false
			next := ""
			for _, c := range t.Copies {
				if removed[c.UnitID] {
					affected = affected || c.UnitID == v.UnitID
					continue
				}
				if c.OnPath && next == "" {
					next = c.Path
				}
			}
			if !affected {
				continue
			}
			if next == "" {
				next = "no match on PATH"
			}
			v.Details = append(v.Details, "Expected after selection · "+t.Name+" → "+next)
		}

	}
	return rows
}

func updateSource(snap Snapshot, id string) (string, string) {
	for _, u := range snap.Report.Units {
		if u.ID != id {
			continue
		}
		switch u.Kind {
		case "brew-formula", "brew-cask":
			if snap.Managers.Brew != "" && (!strings.HasPrefix(u.Root, "/usr/local/") || strings.HasPrefix(snap.Managers.Brew, "/usr/local/")) && (!strings.HasPrefix(u.Root, "/opt/homebrew/") || strings.HasPrefix(snap.Managers.Brew, "/opt/homebrew/")) {
				return "brew:" + snap.Managers.Brew, ""
			}
		case "npm-global":
			prefix, _, ok := strings.Cut(u.Root, "/lib/node_modules/")
			if ok && snap.Managers.NPM[prefix] != "" {
				return "npm:" + prefix, ""
			}
		case "nvm-node":
			return "", report.NvmUpdate
		default:
			return "", "Updates unavailable for " + u.Kind + " · use the original installer"
		}
		return "", "No verified package manager for " + u.Root
	}
	return "", "Installation unavailable in the current inventory. Rescan before updating."
}

// MatchesRequestedUpdate prefers the units that own a known command. Package names remain usable
// when there is no command by that name in the inventory.
func MatchesRequestedUpdate(names []string, r model.Report, u model.Update) bool {
	for _, name := range names {
		if name == u.UnitID {
			return true
		}
		i := slices.IndexFunc(r.Tools, func(t model.Tool) bool { return t.Name == name })
		if i < 0 {
			if name == u.Name {
				return true
			}
			continue
		}
		if slices.ContainsFunc(r.Tools[i].Copies, func(c model.Copy) bool { return c.UnitID == u.UnitID }) {
			return true
		}
	}
	return false
}
