package tui

import (
	"fmt"
	"github.com/Feng6611/beaver/internal/report"
	"github.com/Feng6611/beaver/internal/workflow"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"strings"
	"testing"
)

func TestHandoffViewsAndResize(t *testing.T) {
	theme := NewTheme(nil, true)
	h := HomeMenu{Theme: theme, Status: report.TUIScanning, Badges: [4]string{"720", "", "! 18", "! 12"}}
	h.SetSize(100, 30)
	view := h.View()
	for _, s := range []string{report.TUIMenuInstalledDesc, report.TUIMenuPathDesc, "! 18", "↑↓", report.TUIKeyHistory, report.TUIKeyReport} {
		if !strings.Contains(view, s) {
			t.Fatalf("missing %q", s)
		}
	}
	if cmd := h.Update(key("h")); cmd == nil {
		t.Fatal("expected HistoryMsg on h")
	} else if _, ok := cmd().(HistoryMsg); !ok {
		t.Fatal("expected HistoryMsg")
	}
	p := workflow.Plan{Groups: []workflow.PlanGroup{{Title: "group", Rows: []workflow.PlanRow{{ID: "one", Title: "one", Eligible: true, Risk: "low"}, {ID: "disabled", Title: "disabled"}, {ID: "two", Title: "two", Eligible: true, Risk: "medium"}, {ID: "inspect", Title: "node", InspectTarget: "node"}}}}}
	c := NewChecklist(theme, p)
	c.Update(tea.KeyMsg{Type: tea.KeyDown})
	if c.Cursor != 2 {
		t.Fatalf("did not skip disabled: %d", c.Cursor)
	}
	// First 'a' selects all safe (low) rows; second 'a' clears all (All/None toggle).
	c.Update(key("a"))
	if !c.Selected["one"] || c.Selected["two"] || c.Selected["disabled"] {
		t.Fatal("expected safe-only on first a")
	}
	c.Update(key("a"))
	if c.Selected["one"] || c.Selected["two"] {
		t.Fatal("expected clear-all on second a")
	}
	// Moving down onto an inspectable row and pressing Enter emits ChecklistInspectMsg.
	c.Update(tea.KeyMsg{Type: tea.KeyDown})
	if cmd := c.Update(tea.KeyMsg{Type: tea.KeyEnter}); cmd == nil {
		t.Fatal("expected ChecklistInspectMsg")
	} else if m, ok := cmd().(ChecklistInspectMsg); !ok || m.Target != "node" {
		t.Fatalf("unexpected inspect msg: %#v", m)
	}
	c.Cursor = 2
	c.SetSize(18, 4)
	view = c.View()
	if !strings.Contains(view, "two") {
		t.Fatalf("cursor not scrolled into view: %q", view)
	}
	f := FilterList{Theme: theme, Items: []FilterItem{{Title: "go", Source: "brew", MultiCopy: true}, {Title: "git", Source: "brew", MultiCopy: true}}}
	f.Query = "g"
	f.Update(tea.KeyMsg{Type: tea.KeyTab})
	if f.Query != "g" || f.Tab != 1 {
		t.Fatal("filter state lost")
	}
	f.SetSize(18, 4)
	f.Cursor = 1
	fv := f.View()
	if !strings.Contains(fv, "git") {
		t.Fatalf("cursor not visible: %q", fv)
	}
	for _, v := range []string{view, fv, h.View(), (PlanConfirm{Theme: theme}).View(), (HighRiskConfirm{Theme: theme}).View(), (ProgressRunner{Theme: theme}).View()} {
		if strings.Contains(v, "\x1b") {
			t.Fatal("unexpected ANSI")
		}
		for _, line := range strings.Split(v, "\n") {
			if (v == view || v == fv) && lipgloss.Width(line) > 18 {
				t.Fatalf("wide line %q", line)
			}
		}
	}
}
func TestHandoffConfirmAndProgress(t *testing.T) {
	theme := NewTheme(nil, true)
	p := PlanConfirm{Theme: theme, Rows: []workflow.PlanRow{{Risk: "medium", Reversible: true}}}
	if !strings.Contains(p.View(), report.TUIBadgeReversible) {
		t.Fatal("missing reversible badge")
	}
	if p.Update(tea.KeyMsg{Type: tea.KeyEnter}) != nil {
		t.Fatal("not separate")
	}
	if cmd := p.Update(tea.KeyMsg{Type: tea.KeyEnter}); cmd == nil || !cmd().(PlanApprovedMsg).Approval.MediumConfirmed {
		t.Fatal("medium confirmation")
	}
	h := HighRiskConfirm{Theme: theme, Row: workflow.PlanRow{ID: "id", RequiresTypedID: "unit"}, Input: "un"}
	h.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if !h.Mismatch {
		t.Fatal("no mismatch")
	}
	h.Update(key("it"))
	if h.Mismatch {
		t.Fatal("mismatch not cleared")
	}
	if cmd := h.Update(tea.KeyMsg{Type: tea.KeyEnter}); cmd == nil || cmd().(HighRiskConfirmedMsg).UnitID != "unit" {
		t.Fatal("exact input rejected")
	}
	phases := []workflow.StepPhase{workflow.Pending, workflow.Done, workflow.Failed, workflow.RollbackFailed, workflow.RolledBack, workflow.Changed, workflow.JournalUncertain, workflow.Skipped}
	progress := ProgressRunner{Theme: theme, Phases: map[workflow.ActionID]workflow.StepPhase{}, Interrupting: true, Finished: true, Outcome: workflow.Outcome{UndoID: "1234567890"}}
	for i, phase := range phases {
		id := workflow.ActionID(fmt.Sprint(i))
		progress.Rows = append(progress.Rows, workflow.PlanRow{ID: id, Title: string(id)})
		progress.Phases[id] = phase
	}
	v := progress.View()
	for _, want := range []string{report.TUIStateDone, report.TUIStateRollbackFailed, report.TUIStateJournalUncertain, report.TUIStoppingAfterStep, "beaver undo 12345678"} {
		if !strings.Contains(v, want) {
			t.Fatalf("missing %q", want)
		}
	}
}
