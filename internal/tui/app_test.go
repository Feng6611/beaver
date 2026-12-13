package tui

import (
	"context"
	"github.com/Feng6611/beaver/internal/report"
	"strings"
	"testing"

	"github.com/Feng6611/beaver/internal/model"
	"github.com/Feng6611/beaver/internal/workflow"
	tea "github.com/charmbracelet/bubbletea"
)

func TestAppInventoryAndBrowseReturn(t *testing.T) {
	a := NewApp(workflow.Service{}, NewTheme(nil, true), RouteHome, workflow.Request{}, false)
	if a.home.Badges[0] == "" {
		t.Fatal("missing initial scan badge")
	}
	snapshot := workflow.Snapshot{Report: model.Report{Tools: []model.Tool{{Name: "git", UnitCount: 1, Copies: []model.Copy{{Path: "/bin/git", Channel: "manual", OnPath: true}}}, {Name: "go", UnitCount: 1, Copies: []model.Copy{{Path: "/bin/go", Channel: "manual", OnPath: true}}}}}}
	a.Update(inventoryMsg{snapshot: snapshot})
	if len(a.list.Items) != 2 {
		t.Fatalf("got %d items", len(a.list.Items))
	}
	a.push(RouteList)
	a.list.Query = "g"
	a.list.Cursor = 1
	a.Update(ItemSelectMsg{Item: a.list.Items[1]})
	if a.route != RouteWhy {
		t.Fatal("did not open detail")
	}
	a.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if a.route != RouteList || a.list.Query != "g" || a.list.Cursor != 1 {
		t.Fatal("browse state lost")
	}
}
func TestAppIgnoresStaleInventory(t *testing.T) {
	a := NewApp(workflow.Service{}, NewTheme(nil, true), RouteHome, workflow.Request{}, false)
	a.generation = 1
	a.Update(inventoryMsg{generation: 0, snapshot: workflow.Snapshot{Report: model.Report{Tools: []model.Tool{{Name: "stale"}}}}})
	if a.hasSnapshot {
		t.Fatal("accepted stale inventory")
	}
}

func TestPlanConfirmationAndHighRisk(t *testing.T) {
	theme := NewTheme(nil, true)
	a := NewApp(workflow.Service{}, theme, RouteFix, workflow.Request{}, false)
	row := workflow.PlanRow{ID: "path", Title: "PATH", Risk: "medium", Eligible: true}
	a.plan = workflow.Plan{Groups: []workflow.PlanGroup{{Rows: []workflow.PlanRow{row}}}}
	a.review([]workflow.ActionID{"path"})
	if a.stage != "confirm" {
		t.Fatal(a.stage)
	}
	_, cmd := a.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd != nil {
		t.Fatal("medium requires two confirmations")
	}
	_, cmd = a.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil || !cmd().(PlanApprovedMsg).Approval.MediumConfirmed {
		t.Fatal("medium confirmation missing")
	}
	a.route = RouteRemove
	a.Options.Why.Name = "node"
	a.plan = workflow.Plan{Groups: []workflow.PlanGroup{{Rows: []workflow.PlanRow{{ID: "unit", UnitID: "npm:node", RequiresTypedID: "npm:node", RequiresForce: true, Eligible: true}}}}}
	a.review([]workflow.ActionID{"unit"})
	if a.ExitCode != 2 || !strings.Contains(a.hint, report.TUIForceRequiredHint[:8]) {
		t.Fatalf("missing force hint: %q", a.hint)
	}
	a.Force = true
	a.review([]workflow.ActionID{"unit"})
	if a.stage != "high" {
		t.Fatal(a.stage)
	}
	a.high.Input = "wrong"
	a.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if !a.high.Mismatch {
		t.Fatal("accepted wrong unit")
	}
	a.high.Input = "npm:node"
	_, cmd = a.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("correct unit rejected")
	}
	a.Update(cmd())
	if a.stage != "confirm" {
		t.Fatal(a.stage)
	}
}
func TestInterruptReadAndWrite(t *testing.T) {
	a := NewApp(workflow.Service{}, NewTheme(nil, true), RouteFix, workflow.Request{}, false)
	ctx, cancel := context.WithCancel(context.Background())
	a.cancel = cancel
	a.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
	if ctx.Err() == nil || !a.Interrupted || a.ExitCode != 130 {
		t.Fatal("read not canceled")
	}
	a = NewApp(workflow.Service{}, NewTheme(nil, true), RouteFix, workflow.Request{}, false)
	run, err := workflow.Start(workflow.Plan{}, workflow.Approval{})
	if err != nil {
		t.Fatal(err)
	}
	a.run = run
	a.writing = true
	_, cmd := a.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
	if cmd != nil || !a.progress.Interrupting {
		t.Fatal("write interrupted early")
	}
	_, cmd = a.Update(stepMsg{})
	if cmd == nil || a.ExitCode != 130 || !a.progress.Finished {
		t.Fatal("write did not finish safely")
	}
}
func TestUndoEmptyAndUpgradeSpinner(t *testing.T) {
	a := NewApp(workflow.Service{}, NewTheme(nil, true), RouteUndo, workflow.Request{}, false)
	a.stage = "checklist"
	a.checklist = NewChecklist(a.Theme, workflow.Plan{})
	_, cmd := a.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("undo did not submit")
	}
	_, cmd = a.Update(cmd())
	if cmd == nil || a.ExitCode != 0 {
		t.Fatal("empty undo did not dismiss")
	}
	a.route = RouteUpgrade
	a.stage = "loading"
	if !strings.Contains(a.View(), report.TUICheckingUpdates) {
		t.Fatal("missing update spinner")
	}
}

func TestUpgradePreparedChecklistAndEmptyExecution(t *testing.T) {
	a := NewApp(workflow.Service{}, NewTheme(nil, true), RouteUpgrade, workflow.Request{}, false)
	a.stage = "loading"
	a.generation = 2
	p := workflow.Plan{Groups: []workflow.PlanGroup{{Rows: []workflow.PlanRow{{ID: "patch", Title: "patch", Eligible: true, DefaultSelected: true, ObservedVersionNote: report.TUIBadgeObservedVersion}, {ID: "blocked", Title: "blocked", DisabledReason: "blocked"}}}}}
	a.Update(planMsg{generation: 2, route: RouteUpgrade, plan: p})
	if a.stage != "checklist" || !a.checklist.Selected["patch"] || !strings.Contains(a.View(), report.TUIBadgeObservedVersion) {
		t.Fatal("upgrade checklist")
	}
	// An empty run is safe and produces a final transcript without invoking a writer.
	cmd := a.start(workflow.Approval{})
	if cmd == nil || !a.progress.Finished || a.ExitCode != 0 || a.Transcript == "" {
		t.Fatal("empty execution")
	}
}
func TestUndoDirectPreview(t *testing.T) {
	a := NewApp(workflow.Service{}, NewTheme(nil, true), RouteUndo, workflow.Request{Undo: workflow.UndoOptions{ID: "last"}}, false)
	a.generation = 1
	p := workflow.Plan{Groups: []workflow.PlanGroup{{Rows: []workflow.PlanRow{{ID: "record", Title: "restore", Risk: "medium", Eligible: true, Details: []string{"restore-trash"}}}}}}
	a.Update(planMsg{generation: 1, route: RouteUndo, plan: p})
	if a.stage != "confirm" || !strings.Contains(a.View(), "restore-trash") {
		t.Fatal("missing restore preview")
	}
}
