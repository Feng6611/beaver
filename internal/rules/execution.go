package rules

import (
	"cmp"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/Feng6611/beaver/internal/model"
	messages "github.com/Feng6611/beaver/internal/report"
)

type Removal struct {
	Target, Unit string
	All          bool
}

func Targets(r model.Report, command string) map[string]bool {
	targets := map[string]bool{}
	for _, t := range r.Tools {
		if command == "" || command == t.Name {
			for _, c := range t.Copies {
				targets[c.UnitID] = true
			}
		}
	}
	return targets
}

func RemovalActions(r model.Report, m model.Managers, request Removal) []model.Action {
	targets := Targets(r, request.Target)
	assessments := AssessUnits(r)
	out := []model.Action{}
	for _, u := range r.Units {
		if !targets[u.ID] || request.Unit != "" && u.ID != request.Unit {
			continue
		}
		a := assessments[u.ID]
		explicit := request.All || request.Unit != ""
		if !a.HasPrimary || a.Running || a.Protected ||
			a.KeptReason != "" && !(explicit && a.Active && a.KeptReason == messages.UnitUsed) ||
			!explicit && (a.Active || len(a.WouldLose) != 0) ||
			explicit && slices.ContainsFunc(a.WouldLose, func(s string) bool { return s != request.Target }) {
			continue
		}
		if !explicit && (a.Action == nil || a.Action.Action != "uninstall") {
			continue
		}
		argv := removalArgv(u, m)
		if len(argv) == 0 {
			continue
		}
		decision := a.Active || a.NeedsDecision || len(a.Impacts) > 0
		action := model.Action{
			UnitID: u.ID, Path: u.Root, Action: "uninstall-unit", Argv: argv,
			Before: unitBefore(r, u), Risk: "low", Decision: decision, TakesWithIt: a.Impacts,
			Copies: actionCopies(u), Evidence: UnitEvidence(r, u), Reasons: removalReasons(r, u),
		}
		slices.Sort(action.TakesWithIt)
		if decision {
			action.Risk, action.RequiresTTY = "high", true
		}
		undo := append([]string{}, argv...)
		switch u.Kind {
		case "brew-formula", "brew-cask":
			undo[1] = "install"
		case "npm-global":
			undo[3] = "install"
			undo[5] += "@" + action.Before.Version
		}
		action.Undo = model.Undo{Action: "restore-unit", Argv: undo}
		action.Reversible = true
		action.Command = messages.ActionCommand(argv)
		out = append(out, action)
	}
	return out
}

func removalArgv(u model.InstallUnit, m model.Managers) []string {
	switch u.Kind {
	case "brew-formula", "brew-cask":
		if m.Brew != "" {
			if strings.HasPrefix(u.Root, "/usr/local/") && !strings.HasPrefix(m.Brew, "/usr/local/") ||
				strings.HasPrefix(u.Root, "/opt/homebrew/") && !strings.HasPrefix(m.Brew, "/opt/homebrew/") {
				return nil
			}
			return []string{m.Brew, "uninstall", "--" + strings.TrimPrefix(u.Kind, "brew-"), u.OwnerDetail}
		}
	case "npm-global":
		prefix, _, ok := strings.Cut(u.Root, "/lib/node_modules/")
		if ok && m.NPM[prefix] != "" && u.Root == filepath.Join(prefix, "lib", "node_modules", u.OwnerDetail) {
			return []string{m.NPM[prefix], "--prefix", prefix, "uninstall", "--global", u.OwnerDetail}
		}
	}
	return nil
}

func removalReasons(r model.Report, u model.InstallUnit) []string {
	reasons := []string{}
	for _, t := range r.Tools {
		for _, c := range t.Copies {
			if c.UnitID != u.ID {
				continue
			}
			if c.Resolution == "active" && !slices.Contains(reasons, messages.LevelNames["active"]) {
				reasons = append(reasons, messages.LevelNames["active"])
			}
			for _, ref := range c.References {
				reason := messages.ReasonReferenced + " " + ref.Location
				if !slices.Contains(reasons, reason) {
					reasons = append(reasons, reason)
				}
			}
		}
	}
	slices.Sort(reasons)
	return reasons
}

func unitBefore(r model.Report, u model.InstallUnit) model.Before {
	out := model.Before{Path: u.Root}
	for _, t := range r.Tools {
		for _, c := range t.Copies {
			if c.UnitID != u.ID || c.Version == nil || c.RuntimeComponent {
				continue
			}
			if out.Version != "" && out.Version != *c.Version {
				return model.Before{Path: u.Root}
			}
			out.Version = *c.Version
		}
	}
	return out
}

func actionCopies(u model.InstallUnit) []model.UnitCopy {
	out := append([]model.UnitCopy{}, u.Copies...)
	for i := range out {
		out[i].ID = "" // Ordinals are presentation-only and shift after uninstall.
	}
	slices.SortFunc(out, func(a, b model.UnitCopy) int { return cmp.Compare(a.Path, b.Path) })
	return out
}

func Digest(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }

// UnitEvidence captures version, resolution, references, and descendant facts
// without relying on unstable copy IDs or the order of evidence discovery.
func UnitEvidence(r model.Report, u model.InstallUnit) string {
	facts := []string{}
	for _, t := range r.Tools {
		for _, c := range t.Copies {
			if c.UnitID != u.ID && !strings.HasPrefix(c.RealPath, u.Root+"/") {
				continue
			}
			c.ID, c.SameFileAs = "", ""
			c.References = append([]model.Reference{}, c.References...)
			c.TakesWithIt = append([]string{}, c.TakesWithIt...)
			c.RunningPIDs = append([]int{}, c.RunningPIDs...)
			slices.Sort(c.RunningPIDs)
			slices.Sort(c.TakesWithIt)
			slices.SortFunc(c.References, func(a, b model.Reference) int {
				return cmp.Or(cmp.Compare(a.Kind, b.Kind), cmp.Compare(a.Location, b.Location), cmp.Compare(a.Detail, b.Detail))
			})
			data, _ := json.Marshal(c)
			facts = append(facts, string(data))
		}
	}
	slices.Sort(facts)
	return Digest([]byte(strings.Join(facts, "\n")))
}
