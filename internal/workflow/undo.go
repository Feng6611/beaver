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
)

func (s Service) PrepareUndo(ctx context.Context, opts UndoOptions) (Plan, error) {
	if err := ctx.Err(); err != nil {
		return Plan{}, err
	}
	records, err := s.Engine.History()
	if err != nil {
		return Plan{}, err
	}
	if opts.ID != "" {
		if opts.ID == "last" {
			i := slices.IndexFunc(records, func(r model.HistoryEntry) bool { return r.Status == "done" && r.Undo.Action != "" })
			if i < 0 {
				return Plan{}, errors.New(report.UndoUnavailable)
			}
			records = records[i : i+1]
		} else {
			if len(opts.ID) < 8 {
				return Plan{}, errors.New(report.UndoUnavailable)
			}
			filtered := []model.HistoryEntry{}
			for _, r := range records {
				if strings.HasPrefix(r.ID, opts.ID) {
					filtered = append(filtered, r)
				}
			}
			if len(filtered) > 1 {
				return Plan{}, errors.New(report.UndoAmbiguous)
			}
			if len(filtered) == 0 {
				return Plan{}, errors.New(report.UndoUnavailable)
			}
			records = filtered
		}
	}
	p := Plan{verify: s.verifyUnit, engine: s.Engine, argv: s.Argv, Groups: []PlanGroup{{Title: report.TUITitleUndo}}}
	for _, record := range records {
		record := record
		v := PlanRow{ID: ActionID(record.ID), Title: record.Action, Subtitle: record.UnitID, UnitID: record.UnitID, Risk: "medium", Eligible: record.Status == "done" && record.Undo.Action != "", Reversible: false, action: model.Action{UndoID: record.ID}}
		v.ReadOnly = !v.Eligible
		v.Details = []string{record.Time + " · " + record.Status + " · " + record.ID, record.Undo.Action, record.Before.Path}
		if len(record.Undo.Argv) > 0 {
			v.Details = append(v.Details, report.ActionCommand(record.Undo.Argv))
			if filepath.Base(record.Undo.Argv[0]) == "brew" {
				v.Details = append(v.Details, "Homebrew may install a different version")
			} else {
				v.Details = append(v.Details, report.NpmScriptsDisabled)
			}
		}
		if !v.Eligible {
			v.DisabledReason = report.UndoUnavailable
		}
		v.refresh = func(_ model.Action) (model.Action, apply.Managers, error) { return s.undoAction(record.ID) }
		p.Groups[0].Rows = append(p.Groups[0].Rows, v)
	}
	return p, nil
}
func (s Service) undoAction(id string) (model.Action, model.Managers, error) {
	records, err := s.Engine.History()
	if err != nil {
		return model.Action{}, model.Managers{}, err
	}
	i := slices.IndexFunc(records, func(r model.HistoryEntry) bool { return r.ID == id && r.Status == "done" && r.Undo.Action != "" })
	if i < 0 {
		return model.Action{}, model.Managers{}, errors.New(report.UndoUnavailable)
	}
	rec := records[i]
	r := model.Report{}
	m := model.Managers{}
	if rec.Undo.Action == "restore-unit" || rec.Undo.Action == "restore-rc" {
		r = scan.Scan(s.Config)
		if r.ScanStatus == "partial" {
			return model.Action{}, m, errors.New(report.IncompleteWriteScan)
		}
		m = scan.Managers(s.Config, r)
		argv := rec.Undo.Argv
		if rec.Undo.Action == "restore-unit" && apply.Allowed(rec.Undo.Action, argv, m) && filepath.Base(argv[0]) == "brew" {
			origin, blocked := update.BrewOrigin(s.Config, argv)
			if blocked != "" {
				return model.Action{}, m, errors.New(blocked)
			}
			if origin != rec.Undo.Origin {
				return model.Action{}, m, fmt.Errorf(report.UndoConflict, rec.Before.Path)
			}
		}
	}
	evidence, err := s.Engine.UndoEvidence(rec, r, m)
	if err != nil {
		return model.Action{}, m, err
	}
	a := rules.UndoAction(rec, evidence)
	if a.Action == "restore-rc" {
		for _, t := range r.Tools {
			if t.ActiveCopyID != "" {
				a.ActiveNames = append(a.ActiveNames, t.Name)
			}
		}
		slices.Sort(a.ActiveNames)
	}
	return a, m, nil
}
