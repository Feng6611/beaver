package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"slices"

	"github.com/Feng6611/muster/internal/apply"
	"github.com/Feng6611/muster/internal/model"
	"github.com/Feng6611/muster/internal/report"
	"github.com/Feng6611/muster/internal/rules"
	"github.com/Feng6611/muster/internal/scan"
	"github.com/Feng6611/muster/internal/update"
)

func (x execution) history(args []string) int {
	if len(args) > 1 || len(args) == 1 && args[0] != "--json" {
		return x.usage()
	}
	records, err := x.engine.History()
	if err != nil {
		return x.fail(err)
	}
	if len(args) == 1 {
		view := struct {
			Schema  int                  `json:"schema"`
			Records []model.HistoryEntry `json:"records"`
		}{1, records}
		if err := json.NewEncoder(x.out).Encode(view); err != nil {
			return x.fail(err)
		}
		return 0
	}
	fmt.Fprintln(x.out, report.HistoryTitle)
	if len(records) == 0 {
		fmt.Fprintln(x.out, report.HistoryEmpty)
	}
	for _, record := range records {
		command := record.Action
		if len(record.Argv) > 0 {
			command = report.ActionCommand(record.Argv)
		}
		fmt.Fprintf(x.out, "  %s  %s  %s  %s\n", record.ID, report.SafeText(record.Time), record.Status, report.SafeText(command))
		fmt.Fprintf(x.out, "    ↳ %s", report.SafeText(record.UnitID))
		if record.Before.Version != "" {
			fmt.Fprintf(x.out, " · %s", report.SafeText(record.Before.Version))
		}
		fmt.Fprintln(x.out)
		if record.Status == "failed" && record.OutputTail != "" {
			fmt.Fprintf(x.out, "    ↳ %s\n", report.SafeText(record.OutputTail))
		}
	}
	return 0
}

func (x execution) undo(cfg scan.Config, args []string) int {
	id := ""
	for _, arg := range args {
		switch {
		case arg == "--yes" && !x.yes:
			x.yes = true
		case id == "" && commandName.MatchString(arg):
			id = arg
		default:
			return x.usage()
		}
	}
	records, err := x.engine.History()
	if err != nil {
		return x.fail(err)
	}
	i := slices.IndexFunc(records, func(r model.HistoryEntry) bool {
		return r.Status == "done" && r.Undo.Action != "" && (id == "" || id == r.ID)
	})
	if i < 0 {
		return x.fail(errors.New(report.UndoUnavailable))
	}
	record := records[i]
	regenerate := func(_ model.Action) (model.Action, model.Managers, error) {
		r := model.Report{}
		m := model.Managers{}
		if record.Undo.Action == "restore-unit" {
			r = scan.Scan(cfg)
			m = scan.Managers(cfg, r)
			argv := record.Undo.Argv
			if apply.Allowed(record.Undo.Action, argv, m) && filepath.Base(argv[0]) == "brew" {
				origin, blocked := update.BrewOrigin(cfg, argv)
				if blocked != "" {
					return model.Action{}, m, errors.New(blocked)
				}
				if origin != record.Undo.Origin {
					return model.Action{}, m, fmt.Errorf(report.UndoConflict, record.Before.Path)
				}
			}
		}
		evidence, err := x.engine.UndoEvidence(record, r, m)
		if err != nil {
			return model.Action{}, m, err
		}
		return rules.UndoAction(record, evidence), m, nil
	}
	action, _, err := regenerate(model.Action{})
	if err != nil {
		return x.fail(err)
	}
	return x.run([]model.Action{action}, regenerate)
}

func restoreLabel(a model.Action) string {
	switch a.Action {
	case "restore-rc":
		return report.ActionCommand([]string{a.Action, a.Path, a.Undo.BackupPath})
	case "restore-trash":
		return report.ActionCommand([]string{a.Action, a.Undo.TrashPath, a.Path})
	default:
		return report.ActionCommand([]string{a.Action, filepath.Clean(a.Path)})
	}
}
