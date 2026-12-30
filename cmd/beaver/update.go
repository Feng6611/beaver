package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/Feng6611/beaver/internal/apply"
	"github.com/Feng6611/beaver/internal/model"
	"github.com/Feng6611/beaver/internal/report"
	"github.com/Feng6611/beaver/internal/rules"
	"github.com/Feng6611/beaver/internal/scan"
	"github.com/Feng6611/beaver/internal/update"
	"github.com/Feng6611/beaver/internal/workflow"
)

func (x execution) checkUpdates(cfg scan.Config, live, persist bool) (model.Report, model.Managers, update.Result) {
	r := scan.Scan(cfg)
	m := scan.Managers(cfg, r)
	result, err := update.Check(cfg, x.engine, r, m, live, persist, "")
	if err != nil {
		fmt.Fprintf(x.err, report.CacheUnavailable+"\n", report.SafeText(err.Error()))
	}
	return r, m, result
}

func (x execution) outdated(cfg scan.Config, args []string) int {
	refresh, jsonOutput, all := false, false, false
	for _, arg := range args {
		switch arg {
		case "--refresh":
			refresh = true
		case "--json":
			jsonOutput = true
		case "--all":
			all = true
		default:
			return x.usage()
		}
	}
	_, _, result := x.checkUpdates(cfg, refresh, true)
	result = result.Visible(all)
	if jsonOutput {
		if err := json.NewEncoder(x.out).Encode(result); err != nil {
			return x.fail(err)
		}
	} else {
		rows, opts := updateText(result)
		opts.TTY = x.tty
		if err := report.WriteUpdates(x.out, rows, opts); err != nil {
			return x.fail(err)
		}
	}
	return updateExit(result)
}

// requestedUpdates selects rows by package name or unit ID. A name that
// matches neither can still be a command, such as claude or codex.
func requestedUpdates(names []string, r model.Report, rows []model.Update) ([]model.Update, error) {
	if len(names) == 0 {
		return rows, nil
	}
	units := map[string]bool{}
	for _, name := range names {
		direct := func(u model.Update) bool { return u.Name == name || u.UnitID == name }
		match := direct
		if !slices.ContainsFunc(rows, direct) {
			match = func(u model.Update) bool { return workflow.MatchesRequestedUpdate([]string{name}, r, u) }
		}
		found := false
		for _, u := range rows {
			if match(u) {
				units[u.UnitID], found = true, true
			}
		}
		if !found {
			return nil, fmt.Errorf(report.UpdateUnknownName, name)
		}
	}
	return slices.DeleteFunc(slices.Clone(rows), func(u model.Update) bool { return !units[u.UnitID] }), nil
}

func updateExit(result update.Result) int {
	if result.Status == "partial" {
		return 11
	}
	return 0
}

func updateText(result update.Result) ([]model.Update, report.UpdateTextOptions) {
	opts := report.UpdateTextOptions{Partial: result.Status == "partial", SkippedSources: result.SkippedSources,
		HiddenDependencies: result.HiddenDependencies, HiddenUnknownInstalls: result.HiddenUnknownInstalls}
	nvmPrefixes := map[string]bool{}
	for _, row := range result.Updates {
		if row.Kind == "nvm-node" {
			opts.NvmVersions = append(opts.NvmVersions, row.Name)
			nvmPrefixes[row.Path] = true
		}
	}
	rows := make([]model.Update, 0, len(result.Updates))
	nvmHelpers := map[string]bool{}
	for _, row := range result.Updates {
		if row.Kind == "nvm-node" {
			continue
		}
		if row.IsNodeHelper() && nvmPrefixes[row.Scope] {
			nvmHelpers[row.Name] = true
			continue
		}
		rows = append(rows, row)
	}
	for name := range nvmHelpers {
		opts.NvmHelpers = append(opts.NvmHelpers, name)
	}
	slices.Sort(opts.NvmHelpers)
	return rows, opts
}

func chooseUpgrade(result update.Result, only []string) ([]model.Update, error) {
	chosen := []model.Update{}
	if len(only) == 0 {
		for _, item := range result.Updates {
			if item.DirectInstall() && item.Selected && item.Blocked == "" && (item.Change == "minor" || item.Change == "patch") {
				chosen = append(chosen, item)
			}
		}
		return chosen, nil
	}
	for _, name := range only {
		index := -1
		for i, item := range result.Updates {
			if item.UnitID == name || item.Name == name {
				if index >= 0 {
					return nil, fmt.Errorf(report.UpdateAmbiguous, name)
				}
				index = i
			}
		}
		if index < 0 {
			return nil, fmt.Errorf(report.UpdateUnknownName, name)
		}
		item := result.Updates[index]
		if item.Blocked != "" {
			return nil, fmt.Errorf("%s · %s", item.Name, item.Blocked)
		}
		if !slices.ContainsFunc(chosen, func(u model.Update) bool { return u.UnitID == item.UnitID }) {
			chosen = append(chosen, item)
		}
	}
	return chosen, nil
}

func (x execution) upgrade(cfg scan.Config, args []string) int {
	plan, yes, all, refresh, jsonOut := false, false, false, false, false
	names := []string{}
	for _, arg := range args {
		switch arg {
		case "--plan":
			plan = true
		case "--yes":
			yes = true
		case "--all":
			all = true
		case "--refresh":
			refresh = true
		case "--json":
			jsonOut = true
		default:
			if !commandName.MatchString(arg) {
				return x.usage()
			}
			names = append(names, arg)
		}
	}
	if !plan && (all || refresh || jsonOut) || plan && yes {
		return x.usage()
	}
	if plan {
		if len(names) == 0 {
			out := []string{}
			if all {
				out = append(out, "--all")
			}
			if refresh {
				out = append(out, "--refresh")
			}
			if jsonOut {
				out = append(out, "--json")
			}
			return x.outdated(cfg, out)
		}
		r, _, result := x.checkUpdates(cfg, refresh, true)
		result = result.Visible(all)
		requested, err := requestedUpdates(names, r, result.Updates)
		if err != nil {
			return x.fail(err)
		}
		result.Updates = requested
		if jsonOut {
			if err := json.NewEncoder(x.out).Encode(result); err != nil {
				return x.fail(err)
			}
		} else {
			rows, opts := updateText(result)
			opts.TTY = x.tty
			if err := report.WriteUpdates(x.out, rows, opts); err != nil {
				return x.fail(err)
			}
		}
		return updateExit(result)
	}
	if !x.tty && !yes {
		return x.usage()
	}
	if x.tty && !yes {
		return x.interactiveUpdate(cfg, names)
	}
	x.yes = yes
	r, m, result := x.checkUpdates(cfg, true, false)
	if r.ScanStatus == "partial" {
		return 11
	}
	rows := []model.Update{}
	skipped := false
	requested, err := requestedUpdates(names, r, result.Updates)
	if err != nil {
		return x.fail(err)
	}
	for _, item := range requested {
		if item.Change == "major" || item.Blocked != "" || item.Kind == "mas" {
			skipped = true
			continue
		}
		if item.Selected && item.DirectInstall() && (item.Change == "patch" || item.Change == "minor") {
			rows = append(rows, item)
		}
	}
	actions := upgradeActions(rows, r, m)
	if len(actions) < len(rows) {
		skipped = true
	}
	code := x.applyUpgrades(cfg, m, result, rows, actions)
	if code != 0 {
		return code
	}
	if skipped {
		return 11
	}
	return 0
}

func (x execution) upgradeLegacy(cfg scan.Config, args []string) int {
	plan, applyNow := false, false
	only := []string{}
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--plan":
			plan = true
		case "--apply":
			applyNow = true
		case "--yes":
			x.yes = true
		case "--only":
			start := len(only)
			for i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") && args[i+1] != "" {
				only = append(only, args[i+1])
				i++
			}
			if start == len(only) {
				return x.usage()
			}
		default:
			return x.usage()
		}
	}
	if plan == applyNow || plan && x.yes {
		return x.usage()
	}
	r, m, result := x.checkUpdates(cfg, applyNow, plan)
	rows, err := chooseUpgrade(result, only)
	if err != nil {
		return x.fail(err)
	}
	if applyNow && r.ScanStatus == "partial" {
		fmt.Fprintln(x.err, report.IncompleteWriteScan)
		return 11
	}
	actions := upgradeActions(rows, r, m)
	if plan {
		title := report.UpgradePlan
		if len(only) == 0 {
			display, opts := updateText(result.Visible(false))
			opts.TTY = x.tty
			if err := report.WriteUpdates(x.out, display, opts); err != nil {
				return x.fail(err)
			}
		} else if result.Status == "partial" {
			title += " · " + report.PartialBadge
		}
		fmt.Fprintln(x.out, title, "·", report.PlanNoteNoExecution)
		for i, action := range actions {
			fmt.Fprintf(x.out, "  %d  %s  [%s · %s]\n", i+1, actionLabel(action), action.Risk, report.Irreversible)
			if len(only) > 0 {
				for _, reason := range action.Reasons {
					fmt.Fprintf(x.out, "     ↳ %s\n", report.SafeText(reason))
				}
			}
		}
		return updateExit(result)
	}
	if result.Status == "partial" {
		for _, source := range result.SkippedSources {
			fmt.Fprintf(x.err, report.UpdateSourceFailed+"\n", report.SafeText(source))
		}
	}
	return x.applyUpgrades(cfg, m, result, rows, actions)
}

func upgradeActions(rows []model.Update, r model.Report, m model.Managers) []model.Action {
	actions := []model.Action{}
	for _, item := range rows {
		if action, ok := rules.UpgradeAction(item, r, m, true); ok && apply.Allowed(action.Action, action.Argv, m) {
			actions = append(actions, action)
		}
	}
	return actions
}

func (x execution) applyUpgrades(cfg scan.Config, m model.Managers, result update.Result, rows []model.Update, actions []model.Action) int {
	byID := map[string]model.Update{}
	for _, row := range rows {
		byID[row.UnitID] = row
	}
	// A fresh check is scoped to the original manager for the approved unit.
	recheck := func(a model.Action) (model.Action, apply.Managers, error) {
		r := scan.Scan(cfg)
		current := scan.Managers(cfg, r)
		source := update.Source(byID[a.UnitID], m)
		fresh, _ := update.Check(cfg, x.engine, r, current, true, false, source)
		if fresh.Status != "partial" {
			for _, row := range fresh.Updates {
				if row.UnitID == a.UnitID && update.Source(row, current) == source {
					if approved, ok := rules.UpgradeAction(row, r, current, true); ok {
						return approved, current, nil
					}
				}
			}
		}
		return model.Action{}, current, fmt.Errorf("%w %s", apply.ErrChanged, a.UnitID)
	}
	completed, code := x.runActions(actions, recheck)
	if code != 0 {
		if len(completed) > 0 {
			return 11
		}
		return code
	}
	return updateExit(result)
}

func (x execution) interactiveUpdate(cfg scan.Config, args []string) int {
	if !x.tty {
		return x.fail(errors.New(report.UpdateNeedsTTY))
	}
	r, m, result := x.checkUpdates(cfg, true, false)
	entries, opts := updateText(result.Visible(false))
	entries, err := requestedUpdates(args, r, entries)
	if err != nil {
		return x.fail(err)
	}
	opts.TTY = x.tty
	opts.Choosing = r.ScanStatus != "partial"
	defaults := make([]bool, len(entries))
	choices := []int{}
	for i, entry := range entries {
		if entry.Blocked == "" {
			choices = append(choices, i)
			defaults[i] = entry.Selected
		}
	}
	for {
		if err := report.WriteUpdates(x.out, entries, opts); err != nil {
			return x.fail(err)
		}
		if !opts.Choosing || len(choices) == 0 {
			return updateExit(result)
		}
		fmt.Fprint(x.out, report.UpdateSelection)
		line, err := x.in.ReadString('\n')
		if err != nil {
			return updateExit(result)
		}
		line = strings.TrimSpace(line)
		if line == "" {
			break
		}
		if line == "a" {
			for i := range entries {
				entries[i].Selected = defaults[i]
			}
			continue
		}
		indices := []int{}
		valid := true
		for _, token := range strings.Fields(line) {
			i, err := strconv.Atoi(token)
			if err != nil || i < 1 || i > len(choices) {
				valid = false
				break
			}
			indices = append(indices, choices[i-1])
		}
		if !valid {
			fmt.Fprintln(x.err, report.InvalidSelection)
			continue
		}
		for _, i := range indices {
			entries[i].Selected = !entries[i].Selected
		}
	}
	rows := []model.Update{}
	for _, row := range entries {
		if row.Selected {
			rows = append(rows, row)
		}
	}
	return x.applyUpgrades(cfg, m, result, rows, upgradeActions(rows, r, m))
}
