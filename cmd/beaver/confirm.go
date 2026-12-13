package main

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/Feng6611/beaver/internal/apply"
	"github.com/Feng6611/beaver/internal/model"
	"github.com/Feng6611/beaver/internal/report"
)

type execution struct {
	in          *bufio.Reader
	out, err    io.Writer
	engine      apply.Engine
	tty         bool
	yes         bool
	force       bool
	explicit    map[string]bool
	argv        []string
	stats       *executionStats
	tuiLauncher tuiLauncher
}

type executionStats struct{ done, failed, skipped, rolledBack int }

func actionLabel(action model.Action) string {
	if len(action.Argv) > 0 {
		return report.ActionCommand(action.Argv)
	}
	if action.Edit.Line != 0 {
		return report.ActionCommand([]string{action.Action, fmt.Sprintf("%s:%d", action.Path, action.Edit.Line)})
	}
	return restoreLabel(action)
}

func (x execution) confirm(actions []model.Action) (bool, error) {
	var plan bytes.Buffer
	fmt.Fprintln(&plan, report.ExecutionPlan)
	prompt := !x.yes
	isLinkGroup := len(actions) > 0 && actions[0].Action == "trash-path" && actions[0].LinkGroup != ""
	for _, a := range actions {
		if a.Action != "trash-path" || a.LinkGroup != actions[0].LinkGroup {
			isLinkGroup = false
			break
		}
	}
	if isLinkGroup {
		group := actions[0].LinkGroup
		home := x.engine.Home
		if home != "" && strings.HasPrefix(group, home+"/") {
			group = "~" + strings.TrimPrefix(group, home)
		}
		fmt.Fprintf(&plan, "  %s\n", fmt.Sprintf(report.CleanLinkGroup, report.SafeText(group), len(actions)))
	} else {
		for i, action := range actions {
			reversible := report.Irreversible
			if action.Reversible {
				reversible = report.ReversibleBadge
			}
			fmt.Fprintf(&plan, "  %d  %s  [%s · %s]\n", i+1, actionLabel(action), action.Risk, reversible)
			for _, reason := range append(append([]string{}, action.Reasons...), action.TakesWithIt...) {
				fmt.Fprintf(&plan, "     ↳ %s\n", report.SafeText(reason))
			}
			if len(action.Undo.Argv) > 1 && action.Undo.Argv[1] == "install" && strings.HasSuffix(action.Undo.Argv[0], "/brew") {
				fmt.Fprintf(&plan, "     ↳ "+report.BrewReinstall+"\n", report.SafeText(action.Before.Version))
			}
		}
	}
	if _, err := plan.WriteTo(x.out); err != nil {
		return false, errors.New(report.NoConfirmationOutput)
	}
	for _, action := range actions {
		if action.Decision && (!x.force || !x.explicit[action.UnitID]) {
			return false, fmt.Errorf(report.RequireForce, report.SafeText(action.UnitID))
		}
		if action.Risk != "low" || action.RequiresTTY || action.Decision {
			if !x.tty {
				return false, errors.New(report.TTYOnly)
			}
			prompt = true
		}
	}
	if !x.tty {
		if !x.yes {
			return false, errors.New(report.RequireYes)
		}
		return true, nil
	}
	if prompt && !x.ask(report.ConfirmPlan, "y") {
		return false, nil
	}
	for _, action := range actions {
		if action.Decision && !x.ask(fmt.Sprintf(report.ConfirmUnit, report.SafeText(action.UnitID)), action.UnitID) {
			return false, nil
		}
	}
	return true, nil
}

func (x execution) ask(prompt, expected string) bool {
	if _, err := fmt.Fprint(x.out, prompt); err != nil {
		return false
	}
	line, err := x.in.ReadString('\n')
	return err == nil && strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r") == expected
}

func (x execution) run(actions []model.Action, refresh apply.Refresh) int {
	_, code := x.runActions(actions, refresh)
	return code
}

func (x execution) runActions(actions []model.Action, refresh apply.Refresh) ([]model.Action, int) {
	if len(actions) == 0 {
		fmt.Fprintln(x.out, report.NoActions)
		return nil, 0
	}
	approved, err := x.confirm(actions)
	if err != nil {
		fmt.Fprintf(x.err, report.RuntimeError, err)
		return nil, 1
	}
	completed := []model.Action{}
	failed, skipped, rolledBack := 0, 0, 0
	undo := ""
	if !approved {
		skipped = len(actions)
	} else {
		if err := x.engine.MigrateState(); err != nil {
			return completed, x.fail(err)
		}
		for i, action := range actions {
			if _, err := fmt.Fprintf(x.out, report.ExecutionProgress, i+1, len(actions), actionLabel(action)); err != nil {
				return completed, x.fail(err)
			}
			record, err := x.engine.Apply(action, x.argv, refresh)
			status := record.Status
			switch {
			case err == nil:
				completed = append(completed, action)
				if record.Undo.Action != "" {
					undo = record.ID[:8]
				}
			case errors.Is(err, apply.ErrChanged):
				skipped++
				status = "skipped"
			default:
				failed++
				if strings.Contains(record.OutputTail, report.RCRolledBack) {
					rolledBack++
				}
				status = "failed"
			}
			fmt.Fprintln(x.out, status)
			if err != nil {
				fmt.Fprintf(x.err, report.RuntimeError, report.SafeText(err.Error()))
			}
		}
	}
	if x.stats != nil {
		x.stats.done += len(completed)
		x.stats.failed += failed
		x.stats.skipped += skipped
		x.stats.rolledBack += rolledBack
	}
	fmt.Fprintf(x.out, report.ExecutionSummary, len(completed), failed, skipped, rolledBack)
	if undo != "" {
		fmt.Fprintf(x.out, report.UndoNext, undo)
	}
	if failed > 0 || approved && skipped > 0 {
		return completed, 1
	}
	return completed, 0
}
