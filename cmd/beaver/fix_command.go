package main

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"github.com/Feng6611/beaver/internal/model"
	"github.com/Feng6611/beaver/internal/report"
	"github.com/Feng6611/beaver/internal/rules"
	"github.com/Feng6611/beaver/internal/scan"
)

func (x execution) fixCommand(cfg scan.Config, args []string) int {
	plan, json, verbose, yes := false, false, false, false
	only := map[string]bool{}
	target := ""
	for i := 0; i < len(args); i++ {
		switch args[i] {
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
		case "--only":
			if len(only) > 0 || i+1 >= len(args) {
				return x.usage()
			}
			i++
			for _, v := range strings.Split(args[i], ",") {
				if v != "links" && v != "path" && v != "units" || only[v] {
					return x.usage()
				}
				only[v] = true
			}
		default:
			if target != "" || !commandName.MatchString(args[i]) {
				return x.usage()
			}
			target = args[i]
		}
	}
	if len(only) == 0 {
		only = map[string]bool{"links": true, "path": true, "units": true}
	}
	if json && !plan || plan && yes {
		return x.usage()
	}
	if !plan && !x.tty && !yes {
		return x.usage()
	}
	x.yes = yes
	planner := x.fixPlanner(cfg, only, target)
	if plan {
		r := scan.Scan(cfg)
		if r.ScanStatus != "partial" && target != "" && !fixTargetFound(r, target) {
			return x.fail(fmt.Errorf(report.TODO_FixNotFound, target))
		}
		r.Actions = planner(r, scan.Managers(cfg, r))
		if err := report.WriteWithOptions(x.out, r, "fix", report.TextOptions{Verbose: verbose, Home: cfg.Home}, json); err != nil {
			return x.fail(err)
		}
		return exitCode(r, "fix")
	}
	x.stats = &executionStats{}
	defer func() {
		fmt.Fprintf(x.out, report.TODO_ExecutionSummary, x.stats.done, x.stats.failed, x.stats.skipped, x.stats.rolledBack)
	}()
	if x.tty {
		r, ok := x.scan(cfg)
		if !ok {
			return 11
		}
		if target != "" && !fixTargetFound(r, target) {
			return x.fail(fmt.Errorf(report.TODO_FixNotFound, target))
		}
		r.Actions = planner(r, scan.Managers(cfg, r))
		if err := report.WriteWithOptions(x.out, r, "fix", report.TextOptions{Verbose: verbose, Home: cfg.Home}, false); err != nil {
			return x.fail(err)
		}
	}
	if !x.tty && target != "" {
		r, ok := x.scan(cfg)
		if !ok {
			return 11
		}
		if !fixTargetFound(r, target) {
			return x.fail(fmt.Errorf(report.TODO_FixNotFound, target))
		}
	}
	skipped, skippedPath := false, false
	for _, kind := range []string{"trash-path", "rc-disable-line", "uninstall-unit"} {
		for {
			r, ok := x.scan(cfg)
			if !ok {
				return 11
			}
			actions := planner(r, scan.Managers(cfg, r))
			group := []model.Action{}
			seen := map[string]bool{}
			for _, a := range actions {
				if a.Action != kind {
					continue
				}
				if kind == "rc-disable-line" {
					if !x.tty {
						skipped, skippedPath = true, true
						x.stats.skipped++
						continue
					}
					if seen[a.Path] {
						continue
					}
					seen[a.Path] = true
				}
				group = append(group, a)
			}
			if len(group) == 0 {
				break
			}
			if kind == "trash-path" {
				for _, links := range groupFixLinks(group) {
					completed, code := x.runActions(links, refresh(cfg, planner))
					if code != 0 {
						return code
					}
					if len(completed) < len(links) {
						skipped = true
					}
				}
				break
			}
			completed, code := x.runActions(group, refresh(cfg, planner))
			if code != 0 {
				return code
			}
			if len(completed) < len(group) {
				skipped = true
				break
			}
			if kind != "rc-disable-line" {
				break
			}
		}
	}
	if skippedPath {
		fmt.Fprintln(x.err, report.TODO_SkippedPath)
	}
	if skipped {
		return 11
	}
	return 0
}

func (x execution) fixPlanner(cfg scan.Config, only map[string]bool, target string) planner {
	return func(r model.Report, m model.Managers) []model.Action {
		if r.ScanStatus == "partial" {
			return nil
		}
		actions := []model.Action{}
		targets := map[string]string{}
		for _, f := range r.Findings {
			if f.Kind == "path-broken-link" {
				targets[f.Path] = report.LinkTargetGroup(f.Source)
			}
		}
		for _, a := range x.cleanPlan(cfg)(r, m) {
			if a.Action == "trash-path" && only["links"] && (target == "" || filepath.Base(a.Path) == target) {
				a.LinkGroup = targets[a.Path]
				actions = append(actions, a)
			}
		}
		if only["path"] && target == "" {
			for _, a := range rcPlanner(cfg, "")(r, m) {
				a.Command = fmt.Sprintf("%s %s:%d", a.Action, report.ActionCommand([]string{a.Path}), a.Edit.Line)
				actions = append(actions, a)
			}
		}
		if only["units"] {
			actions = append(actions, assessRemoval(cfg, r, m, rules.Removal{Target: target}).actions...)
		}
		return actions
	}
}

func fixTargetFound(r model.Report, target string) bool {
	for _, t := range r.Tools {
		if t.Name == target {
			return true
		}
	}
	for _, f := range r.Findings {
		if strings.HasPrefix(f.Kind, "path-broken-") && filepath.Base(f.Path) == target {
			return true
		}
	}
	return false
}

func groupFixLinks(actions []model.Action) [][]model.Action {
	groups := map[string][]model.Action{}
	keys := []string{}
	for _, a := range actions {
		key := a.LinkGroup
		if key == "" {
			key = filepath.Dir(a.Path)
		}
		if _, ok := groups[key]; !ok {
			keys = append(keys, key)
		}
		groups[key] = append(groups[key], a)
	}
	sort.Strings(keys)
	out := make([][]model.Action, 0, len(keys))
	for _, key := range keys {
		out = append(out, groups[key])
	}
	return out
}
