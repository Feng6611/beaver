package main

import (
	"fmt"
	"slices"

	"github.com/Feng6611/beaver/internal/model"
	"github.com/Feng6611/beaver/internal/report"
	"github.com/Feng6611/beaver/internal/rules"
	"github.com/Feng6611/beaver/internal/scan"
)

func (x execution) cleanPlan(cfg scan.Config) planner {
	return func(r model.Report, _ model.Managers) []model.Action {
		if r.ScanStatus == "partial" {
			return nil
		}
		out := []model.Action{}
		for _, a := range rules.RCActionList(r, cfg.FS.ReadFile, cfg.Home, "") {
			if a.Edit.Reason == "path-missing-dir" {
				a.Command = fmt.Sprintf("%s %s:%d", a.Action, report.ActionCommand([]string{a.Path}), a.Edit.Line)
				out = append(out, a)
			}
		}
		for _, f := range r.Findings {
			if f.Kind != "path-broken-link" {
				continue
			}
			identity := x.engine.LinkIdentity(f.Path)
			if identity == "" {
				continue
			}
			out = append(out, model.Action{UnitID: f.Path, Path: f.Path, Before: model.Before{Path: f.Path}, Action: "trash-path", Command: report.ActionCommand([]string{"trash-path", f.Path}), Evidence: identity, Risk: "low", Reversible: true})
		}
		return out
	}
}
func (x execution) clean(cfg scan.Config, args []string) int {
	plan, json, yes, verbose := false, false, false, false
	for _, arg := range args {
		switch arg {
		case "--plan":
			if plan {
				return x.usage()
			}
			plan = true
		case "--json":
			if json {
				return x.usage()
			}
			json = true
		case "--verbose":
			if verbose {
				return x.usage()
			}
			verbose = true
		case "--yes":
			if yes {
				return x.usage()
			}
			yes = true
		default:
			return x.usage()
		}
	}
	if (json || verbose) && !plan || plan && yes {
		return x.usage()
	}
	p := x.cleanPlan(cfg)
	if plan {
		r := scan.Scan(cfg)
		r.Actions = p(r, model.Managers{})
		if err := report.WriteWithOptions(x.out, r, "clean", report.TextOptions{Home: cfg.Home, Verbose: verbose}, json); err != nil {
			return x.fail(err)
		}
		return exitCode(r, "clean")
	}
	x.yes = yes
	for {
		r, ok := x.scan(cfg)
		if !ok {
			return 11
		}
		actions := p(r, model.Managers{})
		// One edit per startup file per scan; each edit changes the snapshot.
		selected := []model.Action{}
		seen := map[string]bool{}
		for _, a := range actions {
			if a.Action == "rc-disable-line" {
				if seen[a.Path] || !x.tty {
					continue
				}
				seen[a.Path] = true
			}
			selected = append(selected, a)
		}
		if !x.tty && slices.ContainsFunc(actions, func(a model.Action) bool { return a.Action == "rc-disable-line" }) {
			fmt.Fprintln(x.err, report.TTYOnly)
		}
		if len(selected) == 0 {
			return 0
		}
		completed, code := x.runActions(selected, refresh(cfg, p))
		if code != 0 {
			return code
		}
		if len(completed) == 0 {
			return 0
		}
		if !slices.ContainsFunc(completed, func(a model.Action) bool { return a.Action == "rc-disable-line" }) {
			return 0
		}
	}
}
