package tui

import (
	"fmt"
	"github.com/Feng6611/beaver/internal/model"
	"github.com/Feng6611/beaver/internal/workflow"
	tea "github.com/charmbracelet/bubbletea"
	"strings"
	"testing"
)

func TestInstalledIdentityAndSelection(t *testing.T) {
	a := NewApp(workflow.Service{}, NewTheme(nil, true), RouteList, workflow.Request{}, false)
	a.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	a.Update(inventoryMsg{snapshot: workflow.Snapshot{Report: model.Report{Tools: []model.Tool{
		{Name: "go", UnitCount: 1, Copies: []model.Copy{{ID: "a", UnitID: "one", Channel: "brew-formula", Level: "removable"}}},
		{Name: "tsc", UnitCount: 2, ActiveCopyID: "a", Copies: []model.Copy{{ID: "a", UnitID: "npm-a", Path: "/a", Channel: "npm-global", OnPath: true}, {ID: "b", UnitID: "npm-b", Path: "/b", Channel: "npm-global", OnPath: true}}},
	}}, Usage: map[string]workflow.UsageStats{"tsc": {Count: 4, Sources: []string{"zsh"}}}}})
	if a.home.Badges[2] != "1" || a.list.Items[0].ColStatus != "Off" || a.list.Items[0].ColUsed != "Unknown" || !strings.Contains(a.View(), "×4") {
		t.Fatal(a.View())
	}
	a.list.Cursor = 1
	_, cmd := a.Update(key("u"))
	_, cmd = a.Update(cmd())
	a.Update(cmd())
	if a.route != RouteWhy || !strings.Contains(a.View(), "4 entries in zsh") {
		t.Fatal(a.View())
	}
	a.Update(key("j"))
	a.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if a.route != RouteUpgrade || a.Options.Upgrade.Unit != "npm-b" {
		t.Fatal(a.Options)
	}
	a.Update(tea.KeyMsg{Type: tea.KeyEsc})
	a.Update(whyMsg{generation: a.generation, report: model.Report{Tools: []model.Tool{a.snapshot.Report.Tools[1]}}})
	a.Update(key("r"))
	if a.Options.Remove.Unit != "npm-b" {
		t.Fatal(a.Options)
	}
}
func TestNoHiddenApproval(t *testing.T) {
	var rows []workflow.PlanRow
	for i := 0; i < 30; i++ {
		src := "brew"
		if i >= 25 {
			src = "npm"
		}
		name := fmt.Sprintf("tool%d", i)
		rows = append(rows, workflow.PlanRow{ID: workflow.ActionID(name), Title: name, Source: src, Eligible: true, CurrentVersion: "1.0", LatestVersion: "1.1", Risk: "low"})
	}
	c := NewChecklist(Theme{}, workflow.Plan{Groups: []workflow.PlanGroup{{Rows: rows}}})
	c.Single = true
	c.Update(key(" "))
	c.Update(tea.KeyMsg{Type: tea.KeyTab})
	if len(c.Selected) > 0 {
		t.Fatal("retained hidden selection")
	}
	c.Update(key(" "))
	c.Update(key("j"))
	c.Update(key(" "))
	c.Update(key("j"))
	ids := c.Update(tea.KeyMsg{Type: tea.KeyEnter})().(ChecklistSubmitMsg).Selected
	if len(ids) != 1 || ids[0] != "tool1" {
		t.Fatal(ids)
	}
	p := PlanConfirm{Rows: rows, Width: 80, Height: 24}
	enter := tea.KeyMsg{Type: tea.KeyEnter}
	if !strings.Contains(p.View(), "1.0 → 1.1") || p.Update(enter) != nil {
		t.Fatal(p.View())
	}
	for range 4 {
		p.Update(key(" "))
	}
	if !strings.Contains(p.View(), "tool29") || p.Update(enter) == nil {
		t.Fatal(p.View())
	}
	p.SetSize(30, 4)
	if p.Update(enter) != nil {
		t.Fatal("approved tiny terminal")
	}
}

func TestInstalledBatchAndTabScope(t *testing.T) {
	a := NewApp(workflow.Service{}, NewTheme(nil, true), RouteList, workflow.Request{}, false)
	a.Update(inventoryMsg{snapshot: workflow.Snapshot{Report: model.Report{Tools: []model.Tool{
		{Name: "one", UnitCount: 1, Copies: []model.Copy{{UnitID: "pkg1", Channel: "brew-formula"}}},
		{Name: "two", UnitCount: 1, Copies: []model.Copy{{UnitID: "pkg2", Channel: "npm-global"}}},
	}}}})
	a.Update(key(" "))
	a.Update(key("j"))
	a.Update(key(" "))
	for _, k := range []string{"r", "u"} {
		_, cmd := a.Update(key(k))
		m := cmd().(ItemActionMsg)
		if len(m.Targets) != 2 || m.Targets[0].Unit != "pkg1" || m.Targets[1].Unit != "pkg2" {
			t.Fatal(m)
		}
	}
	a.Update(tea.KeyMsg{Type: tea.KeyTab})
	if len(a.list.Marked) != 0 {
		t.Fatal("marks survived source filter")
	}
	for _, route := range []Route{RouteRemove, RouteUpgrade, RouteFix} {
		a.route = route
		rows := []workflow.PlanRow{{ID: "one", Eligible: true, Source: "npm", Risk: "low"}, {ID: "two", Eligible: true, Source: "brew", Risk: "low"}}
		a.Update(planMsg{route: route, plan: workflow.Plan{Groups: []workflow.PlanGroup{{Rows: rows}}}})
		a.Update(key(" "))
		a.Update(key("j"))
		a.Update(key(" "))
		_, cmd := a.Update(tea.KeyMsg{Type: tea.KeyEnter})
		if ids := cmd().(ChecklistSubmitMsg).Selected; len(ids) != 2 {
			t.Fatal(route, ids)
		}
		a.Update(tea.KeyMsg{Type: tea.KeyTab})
		if len(a.checklist.Selected) > 0 {
			t.Fatal("hidden actions")
		}
	}
}
