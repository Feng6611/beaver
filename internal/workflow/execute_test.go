package workflow

import (
	"context"
	"github.com/Feng6611/beaver/internal/apply"
	"github.com/Feng6611/beaver/internal/model"
	"testing"
)

func TestStartRejectsUnapprovedAndHighRisk(t *testing.T) {
	p := Plan{Groups: []PlanGroup{{Rows: []PlanRow{{ID: "high", Eligible: true, Risk: "high", RequiresForce: true, RequiresTypedID: "unit"}, {ID: "disabled"}, {ID: "medium", Eligible: true, Risk: "medium"}}}}}
	cases := []Approval{{Selected: []ActionID{"disabled"}}, {Selected: []ActionID{"high"}}, {Selected: []ActionID{"high"}, Force: true, TypedUnitIDs: map[ActionID]string{"high": "wrong"}}, {Selected: []ActionID{"medium"}}}
	for _, a := range cases {
		if _, err := Start(p, a); err == nil {
			t.Fatal("accepted invalid approval")
		}
	}
	if _, err := Start(p, Approval{Selected: []ActionID{"high"}, Force: true, TypedUnitIDs: map[ActionID]string{"high": "unit"}}); err != nil {
		t.Fatal(err)
	}
}
func TestRunCancelledBeforeMutation(t *testing.T) {
	p := Plan{Groups: []PlanGroup{{Rows: []PlanRow{{ID: "x", Eligible: true, action: model.Action{}, refresh: func(model.Action) (model.Action, apply.Managers, error) {
		t.Fatal("unexpected refresh")
		return model.Action{}, apply.Managers{}, nil
	}}}}}}
	r, err := Start(p, Approval{Selected: []ActionID{"x"}})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	result, more := r.Step(ctx)
	if more || result.Phase != Skipped || r.Outcome().Skipped != 1 {
		t.Fatalf("unexpected result: %+v", result)
	}
}
func TestProjectionIsDetached(t *testing.T) {
	s := Snapshot{Report: model.Report{Tools: []model.Tool{{Name: "go", Copies: []model.Copy{{Path: "original", References: []model.Reference{{Detail: "source"}}}}}}}}
	view, err := s.Why(WhyOptions{Name: "go", All: true})
	if err != nil {
		t.Fatal(err)
	}
	view.Tools[0].Copies[0].References[0].Detail = "changed"
	if s.Report.Tools[0].Copies[0].References[0].Detail != "source" {
		t.Fatal("projection mutated snapshot")
	}
}
