package tui

import (
	"fmt"
	"github.com/Feng6611/beaver/internal/report"
	"github.com/Feng6611/beaver/internal/workflow"
	tea "github.com/charmbracelet/bubbletea"
	"strings"
)

type ChecklistSubmitMsg struct{ Selected []workflow.ActionID }
type Checklist struct {
	Theme                 Theme
	Width, Height, Cursor int
	Groups                []workflow.PlanGroup
	Selected              map[workflow.ActionID]bool
}

func NewChecklist(t Theme, p workflow.Plan) Checklist {
	c := Checklist{Theme: t, Groups: p.Groups, Selected: map[workflow.ActionID]bool{}}
	for _, g := range c.Groups {
		for _, r := range g.Rows {
			if r.Eligible && r.DefaultSelected {
				c.Selected[r.ID] = true
			}
		}
	}
	rows := c.rows()
	for c.Cursor < len(rows) && !rows[c.Cursor].Eligible {
		c.Cursor++
	}
	if c.Cursor >= len(rows) {
		c.Cursor = 0
	}
	return c
}
func (c *Checklist) SetSize(w, h int) { c.Width = w; c.Height = h }
func (c Checklist) rows() []workflow.PlanRow {
	var rows []workflow.PlanRow
	for _, g := range c.Groups {
		rows = append(rows, g.Rows...)
	}
	return rows
}
func (c *Checklist) Update(msg tea.Msg) tea.Cmd {
	rows := c.rows()
	if c.Selected == nil {
		c.Selected = map[workflow.ActionID]bool{}
	}
	switch {
	case Match(msg, "up", "k"):
		for i := c.Cursor - 1; i >= 0; i-- {
			if rows[i].Eligible {
				c.Cursor = i
				break
			}
		}
	case Match(msg, "down", "j"):
		for i := c.Cursor + 1; i < len(rows); i++ {
			if rows[i].Eligible {
				c.Cursor = i
				break
			}
		}
	case Match(msg, " ", "space"):
		if c.Cursor < len(rows) && rows[c.Cursor].Eligible {
			id := rows[c.Cursor].ID
			c.Selected[id] = !c.Selected[id]
		}
	case Match(msg, "a"):
		for _, r := range rows {
			c.Selected[r.ID] = r.Eligible && r.Risk == "low"
		}
	case Match(msg, "enter"):
		var ids []workflow.ActionID
		for _, r := range rows {
			if r.Eligible && c.Selected[r.ID] {
				ids = append(ids, r.ID)
			}
		}
		return func() tea.Msg { return ChecklistSubmitMsg{ids} }
	}
	return nil
}
func (c Checklist) View() string {
	var lines []string
	index, count, cursorLine := 0, 0, 0
	for _, g := range c.Groups {
		lines = append(lines, c.Theme.Primary.Render(SymSection+" "+report.SafeText(g.Title)))
		for _, r := range g.Rows {
			mark := SymUnchecked
			if c.Selected[r.ID] {
				mark = c.Theme.Safe.Render(SymChecked)
				if r.Eligible {
					count++
				}
			}
			cursor := "  "
			if index == c.Cursor {
				cursor = SymCursor + " "
				cursorLine = len(lines)
			}
			risk := report.SafeText(r.Risk)
			switch r.Risk {
			case "medium":
				risk = c.Theme.Warn.Render(risk)
			case "high":
				risk = c.Theme.Danger.Render(risk)
			}
			label := report.SafeText(r.Title)
			if index == c.Cursor {
				label = c.Theme.Accent.Render(label)
			}
			line := cursor + mark + " " + label + " " + risk
			if !r.Eligible {
				line = c.Theme.Muted.Render(cursor + SymUnchecked + " " + report.SafeText(r.Title) + " " + report.SafeText(r.DisabledReason))
			}
			lines = append(lines, line)
			if r.ObservedVersionNote != "" {
				lines = append(lines, c.Theme.Muted.Render("    "+report.SafeText(r.ObservedVersionNote)))
			}
			if r.Subtitle != "" {
				lines = append(lines, c.Theme.Muted.Render("    "+report.SafeText(r.Subtitle)))
			}
			for _, d := range r.Details {
				lines = append(lines, c.Theme.Muted.Render("    "+SymDetail+" "+report.SafeText(d)))
			}
			index++
		}
	}
	if c.Height > 0 {
		n := max(0, c.Height-2)
		start := max(0, cursorLine-n+1)
		if start+n > len(lines) {
			start = max(0, len(lines)-n)
		}
		lines = lines[start:min(len(lines), start+n)]
	}
	lines = append(lines, fmt.Sprintf(report.TUISelectedCount, count), RenderHelpBar(c.Theme, c.Width, report.TUIKeyMove, report.TUIKeySelect, report.TUIKeySafeOnly, report.TUIKeyReview, report.TUIKeyBack))
	return fit(strings.Join(lines, "\n"), c.Width, c.Height)
}
