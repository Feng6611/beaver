package workflow

import (
	"context"
	"errors"
	"fmt"
	"github.com/Feng6611/beaver/internal/apply"
	"github.com/Feng6611/beaver/internal/model"
	"github.com/Feng6611/beaver/internal/report"
	"github.com/Feng6611/beaver/internal/rules"
	"github.com/Feng6611/beaver/internal/scan"
	"github.com/Feng6611/beaver/internal/update"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

type Service struct {
	Config scan.Config
	Engine apply.Engine
	Argv   []string
}

func (s Service) Inventory(ctx context.Context) (Snapshot, error) {
	if err := ctx.Err(); err != nil {
		return Snapshot{}, err
	}
	records, err := s.Engine.History()
	if err != nil {
		return Snapshot{}, err
	}
	cfg := s.Config
	cfg.Why = ""
	cfg.TraceShell = false
	cfg.RepairedPaths = map[string]bool{}
	for _, e := range records {
		if e.Status == "done" && e.Action == "rc-disable-line" && e.Undo.Action == "restore-rc" {
			if p := rules.RCPath(e.Undo.Original, cfg.Home); p != "" {
				cfg.RepairedPaths[p] = true
			}
		}
	}
	r := scan.Scan(cfg)
	if err := ctx.Err(); err != nil {
		return Snapshot{}, err
	}
	return Snapshot{Report: r, Managers: scan.Managers(cfg, r), History: records, Usage: ReadShellUsage(cfg.Home), Timestamp: time.Now()}, nil
}

func shortSource(kind string) string {
	switch {
	case kind == "brew-cask":
		return "cask"
	case strings.HasPrefix(kind, "brew"):
		return "brew"
	case strings.HasPrefix(kind, "npm"):
		return "npm"
	case strings.HasPrefix(kind, "nvm"):
		return "nvm"
	case strings.HasPrefix(kind, "pip"):
		return "pip"
	case kind == "mas":
		return "mas"
	default:
		if kind == "" {
			return "other"
		}
		return kind
	}
}

type planner func(model.Report, model.Managers) []model.Action

func (s Service) refresh(p planner) apply.Refresh {
	return func(a model.Action) (model.Action, apply.Managers, error) {
		r := scan.Scan(s.Config)
		m := scan.Managers(s.Config, r)
		if r.ScanStatus == "partial" {
			return model.Action{}, m, fmt.Errorf("%w %s", apply.ErrChanged, report.IncompleteWriteScan)
		}
		for _, v := range p(r, m) {
			if v.Action == a.Action && v.UnitID == a.UnitID && v.Path == a.Path && v.Edit.Line == a.Edit.Line {
				return v, m, nil
			}
		}
		return model.Action{}, m, apply.ErrChanged
	}
}
func (s Service) removals(r model.Report, m model.Managers, req rules.Removal) []model.Action {
	var out []model.Action
	for _, a := range rules.RemovalActions(r, m, req) {
		if !apply.Allowed(a.Action, a.Argv, m) || !apply.Allowed(a.Undo.Action, a.Undo.Argv, m) {
			continue
		}
		if filepath.Base(a.Argv[0]) == "brew" {
			origin, blocked := update.BrewOrigin(s.Config, a.Argv)
			if blocked != "" {
				continue
			}
			a.Undo.Origin = origin
		}
		a = update.GuardNpmUndo(s.Config.FS, r, m, a)
		out = append(out, a)
	}
	return out
}
func row(a model.Action, refresh apply.Refresh) PlanRow {
	id := ActionID(a.Action + ":" + a.UnitID + ":" + a.Path)
	if a.Action == "rc-disable-line" {
		id = ActionID(fmt.Sprintf("%s:%d", a.Path, a.Edit.Line))
	}
	title := a.Command
	if a.Action == "rc-disable-line" {
		title = fmt.Sprintf("%s %s:%d", a.Action, report.ActionCommand([]string{a.Path}), a.Edit.Line)
	}
	if title == "" {
		title = a.UnitID
	}
	return PlanRow{ShellEdit: a.Action == "rc-disable-line", ID: id, Title: title, Details: append(append([]string{}, a.Reasons...), a.TakesWithIt...), Risk: a.Risk, Reversible: a.Reversible, Eligible: true, UnitID: a.UnitID, action: a, refresh: refresh}
}
func (s Service) PrepareFix(ctx context.Context, snap Snapshot, opts FixOptions) (Plan, error) {
	if err := ctx.Err(); err != nil {
		return Plan{}, err
	}
	if snap.Report.ScanStatus == "partial" {
		return Plan{}, errors.New(report.IncompleteWriteScan)
	}
	p := Plan{verify: s.verifyUnit, engine: s.Engine, argv: s.Argv, Groups: []PlanGroup{{Title: report.TUISectionBrokenLinks}, {Title: report.TUISectionPathLines}, {Title: report.TUISectionRedundantUnits}}}
	if opts.Target == "" && (len(opts.Only) == 0 || opts.Only["links"]) {
		links := func(r model.Report, _ model.Managers) []model.Action {
			var actions []model.Action
			for _, f := range r.Findings {
				if f.Kind != "path-broken-link" {
					continue
				}
				identity := s.Engine.LinkIdentity(f.Path)
				if identity == "" {
					continue
				}
				actions = append(actions, model.Action{UnitID: f.Path, Path: f.Path, Before: model.Before{Path: f.Path}, Action: "trash-path", Command: report.ActionCommand([]string{"trash-path", f.Path}), Evidence: identity, Risk: "low", Reversible: true})
			}
			return actions
		}
		for _, a := range links(snap.Report, snap.Managers) {
			v := row(a, s.refresh(links))
			for _, f := range snap.Report.Findings {
				if f.Path == a.Path && f.Kind == "path-broken-link" {
					v.Details = []string{"Broken target · " + f.Source, "Move link to Trash"}
					break
				}
			}
			p.Groups[0].Rows = append(p.Groups[0].Rows, v)
		}
	}
	rp := func(r model.Report, m model.Managers) []model.Action {
		return s.removals(r, m, rules.Removal{Target: opts.Target})
	}
	if len(opts.Only) == 0 || opts.Only["units"] {
		for _, a := range rp(snap.Report, snap.Managers) {
			v := row(a, s.refresh(rp))
			removalPreview(&v)
			p.Groups[2].Rows = append(p.Groups[2].Rows, v)
		}
	}
	if opts.Target == "" && (len(opts.Only) == 0 || opts.Only["path"]) {
		rc := func(r model.Report, _ model.Managers) []model.Action {
			return rules.RCActionList(r, s.Config.FS.ReadFile, s.Config.Home, "")
		}
		for _, a := range rc(snap.Report, snap.Managers) {
			p.Groups[1].Rows = append(p.Groups[1].Rows, row(a, s.refresh(rc)))
		}
	}
	if len(opts.Only) == 0 || opts.Only["units"] {
		for _, a := range rules.PlanFor(snap.Report, opts.Target) {
			if !slices.ContainsFunc(p.Groups[2].Rows, func(x PlanRow) bool { return x.UnitID == a.UnitID }) {
				v := row(a, nil)
				v.Eligible = false
				v.ReadOnly = true
				v.DefaultSelected = false
				v.DisabledReason = report.TUIUnsupportedUnit
				p.Groups[2].Rows = append(p.Groups[2].Rows, v)
			}
		}
	}
	return p, nil
}
func (s Service) PrepareRemove(ctx context.Context, snap Snapshot, name string, opts RemoveOptions) (Plan, error) {
	if err := ctx.Err(); err != nil {
		return Plan{}, err
	}
	if snap.Report.ScanStatus == "partial" {
		return Plan{}, errors.New(report.IncompleteWriteScan)
	}
	if len(opts.Targets) > 0 {
		batch := Plan{verify: s.verifyUnit, engine: s.Engine, argv: s.Argv, force: opts.Force}
		seen := map[string]bool{}
		for _, t := range opts.Targets {
			if t.Unit == "" || t.Name == "" {
				return Plan{}, errors.New("Missing selected installation")
			}
			if seen[t.Unit] {
				continue
			}
			seen[t.Unit] = true
			one, err := s.PrepareRemove(ctx, snap, t.Name, RemoveOptions{Unit: t.Unit, Force: opts.Force})
			if err != nil {
				return Plan{}, err
			}
			if len(one.Groups[0].Rows) != 1 {
				return Plan{}, errors.New("Selected installation changed. Rescan before removal.")
			}
			batch.Groups = append(batch.Groups, one.Groups...)
		}
		return batch, nil
	}
	req := rules.Removal{Target: name, Unit: opts.Unit, All: true}
	pfn := func(r model.Report, m model.Managers) []model.Action { return s.removals(r, m, req) }
	actions := pfn(snap.Report, snap.Managers)
	targets := rules.Targets(snap.Report, name)
	p := Plan{verify: s.verifyUnit, engine: s.Engine, argv: s.Argv, force: opts.Force, Groups: []PlanGroup{{Title: fmt.Sprintf(report.TUITitleRemove, name)}}}
	for _, u := range snap.Report.Units {
		if !targets[u.ID] || opts.Unit != "" && opts.Unit != u.ID {
			continue
		}
		i := slices.IndexFunc(actions, func(a model.Action) bool { return a.UnitID == u.ID })
		v := PlanRow{ID: ActionID("uninstall-unit:" + u.ID + ":" + u.Root), Title: u.ID, Subtitle: u.Root, UnitID: u.ID, DisabledReason: report.TUIUnsupportedUnit}
		v.ReadOnly = true
		if a, ok := snap.Report.UnitAssessments[u.ID]; ok {
			if a.KeptReason != "" {
				v.DisabledReason = a.KeptReason
			}
			if a.Running {
				v.DisabledReason = "Running · quit first"
			}
			if slices.ContainsFunc(a.WouldLose, func(cmd string) bool { return cmd != name }) {
				v.DisabledReason = "Shared installation · removing it would also drop other commands"
			}
			if len(a.WouldLose) > 0 {
				v.Details = append(v.Details, "Would lose on PATH · "+strings.Join(a.WouldLose, ", "))
			}
		}
		if i >= 0 {
			v = row(actions[i], s.refresh(pfn))
			removalPreview(&v)
			v.Details = append(v.Details, actions[i].Command)
			v.Title = u.ID
			v.CommandName = name
			v.Subtitle = u.Root

			if v.Risk == "high" {
				v.RequiresForce = true
				v.RequiresTypedID = u.ID
			}
		}
		p.Groups[0].Rows = append(p.Groups[0].Rows, v)
	}
	if opts.All {
		assessment := rules.AssessUnits(snap.Report)
		slices.SortStableFunc(p.Groups[0].Rows, func(a, b PlanRow) int {
			if assessment[a.UnitID].Active == assessment[b.UnitID].Active {
				return 0
			}
			if assessment[a.UnitID].Active {
				return 1
			}
			return -1
		})
	}
	return p, nil
}
func (s Service) PrepareUpgrade(ctx context.Context, snap Snapshot, opts UpgradeOptions) (Plan, error) {
	if err := ctx.Err(); err != nil {
		return Plan{}, err
	}
	if snap.Report.ScanStatus == "partial" {
		return Plan{}, errors.New(report.IncompleteWriteScan)
	}
	source := ""
	if opts.Unit != "" {
		var reason string
		source, reason = updateSource(snap, opts.Unit)
		if reason != "" {
			return Plan{}, errors.New(reason)
		}
	}
	managers := snap.Managers
	targets := map[string]Target{}
	reasons := map[string]string{}
	if len(opts.Targets) > 0 {
		managers = model.Managers{NPM: map[string]string{}}
		for _, t := range opts.Targets {
			if t.Unit == "" {
				return Plan{}, errors.New("Missing selected installation")
			}
			targets[t.Unit] = t
			key, reason := updateSource(snap, t.Unit)
			if reason != "" {
				reasons[t.Unit] = reason
				continue
			}
			if prefix, ok := strings.CutPrefix(key, "npm:"); ok {
				managers.NPM[prefix] = snap.Managers.NPM[prefix]
			} else {
				managers.Brew = snap.Managers.Brew
			}
		}
	}
	result, err := update.Check(s.Config, s.Engine, snap.Report, managers, opts.Live, false, source)
	if err != nil {
		return Plan{}, err
	}
	if result.Status == "partial" {
		return Plan{}, fmt.Errorf("Update check incomplete · %s", strings.Join(result.SkippedSources, ", "))
	}
	p := Plan{verify: s.verifyUnit, engine: s.Engine, argv: s.Argv, Groups: []PlanGroup{{Title: report.TUISectionUpdates}, {Title: report.TUISectionBlockedUpdates}}}
	found := map[string]bool{}
	for _, u := range result.Updates {
		if len(targets) > 0 {
			if _, ok := targets[u.UnitID]; !ok || reasons[u.UnitID] != "" {
				continue
			}
			found[u.UnitID] = true
		}
		if opts.Unit != "" && u.UnitID != opts.Unit {
			continue
		}
		if len(targets) == 0 && opts.Unit == "" && !opts.All && len(opts.Names) == 0 && u.Blocked == "" && !u.DirectInstall() {
			continue
		}
		if len(opts.Names) > 0 && !MatchesRequestedUpdate(opts.Names, snap.Report, u) {
			continue
		}
		u := u
		a, ok := rules.UpgradeAction(u, snap.Report, snap.Managers, true)
		ok = ok && apply.Allowed(a.Action, a.Argv, snap.Managers)
		src := shortSource(u.Kind)
		v := PlanRow{ID: ActionID(u.Scope + ":" + u.UnitID), Title: u.Name, Subtitle: u.Current + " → " + u.Latest, UnitID: u.UnitID, DisabledReason: u.Blocked, Source: src, CurrentVersion: u.Current, LatestVersion: u.Latest, Change: u.Change}
		if ok {
			v = row(a, func(original model.Action) (model.Action, apply.Managers, error) {
				r := scan.Scan(s.Config)
				m := scan.Managers(s.Config, r)
				if r.ScanStatus == "partial" {
					return model.Action{}, m, apply.ErrChanged
				}
				fresh, e := update.Check(s.Config, s.Engine, r, m, true, false, update.Source(u, m))
				if fresh.Status == "partial" {
					return model.Action{}, m, apply.ErrChanged
				}
				if e != nil {
					return model.Action{}, m, e
				}
				for _, current := range fresh.Updates {
					if current.UnitID == u.UnitID && current.Scope == u.Scope {
						a, ok := rules.UpgradeAction(current, r, m, true)
						if ok {
							return a, m, nil
						}
					}
				}
				return model.Action{}, m, apply.ErrChanged
			})
			v.ID = ActionID(u.Scope + ":" + u.UnitID)
			v.Title = u.Name
			v.Subtitle = u.Path
			v.Details = []string{a.Command}
			if u.Kind == "npm-global" {
				v.Details = append(v.Details, report.NpmScriptsDisabled)
			}
			v.Source = src
			v.CurrentVersion = u.Current
			v.LatestVersion = u.Latest
			v.Change = u.Change

			if strings.HasPrefix(u.Kind, "brew-") {
				v.ObservedVersionNote = report.TUIBadgeObservedVersion
			}
			p.Groups[0].Rows = append(p.Groups[0].Rows, v)
		} else {
			if v.DisabledReason == "" {
				v.DisabledReason = "Update unavailable"
			}
			v.Subtitle = u.Path
			v.ReadOnly = true
			p.Groups[1].Rows = append(p.Groups[1].Rows, v)
		}
	}
	for _, t := range opts.Targets {
		if found[t.Unit] {
			continue
		}
		found[t.Unit] = true
		reason := reasons[t.Unit]
		if reason == "" {
			reason = "No update reported"
		}
		p.Groups[1].Rows = append(p.Groups[1].Rows, PlanRow{ID: ActionID("unavailable:" + t.Unit), UnitID: t.Unit, Title: t.Name, Subtitle: t.Unit, Source: shortSource(strings.SplitN(t.Unit, ":", 2)[0]), DisabledReason: reason, ReadOnly: true})
	}
	return p, nil
}
