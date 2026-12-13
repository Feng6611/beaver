package tui

import (
	"github.com/Feng6611/beaver/internal/workflow"
	tea "github.com/charmbracelet/bubbletea"
	"strings"
	"testing"
)

func key(s string) tea.KeyMsg { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)} }
func TestNoColorAndSanitization(t *testing.T) {
	theme := NewTheme(nil, true)
	h := HomeMenu{Theme: theme, Status: "x\x1b[31m"}
	if strings.Contains(h.View(), "\x1b") {
		t.Fatal("escape in view")
	}
	if strings.Contains(theme.Primary.Render("x"), "\x1b") {
		t.Fatal("color emitted")
	}
}
func TestComponents(t *testing.T) {
	s := Spinner{Generation: 2}
	s.Update(TickMsg{Generation: 1})
	if s.Frame != 0 {
		t.Fatal("stale tick")
	}
	s.Update(TickMsg{Generation: 2})
	if s.Frame != 1 {
		t.Fatal("tick ignored")
	}
	h := HomeMenu{}
	h.Update(tea.KeyMsg{Type: tea.KeyDown})
	if h.Cursor != 1 {
		t.Fatal("menu")
	}
	f := FilterList{Items: []FilterItem{{Title: "node"}, {Title: "go"}}}
	f.Update(key("/"))
	f.Update(key("g"))
	if len(f.visible()) != 1 {
		t.Fatal("filter")
	}
	p := workflow.Plan{Groups: []workflow.PlanGroup{{Rows: []workflow.PlanRow{{ID: "a", Eligible: true, Risk: "low"}, {ID: "b", Eligible: false, Risk: "low"}}}}}
	c := NewChecklist(Theme{}, p)
	c.Update(key("a"))
	if !c.Selected["a"] || c.Selected["b"] {
		t.Fatal("safe selection")
	}
	hi := HighRiskConfirm{Row: workflow.PlanRow{RequiresTypedID: "unit"}, Input: "wrong"}
	if cmd := hi.Update(tea.KeyMsg{Type: tea.KeyEnter}); cmd != nil || !hi.Mismatch {
		t.Fatal("mismatch accepted")
	}
	confirm := PlanConfirm{Rows: []workflow.PlanRow{{Risk: "medium"}}}
	if confirm.Update(tea.KeyMsg{Type: tea.KeyEnter}) != nil {
		t.Fatal("medium not separately confirmed")
	}
	if confirm.Update(tea.KeyMsg{Type: tea.KeyEnter}) == nil {
		t.Fatal("confirmation missing")
	}
	progress := ProgressRunner{}
	progress.Update(workflow.ActionResult{ID: "a", Phase: workflow.Done})
	if progress.Phases["a"] != workflow.Done {
		t.Fatal("progress")
	}
}
