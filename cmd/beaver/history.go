package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/Feng6611/beaver/internal/apply"
	"github.com/Feng6611/beaver/internal/model"
	"github.com/Feng6611/beaver/internal/report"
	"github.com/Feng6611/beaver/internal/rules"
	"github.com/Feng6611/beaver/internal/scan"
	"github.com/Feng6611/beaver/internal/update"
)

func (x execution) history(args []string) int {
	if len(args) > 1 || len(args) == 1 && args[0] != "--json" {
		return x.usage()
	}
	records, err := x.engine.History()
	if err != nil {
		return x.fail(err)
	}
	// A bulk removal lists successful operations; the durable journal still
	// retains failures for interruption recovery and diagnostics.
	records = slices.DeleteFunc(records, func(r model.HistoryEntry) bool {
		return r.Status == "failed" && slices.Contains(r.CommandLine, "remove") && slices.Contains(r.CommandLine, "--all")
	})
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
		fmt.Fprintf(x.out, "  %s  %s  %s  %s\n", record.ID[:8], report.SafeText(record.Time), record.Status, report.SafeText(command))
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
	if slices.Contains(args, "--list") {
		if len(args) == 1 {
			return x.history(nil)
		}
		if len(args) == 2 && slices.Contains(args, "--json") {
			return x.history([]string{"--json"})
		}
		return x.usage()
	}
	for _, arg := range args {
		if arg == "--yes" && !x.yes {
			x.yes = true
		} else if id == "" && commandName.MatchString(arg) {
			id = arg
		} else {
			return x.usage()
		}
	}
	if !x.tty && (id == "" || !x.yes) {
		return x.usage()
	}
	records, err := x.engine.History()
	if err != nil {
		return x.fail(err)
	}
	if len(records) == 0 {
		if id != "" {
			return x.fail(errors.New(report.TODO_UndoUnavailable))
		}
		fmt.Fprintln(x.out, report.HistoryEmpty)
		return 0
	}
	if id == "" {
		for i, r := range records {
			fmt.Fprintf(x.out, "  %d  %s  %s\n", i+1, r.ID[:8], report.SafeText(r.Action))
		}
		fmt.Fprint(x.out, report.TODO_UndoChoose)
		line, err := x.in.ReadString('\n')
		if err != nil {
			return x.fail(err)
		}
		line = strings.TrimSpace(line)
		if line == "" || line == "q" {
			return 0
		}
		n, err := strconv.Atoi(line)
		if err != nil || n < 1 || n > len(records) {
			return x.usage()
		}
		id = records[n-1].ID
	}
	i := -1
	if id == "last" {
		i = slices.IndexFunc(records, func(r model.HistoryEntry) bool { return r.Status == "done" && r.Undo.Action != "" })
	} else {
		if len(id) < 8 {
			return x.usage()
		}
		for n, r := range records {
			if strings.HasPrefix(r.ID, id) {
				if i >= 0 {
					return x.fail(errors.New(report.TODO_UndoAmbiguous))
				}
				i = n
			}
		}
	}
	if i < 0 || records[i].Status != "done" || records[i].Undo.Action == "" {
		return x.fail(errors.New(report.TODO_UndoUnavailable))
	}
	record := records[i]
	if err := x.engine.MigrateState(); err != nil {
		return x.fail(err)
	}
	// Reload after migration so recorded backup paths use the active directory.
	records, err = x.engine.History()
	if err != nil {
		return x.fail(err)
	}
	i = slices.IndexFunc(records, func(r model.HistoryEntry) bool { return r.ID == record.ID })
	if i < 0 || records[i].Status != "done" {
		return x.fail(errors.New(report.TODO_UndoUnavailable))
	}
	record = records[i]
	regenerate := func(_ model.Action) (model.Action, model.Managers, error) {
		r := model.Report{}
		m := model.Managers{}
		if record.Undo.Action == "restore-unit" || record.Undo.Action == "restore-rc" {
			r = scan.Scan(cfg)
			if r.ScanStatus == "partial" {
				return model.Action{}, m, errors.New(report.IncompleteWriteScan)
			}
			m = scan.Managers(cfg, r)
			argv := record.Undo.Argv
			if record.Undo.Action == "restore-unit" && apply.Allowed(record.Undo.Action, argv, m) && filepath.Base(argv[0]) == "brew" {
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
		action := rules.UndoAction(record, evidence)
		if record.Undo.Action == "restore-rc" {
			for _, t := range r.Tools {
				if t.ActiveCopyID != "" {
					action.ActiveNames = append(action.ActiveNames, t.Name)
				}
			}
			slices.Sort(action.ActiveNames)
		}
		return action, m, nil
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
