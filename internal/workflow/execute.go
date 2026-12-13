package workflow

import (
	"context"
	"errors"
	"fmt"
	"github.com/Feng6611/beaver/internal/apply"
	"github.com/Feng6611/beaver/internal/report"
	"github.com/Feng6611/beaver/internal/rules"
	"reflect"
)

type Run struct {
	plan      Plan
	rows      []PlanRow
	next      int
	outcome   Outcome
	rcDigests map[string]string
}

func Start(plan Plan, approval Approval) (*Run, error) {
	byID := map[ActionID]PlanRow{}
	for _, g := range plan.Groups {
		for _, r := range g.Rows {
			if _, ok := byID[r.ID]; ok {
				return nil, fmt.Errorf("duplicate action ID %q", r.ID)
			}
			byID[r.ID] = r
		}
	}
	seen := map[ActionID]bool{}
	selected := map[ActionID]bool{}
	for _, id := range approval.Selected {
		r, ok := byID[id]
		if !ok || !r.Eligible || seen[id] {
			return nil, fmt.Errorf("invalid selection %q", id)
		}
		seen[id] = true
		selected[id] = true
		risk := r.action.Risk
		if r.action.UndoID != "" {
			risk = "medium"
		}
		if (risk == "medium" || r.Risk == "medium") && !approval.MediumConfirmed {
			return nil, errors.New(report.TUIMediumConfirmPrompt)
		}
		if r.RequiresForce && !approval.Force && !plan.force {
			return nil, errors.New(report.TUIHighRiskMismatch)
		}
		if r.RequiresTypedID != "" && approval.TypedUnitIDs[id] != r.RequiresTypedID {
			return nil, errors.New(report.TUIHighRiskMismatch)
		}
	}
	run := &Run{plan: plan, rcDigests: map[string]string{}}
	for _, g := range plan.Groups {
		for _, r := range g.Rows {
			if selected[r.ID] {
				run.rows = append(run.rows, r)
			}
		}
	}
	return run, nil
}
func (r *Run) Len() int { return len(r.rows) }
func (r *Run) Current() PlanRow {
	if r.next >= len(r.rows) {
		return PlanRow{}
	}
	return r.rows[r.next]
}
func (r *Run) Step(ctx context.Context) (ActionResult, bool) {
	if r.next >= len(r.rows) {
		return ActionResult{}, false
	}
	v := r.rows[r.next]
	r.next++
	result := ActionResult{ID: v.ID}
	if err := ctx.Err(); err != nil {
		result.Phase = Skipped
		result.Err = err
	} else {
		a := v.action
		if a.UndoID != "" {
			if err := r.plan.engine.MigrateState(); err != nil {
				result.Err = err
			} else {
				a, _, result.Err = v.refresh(a)
			}
		}
		if result.Err == nil && a.Action == "rc-disable-line" && r.rcDigests[a.Path] != "" {
			body, err := r.plan.engine.FS.ReadFile(a.Path)
			if err != nil || rules.Digest(body) != r.rcDigests[a.Path] {
				result.Err = apply.ErrChanged
			} else {
				current, _, err := v.refresh(a)
				if err != nil {
					result.Err = err
				} else {
					expected := a
					expected.Edit.Digest = current.Edit.Digest
					if current.Edit.Digest != r.rcDigests[a.Path] || !reflect.DeepEqual(current, expected) {
						result.Err = apply.ErrChanged
					} else {
						a = current
					}
				}
			}
		}
		if result.Err == nil {
			result.Entry, result.Err = r.plan.engine.Apply(a, r.plan.argv, v.refresh)
		}
		if result.Err == nil && a.Action == "rc-disable-line" {
			r.rcDigests[a.Path] = result.Entry.Undo.EditedHash
		}
		if result.Err == nil && r.plan.verify != nil && (a.Action == "upgrade-unit" || a.Action == "uninstall-unit" || a.Action == "restore-unit") {
			result.Err = r.plan.verify(a, v.LatestVersion)
		}
		switch {
		case errors.Is(result.Err, errUnverified):
			result.Phase = Unverified
		case result.Entry.JournalUncertain:
			result.Phase = JournalUncertain
		case result.Entry.RollbackFailed:
			result.Phase = RollbackFailed
		case result.Entry.RolledBack:
			result.Phase = RolledBack
		case errors.Is(result.Err, apply.ErrChanged):
			result.Phase = Changed
		case result.Err != nil:
			result.Phase = Failed
		default:
			result.Phase = Done
		}
	}
	switch result.Phase {
	case Done:
		r.outcome.Done++
		if result.Entry.Undo.Action != "" {
			r.outcome.UndoID = result.Entry.ID
		}
	case Unverified:
		r.outcome.Unverified++
	case Changed, Skipped:
		r.outcome.Skipped++
	case RolledBack:
		r.outcome.RolledBack++
	default:
		r.outcome.Failed++
	}
	r.outcome.Results = append(r.outcome.Results, result)
	return result, r.next < len(r.rows)
}
func (r *Run) Outcome() Outcome {
	o := r.outcome
	o.Results = append([]ActionResult(nil), o.Results...)
	return o
}
