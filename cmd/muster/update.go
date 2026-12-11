package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/Feng6611/muster/internal/apply"
	"github.com/Feng6611/muster/internal/model"
	"github.com/Feng6611/muster/internal/report"
	"github.com/Feng6611/muster/internal/rules"
	"github.com/Feng6611/muster/internal/scan"
	"github.com/Feng6611/muster/internal/update"
)

func (x execution) checkUpdates(cfg scan.Config, live, persist bool) (model.Report, model.Managers, update.Result) {
	r := scan.Scan(cfg)
	m := scan.Managers(cfg, r)
	result, err := update.Check(cfg, x.engine, r, m, live, persist, "")
	if err != nil {
		fmt.Fprintf(x.err, report.TODO_CacheUnavailable+"\n", report.SafeText(err.Error()))
	}
	return r, m, result
}

func (x execution) outdated(cfg scan.Config, args []string) int {
	refresh, jsonOutput := false, false
	for _, arg := range args {
		switch arg {
		case "--refresh":
			refresh = true
		case "--json":
			jsonOutput = true
		default:
			return x.usage()
		}
	}
	_, _, result := x.checkUpdates(cfg, refresh, true)
	if jsonOutput {
		if err := json.NewEncoder(x.out).Encode(result); err != nil {
			return x.fail(err)
		}
	} else {
		x.printUpdates(result, false)
	}
	return updateExit(result)
}

func updateExit(result update.Result) int {
	if result.Status == "partial" {
		return 11
	}
	return 0
}

func (x execution) printUpdates(result update.Result, choosing bool) {
	title := report.TODO_UpdateTitle
	if result.Status == "partial" {
		title += " · " + report.PartialBadge
	}
	fmt.Fprintln(x.out, title)
	previous := ""
	for i, item := range result.Updates {
		group := update.Group(item)
		if group != previous {
			fmt.Fprintln(x.out, "  "+map[string]string{
				"1": "✓ " + report.TODO_UpgradePlan,
				"2": "! " + report.GroupDecide,
				"3": "◆ " + report.SectionUpdatesBlocked,
			}[group])
			previous = group
		}
		name := report.SafeText(item.Name)
		status := "·"
		if choosing && item.Blocked == "" {
			status = "[ ]"
			if item.Selected {
				status = "[x]"
			}
		}
		versions := report.SafeText(item.Current)
		if item.Latest != "" {
			versions += " → " + report.SafeText(item.Latest)
		}
		fmt.Fprintf(x.out, "    %d  %s %s  %s  %s\n", i+1, status, name, versions, report.SafeText(item.UnitID))
		if item.Blocked != "" {
			reason := report.SafeText(item.Blocked)
			if item.Blocked == report.TapUntrusted && x.tty && os.Getenv("NO_COLOR") == "" {
				reason = "\x1b[31m" + reason + "\x1b[0m"
			}
			fmt.Fprintf(x.out, "       ↳ %s\n", reason)
		}
	}
	if len(result.Updates) == 0 {
		fmt.Fprintln(x.out, report.TODO_NoUpdates)
	}
	for _, source := range result.SkippedSources {
		fmt.Fprintf(x.out, report.TODO_UpdateSourceFailed+"\n", report.SafeText(source))
	}
}

func chooseUpgrade(result update.Result, only []string) ([]model.Update, error) {
	chosen := []model.Update{}
	if len(only) == 0 {
		for _, item := range result.Updates {
			if item.Selected && item.Blocked == "" && (item.Change == "minor" || item.Change == "patch") {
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
					return nil, fmt.Errorf(report.TODO_UpdateAmbiguous, name)
				}
				index = i
			}
		}
		if index < 0 {
			return nil, fmt.Errorf(report.TODO_UpdateUnknownName, name)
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
		fmt.Fprintln(x.err, report.TODO_IncompleteWriteScan)
		return 11
	}
	actions := upgradeActions(rows, r, m)
	if plan {
		x.printUpdates(result, false)
		fmt.Fprintln(x.out, report.TODO_UpgradePlan, "·", report.PlanNoteNoExecution)
		for i, action := range actions {
			fmt.Fprintf(x.out, "  %d  %s  [%s · %s]\n", i+1, actionLabel(action), action.Risk, report.TODO_Irreversible)
		}
		return updateExit(result)
	}
	if result.Status == "partial" {
		for _, source := range result.SkippedSources {
			fmt.Fprintf(x.err, report.TODO_UpdateSourceFailed+"\n", report.SafeText(source))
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
	if code := x.run(actions, recheck); code != 0 {
		return code
	}
	return updateExit(result)
}

func (x execution) interactiveUpdate(cfg scan.Config, args []string) int {
	if len(args) != 0 {
		return x.usage()
	}
	if !x.tty {
		return x.fail(errors.New(report.TODO_UpdateNeedsTTY))
	}
	r, m, result := x.checkUpdates(cfg, true, false)
	if r.ScanStatus == "partial" {
		x.printUpdates(result, false)
		return 11
	}
	defaults := make([]bool, len(result.Updates))
	for i, entry := range result.Updates {
		defaults[i] = entry.Selected
	}
	for {
		x.printUpdates(result, true)
		if !slices.ContainsFunc(result.Updates, func(u model.Update) bool { return u.Blocked == "" }) {
			return updateExit(result)
		}
		fmt.Fprint(x.out, report.TODO_UpdateSelection)
		line, err := x.in.ReadString('\n')
		if err != nil {
			return updateExit(result)
		}
		line = strings.TrimSpace(line)
		if line == "" {
			break
		}
		if line == "a" {
			for i := range result.Updates {
				result.Updates[i].Selected = defaults[i]
			}
			continue
		}
		indices := []int{}
		valid := true
		for _, token := range strings.Fields(line) {
			i, err := strconv.Atoi(token)
			if err != nil || i < 1 || i > len(result.Updates) || result.Updates[i-1].Blocked != "" {
				valid = false
				break
			}
			indices = append(indices, i-1)
		}
		if !valid {
			fmt.Fprintln(x.err, report.TODO_InvalidSelection)
			continue
		}
		for _, i := range indices {
			result.Updates[i].Selected = !result.Updates[i].Selected
		}
	}
	rows := []model.Update{}
	for _, row := range result.Updates {
		if row.Selected {
			rows = append(rows, row)
		}
	}
	return x.applyUpgrades(cfg, m, result, rows, upgradeActions(rows, r, m))
}
