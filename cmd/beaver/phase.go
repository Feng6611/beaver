package main

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"

	"github.com/Feng6611/beaver/internal/apply"
	"github.com/Feng6611/beaver/internal/model"
	"github.com/Feng6611/beaver/internal/report"
	"github.com/Feng6611/beaver/internal/rules"
	"github.com/Feng6611/beaver/internal/scan"
	"github.com/Feng6611/beaver/internal/update"
)

func (x execution) usage() int {
	fmt.Fprint(x.err, report.TODO_GlobalHelp)
	return 2
}

func (x execution) fail(err error) int {
	fmt.Fprintf(x.err, report.RuntimeError, report.SafeText(err.Error()))
	return 1
}

func runCLI(args []string, cfg scan.Config, x execution) int {
	if len(args) == 0 || args[0] == "--json" || args[0] == "--verbose" {
		args = append([]string{"doctor"}, args...)
	}
	removed := map[string]string{"clean": report.TODO_RemovedClean, "outdated": report.TODO_RemovedOutdated, "update": report.TODO_RemovedUpdate, "history": report.TODO_RemovedHistory}
	if hint := removed[args[0]]; hint != "" {
		fmt.Fprintln(x.err, hint)
		return 2
	}
	if len(args) == 2 && (args[1] == "--help" || args[1] == "-h") {
		helps := map[string]string{"list": report.TODO_HelpList, "why": report.TODO_HelpWhy, "fix": report.TODO_HelpFix, "remove": report.TODO_HelpRemove, "upgrade": report.TODO_HelpUpgrade, "undo": report.TODO_HelpUndo}
		if help := helps[args[0]]; help != "" {
			fmt.Fprint(x.out, help)
			return 0
		}
	}
	if args[0] != "--help" && args[0] != "-h" && args[0] != "--version" {
		records, err := x.engine.History()
		if err != nil {
			fmt.Fprintf(x.err, report.RuntimeError, report.SafeText(err.Error()))
			if args[0] == "history" || args[0] == "undo" || args[0] == "remove" ||
				(args[0] == "fix" || args[0] == "clean") && !slices.Contains(args[1:], "--plan") ||
				args[0] == "update" || args[0] == "upgrade" && slices.Contains(args[1:], "--apply") {
				return 1
			}
		}
		if args[0] == "doctor" || args[0] == "fix" {
			cfg.RepairedPaths = map[string]bool{}
		}
		for _, record := range records {
			if record.Status == "pending" {
				fmt.Fprintf(x.err, report.PendingHistory+"\n", record.ID, report.SafeText(record.Action))
			}
			if cfg.RepairedPaths != nil && record.Status == "done" && record.Action == "rc-disable-line" && record.Undo.Action == "restore-rc" {
				if dir := rules.RCPath(record.Undo.Original, cfg.Home); dir != "" {
					cfg.RepairedPaths[dir] = true
				}
			}
		}
	}
	switch args[0] {
	case "outdated":
		return x.outdated(cfg, args[1:])
	case "upgrade":
		return x.upgrade(cfg, args[1:])
	case "update":
		return x.interactiveUpdate(cfg, args[1:])
	case "history":
		return x.history(args[1:])
	case "undo":
		return x.undo(cfg, args[1:])
	case "fix":
		return x.fixCommand(cfg, args[1:])
	case "remove":
		return x.remove(cfg, args[1:])
	}
	return execute(args, x.out, x.err, cfg)
}

type planner func(model.Report, model.Managers) []model.Action

func refresh(cfg scan.Config, plan planner) apply.Refresh {
	return func(action model.Action) (model.Action, apply.Managers, error) {
		r := scan.Scan(cfg)
		if r.ScanStatus == "partial" {
			return model.Action{}, apply.Managers{}, fmt.Errorf("%w %s", apply.ErrChanged, report.IncompleteWriteScan)
		}
		m := scan.Managers(cfg, r)
		for _, candidate := range plan(r, m) {
			if candidate.Action == action.Action && candidate.UnitID == action.UnitID && candidate.Edit.Line == action.Edit.Line {
				return candidate, m, nil
			}
		}
		return model.Action{}, m, fmt.Errorf("%w %s", apply.ErrChanged, report.SafeText(action.UnitID))
	}
}

func (x execution) scan(cfg scan.Config) (model.Report, bool) {
	r := scan.Scan(cfg)
	if r.ScanStatus == "partial" {
		fmt.Fprintln(x.err, report.IncompleteWriteScan)
		for _, reason := range r.SkippedSources {
			fmt.Fprintln(x.err, report.SafeText(reason))
		}
		return r, false
	}
	return r, true
}

type removalAssessment struct {
	actions []model.Action
	blocked map[string]string
}

func assessRemoval(cfg scan.Config, r model.Report, m model.Managers, request rules.Removal) removalAssessment {
	out := removalAssessment{blocked: map[string]string{}}
	for _, action := range rules.RemovalActions(r, m, request) {
		if !apply.Allowed(action.Action, action.Argv, m) || !apply.Allowed(action.Undo.Action, action.Undo.Argv, m) {
			continue
		}
		if filepath.Base(action.Argv[0]) == "brew" {
			origin, blocked := update.BrewOrigin(cfg, action.Argv)
			if blocked != "" {
				out.blocked[action.UnitID] = blocked
				continue
			}
			action.Undo.Origin = origin
		}
		out.actions = append(out.actions, action)
	}
	// Keep the active provider until shadowed copies have been handled.
	slices.SortStableFunc(out.actions, func(a, b model.Action) int {
		active := report.LevelNames["active"]
		switch {
		case slices.Contains(a.Reasons, active) && !slices.Contains(b.Reasons, active):
			return 1
		case !slices.Contains(a.Reasons, active) && slices.Contains(b.Reasons, active):
			return -1
		default:
			return 0
		}
	})
	return out
}

func removalPlan(cfg scan.Config, request rules.Removal) planner {
	return func(r model.Report, m model.Managers) []model.Action {
		return assessRemoval(cfg, r, m, request).actions
	}
}

func rcPlanner(cfg scan.Config, removedRoot string) planner {
	return func(r model.Report, _ model.Managers) []model.Action {
		return rules.RCActionList(r, cfg.FS.ReadFile, cfg.Home, removedRoot)
	}
}

func previewFix(cfg scan.Config, r model.Report, target string) []model.Action {
	actions := []model.Action{}
	var blocked map[string]string
	if r.ScanStatus != "partial" {
		assessment := assessRemoval(cfg, r, scan.Managers(cfg, r), rules.Removal{Target: target})
		actions, blocked = assessment.actions, assessment.blocked
		if target == "" {
			for _, a := range rcPlanner(cfg, "")(r, model.Managers{}) {
				// A startup edit has no standalone shell command.
				a.Command = fmt.Sprintf("%s %s:%d", a.Action, report.ActionCommand([]string{a.Path}), a.Edit.Line)
				actions = append(actions, a)
			}
		}
	}
	for _, a := range rules.PlanFor(r, target) {
		if !slices.ContainsFunc(actions, func(candidate model.Action) bool { return candidate.UnitID == a.UnitID }) {
			if a.Command != "" {
				a.Command, a.Action, a.Reversible = "", "review", false
				reason := blocked[a.UnitID]
				if reason == "" {
					reason = fmt.Sprintf(report.RemoveUnsupported, a.UnitID, a.Path)
				}
				a.Reasons = []string{reason}
			}
			actions = append(actions, a)
		}
	}
	return actions
}

func (x execution) fix(cfg scan.Config) int {
	// PATH edits are medium risk and have a separate confirmation group.
	if x.tty {
		if code := x.runRC(cfg, ""); code != 0 {
			return code
		}
	}
	r, ok := x.scan(cfg)
	if !ok {
		return 11
	}
	if !x.tty && len(rcPlanner(cfg, "")(r, model.Managers{})) > 0 {
		fmt.Fprintln(x.err, report.TTYOnly)
	}
	plan := removalPlan(cfg, rules.Removal{})
	return x.run(plan(r, scan.Managers(cfg, r)), refresh(cfg, plan))
}

func (x execution) runRC(cfg scan.Config, removedRoot string) int {
	plan := rcPlanner(cfg, removedRoot)
	for {
		r, ok := x.scan(cfg)
		if !ok {
			return 11
		}
		if removedRoot != "" {
			if _, err := cfg.FS.Stat(removedRoot); !errors.Is(err, fs.ErrNotExist) {
				return 0
			}
		}
		actions := []model.Action{}
		seen := map[string]bool{}
		for _, action := range plan(r, model.Managers{}) {
			if !seen[action.Path] {
				// Each write changes the file snapshot for the next line.
				seen[action.Path] = true
				actions = append(actions, action)
			}
		}
		if len(actions) == 0 {
			return 0
		}
		fmt.Fprintln(x.out, report.ShellEditWarning)
		check := refresh(cfg, func(r model.Report, m model.Managers) []model.Action {
			if removedRoot != "" {
				if _, err := cfg.FS.Stat(removedRoot); !errors.Is(err, fs.ErrNotExist) {
					return nil
				}
			}
			return plan(r, m)
		})
		if code := x.run(actions, check); code != 0 {
			return code
		}
		// Declining leaves the first action's exact snapshot unchanged.
		body, err := cfg.FS.ReadFile(actions[0].Path)
		if err != nil || rules.Digest(body) == actions[0].Edit.Digest {
			return 0
		}
	}
}

func (x execution) remove(cfg scan.Config, args []string) int {
	if len(args) == 0 || !commandName.MatchString(args[0]) {
		return x.usage()
	}
	request := rules.Removal{Target: args[0]}
	for i := 1; i < len(args); i++ {
		switch args[i] {
		case "--unit":
			if request.Unit != "" || i+1 >= len(args) || args[i+1] == "" || strings.HasPrefix(args[i+1], "-") {
				return x.usage()
			}
			i++
			request.Unit = args[i]
		case "--all":
			request.All = true
		case "--force":
			x.force = true
		case "--yes":
			x.yes = true
		default:
			return x.usage()
		}
	}
	if request.All && (request.Unit != "" || !x.force) {
		return x.usage()
	}
	r, ok := x.scan(cfg)
	if !ok {
		return 11
	}
	plan := removalPlan(cfg, request)
	assessment := assessRemoval(cfg, r, scan.Managers(cfg, r), request)
	actions := assessment.actions
	selected := rules.Targets(r, request.Target)
	if request.Unit != "" && !selected[request.Unit] {
		return x.fail(fmt.Errorf(report.UnknownUnit, request.Unit))
	}
	x.explicit = map[string]bool{request.Unit: true}
	for _, a := range actions {
		delete(selected, a.UnitID)
		if request.All {
			x.explicit[a.UnitID] = true // The terminal still requires each exact ID.
		}
	}
	for _, u := range r.Units {
		if selected[u.ID] && (request.Unit == "" || request.Unit == u.ID) {
			switch u.Kind {
			case "brew-formula", "brew-cask", "npm-global":
				fmt.Fprintf(x.out, report.RemoveKept+"\n", report.SafeText(u.ID))
			default:
				fmt.Fprintf(x.out, report.RemoveUnsupported+"\n", report.SafeText(u.ID), u.Kind)
			}
			if reason := assessment.blocked[u.ID]; reason != "" {
				fmt.Fprintf(x.out, "  ↳ %s\n", reason)
			}
			for _, note := range u.Notes {
				fmt.Fprintf(x.out, "  ↳ %s\n", report.SafeText(note))
			}
		}
	}
	completed, code := x.runActions(actions, refresh(cfg, plan))
	if code != 0 || len(completed) == 0 {
		return code
	}
	fmt.Fprintf(x.out, report.ManualCleanup+"\n", request.Target)
	if !x.tty {
		return 0
	}
	for _, a := range completed {
		if code := x.runRC(cfg, a.Path); code != 0 {
			return code
		}
	}
	if request.All {
		r, ok := x.scan(cfg)
		if !ok {
			return 11
		}
		shared := filepath.Join(cfg.Home, ".claude")
		trash := func(r model.Report, _ model.Managers) []model.Action {
			return rules.SharedTrash(r, request, cfg.Home, x.engine.PathIdentity(shared))
		}
		actions := trash(r, model.Managers{})
		if len(actions) != 0 {
			fmt.Fprintln(x.out, report.ActionCommand([]string{actions[0].Path}))
			if x.ask(report.SharedData, "y") {
				return x.run(actions, refresh(cfg, trash))
			}
		}
	}
	return 0
}
