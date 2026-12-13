package tui

import (
	"fmt"
	"slices"
	"strings"

	"github.com/Feng6611/beaver/internal/report"
	"github.com/Feng6611/beaver/internal/workflow"
	tea "github.com/charmbracelet/bubbletea"
)

type ChecklistSubmitMsg struct{ Selected []workflow.ActionID }
type ChecklistInspectMsg struct{ Target string }

type Checklist struct {
	Theme                 Theme
	Width, Height, Cursor int
	Groups                []workflow.PlanGroup
	Selected              map[workflow.ActionID]bool
	TableMode, Single     bool
	Tabs                  []string
	ActiveTab             int
}

func selectableRow(r workflow.PlanRow) bool { return r.Eligible || r.InspectTarget != "" || r.ReadOnly }

func NewChecklist(t Theme, p workflow.Plan) Checklist {
	c := Checklist{Theme: t, Groups: p.Groups, Selected: map[workflow.ActionID]bool{}}
	seenSrc := map[string]bool{}
	var srcs []string
	for _, g := range c.Groups {
		for _, r := range g.Rows {
			if r.Eligible && r.DefaultSelected {
				c.Selected[r.ID] = true
			}
			if r.Source != "" || r.CurrentVersion != "" {
				c.TableMode = true
			}
			if r.Source != "" && !seenSrc[r.Source] {
				seenSrc[r.Source] = true
				srcs = append(srcs, r.Source)
			}
		}
	}
	if c.TableMode && len(srcs) > 0 {
		c.Tabs = append([]string{report.TUISourceAll}, srcs...)
	}
	c.resetCursor()
	return c
}

func (c *Checklist) resetCursor() {
	rows := c.rows()
	c.Cursor = 0
	for c.Cursor < len(rows) && !selectableRow(rows[c.Cursor]) {
		c.Cursor++
	}
	if c.Cursor >= len(rows) {
		c.Cursor = 0
	}
}

func (c *Checklist) SetSize(w, h int) { c.Width = w; c.Height = h }

func (c Checklist) matchesTab(r workflow.PlanRow) bool {
	if len(c.Tabs) == 0 || c.ActiveTab == 0 || c.ActiveTab >= len(c.Tabs) {
		return true
	}
	return strings.EqualFold(r.Source, c.Tabs[c.ActiveTab])
}

func (c Checklist) rows() []workflow.PlanRow {
	var rows []workflow.PlanRow
	for _, g := range c.Groups {
		for _, r := range g.Rows {
			if c.matchesTab(r) {
				rows = append(rows, r)
			}
		}
	}
	return rows
}

func (c Checklist) allRows() []workflow.PlanRow {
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
	case Match(msg, "tab") && len(c.Tabs) > 1:
		clear(c.Selected)
		c.ActiveTab = (c.ActiveTab + 1) % len(c.Tabs)
		c.resetCursor()
	case Match(msg, "up", "k"):
		for i := c.Cursor - 1; i >= 0; i-- {
			if selectableRow(rows[i]) {
				c.Cursor = i
				break
			}
		}
	case Match(msg, "down", "j"):
		for i := c.Cursor + 1; i < len(rows); i++ {
			if selectableRow(rows[i]) {
				c.Cursor = i
				break
			}
		}
	case Match(msg, " ", "space"):
		if c.Cursor < len(rows) && rows[c.Cursor].Eligible {
			id := rows[c.Cursor].ID
			selected := c.Selected[id]
			if c.Single {
				clear(c.Selected)
			}
			c.Selected[id] = !selected
		}
	case !c.Single && Match(msg, "a", "A"):
		anySelected := false
		for _, r := range rows {
			if r.Eligible && c.Selected[r.ID] {
				anySelected = true
				break
			}
		}
		for _, r := range rows {
			if anySelected {
				c.Selected[r.ID] = false
			} else {
				c.Selected[r.ID] = r.Eligible && r.Risk == "low"
			}
		}
	case Match(msg, "enter"):
		if c.Cursor < len(rows) && rows[c.Cursor].ReadOnly && !slices.ContainsFunc(rows, func(r workflow.PlanRow) bool { return c.Selected[r.ID] }) {
			return nil
		}
		if c.Cursor < len(rows) && !rows[c.Cursor].Eligible && rows[c.Cursor].InspectTarget != "" {
			target := rows[c.Cursor].InspectTarget
			return func() tea.Msg { return ChecklistInspectMsg{Target: target} }
		}
		if c.Single && c.Cursor < len(rows) && rows[c.Cursor].Eligible && !slices.ContainsFunc(rows, func(r workflow.PlanRow) bool { return c.Selected[r.ID] }) {
			id := rows[c.Cursor].ID
			return func() tea.Msg { return ChecklistSubmitMsg{[]workflow.ActionID{id}} }
		}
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

func (c Checklist) tooSmall() bool {
	return (c.Width > 0 && c.Width < 44) || (c.Height > 0 && c.Height < 5) || c.TableMode && c.Height > 0 && c.Height < 9
}
func (c Checklist) View() string {

	if c.TableMode {
		return c.viewTable()
	}
	return c.viewList()
}

func (c Checklist) viewTable() string {
	var headerLines []string
	if len(c.Tabs) > 0 {
		counts := map[string]int{}
		total := 0
		for _, r := range c.allRows() {
			total++
			if r.Source != "" {
				counts[strings.ToLower(r.Source)]++
			}
		}
		tabs := make([]string, len(c.Tabs))
		for i, tab := range c.Tabs {
			n := total
			if i > 0 {
				n = counts[strings.ToLower(tab)]
			}
			label := fmt.Sprintf("%s(%d)", tab, n)
			if i == c.ActiveTab {
				tabs[i] = c.Theme.Primary.Render("[" + label + "]")
			} else {
				tabs[i] = c.Theme.Muted.Render(label)
			}
		}
		headerLines = append(headerLines, strings.Join(tabs, " "))
	}
	headerLines = append(headerLines, c.Theme.Muted.Render(fmt.Sprintf("      %-24s %-6s %-11s %-11s %s", "PACKAGE", "SRC", "CURRENT", "LATEST", "TYPE")))
	ruleW := 76
	if c.Width > 2 {
		ruleW = min(c.Width-2, 96)
	}
	headerLines = append(headerLines, c.Theme.Dim.Render("  "+strings.Repeat("─", max(1, ruleW))))

	var bodyLines []string
	index, cursorLine := 0, 0
	for _, g := range c.Groups {
		var groupRows []workflow.PlanRow
		for _, r := range g.Rows {
			if c.matchesTab(r) {
				groupRows = append(groupRows, r)
			}
		}
		if len(groupRows) == 0 {
			continue
		}
		if len(c.Groups) > 1 {
			bodyLines = append(bodyLines, c.Theme.Primary.Render(SymSection+" "+report.SafeText(g.Title)))
		}
		for _, r := range groupRows {
			cursor := "  "
			if index == c.Cursor {
				cursor = SymCursor + " "
				cursorLine = len(bodyLines)
			}
			markRaw := SymUnchecked
			markStyled := c.Theme.Muted.Render(SymUnchecked)
			if !r.Eligible {
				markRaw = " – "
				markStyled = c.Theme.Dim.Render(" – ")
			} else if c.Selected[r.ID] {
				markRaw = SymChecked
				markStyled = c.Theme.Safe.Render(SymChecked)
			}
			pkg := fmt.Sprintf("%-24s", truncateCol(report.SafeText(r.Title), 24))
			src := fmt.Sprintf("%-6s", truncateCol(report.SafeText(r.Source), 6))
			cur := fmt.Sprintf("%-11s", truncateCol(report.SafeText(r.CurrentVersion), 11))
			lat := fmt.Sprintf("%-11s", truncateCol(report.SafeText(r.LatestVersion), 11))
			typ := report.SafeText(r.Change)
			if !r.Eligible && r.DisabledReason != "" {
				typ = truncateCol(report.SafeText(r.DisabledReason), 16)
			}
			var line string
			if !r.Eligible {
				line = c.Theme.Muted.Render(cursor + markRaw + " " + pkg + " " + src + " " + cur + " " + lat + " " + typ)
			} else if index == c.Cursor {
				full := cursor + markRaw + " " + pkg + " " + src + " " + cur + " " + lat + " " + typ
				if c.Width > 0 && len([]rune(full)) < c.Width {
					full += strings.Repeat(" ", c.Width-len([]rune(full)))
				}
				line = c.Theme.Selected.Render(full)
			} else {
				typStyled := c.Theme.Muted.Render(typ)
				if r.Change == "major" {
					typStyled = c.Theme.Warn.Render(typ)
				} else if r.Change == "minor" || r.Change == "patch" {
					typStyled = c.Theme.Safe.Render(typ)
				}
				line = cursor + markStyled + " " + pkg + " " + c.Theme.Muted.Render(src) + " " + c.Theme.Muted.Render(cur) + " " + c.Theme.Safe.Render(lat) + " " + typStyled
			}
			bodyLines = append(bodyLines, line)
			index++
		}
	}

	selectedCount := 0
	for _, r := range c.rows() {
		if r.Eligible && c.Selected[r.ID] {
			selectedCount++
		}
	}

	if c.Height > 0 {
		avail := max(0, c.Height-len(headerLines)-3)
		if len(bodyLines) > avail {
			start := max(0, cursorLine-avail+1)
			if start+avail > len(bodyLines) {
				start = max(0, len(bodyLines)-avail)
			}
			bodyLines = bodyLines[start:min(len(bodyLines), start+avail)]
		}
	}

	helpItems := []string{report.TUIKeyMove, report.TUIKeySelect}
	if len(c.Tabs) > 1 {
		helpItems = append(helpItems, report.TUIKeySourceTab)
	}
	if !c.Single {
		helpItems = append(helpItems, "A Low/None")
	}
	helpItems = append(helpItems, report.TUIKeyReview, report.TUIKeyBack)
	lines := append(headerLines, bodyLines...)
	if rows := c.rows(); c.Cursor < len(rows) {
		v := rows[c.Cursor]
		info := v.Subtitle
		if v.DisabledReason != "" {
			info = v.DisabledReason
		}
		lines = append(lines, report.SafeText(info))
	}
	lines = append(lines, c.Theme.Muted.Render(fmt.Sprintf(report.TUISelectedCount, selectedCount)), RenderHelpBar(c.Theme, c.Width, helpItems...))
	return fit(strings.Join(lines, "\n"), c.Width, c.Height)
}

func (c Checklist) viewList() string {
	var lines []string
	index, count, cursorLine := 0, 0, 0
	for _, g := range c.Groups {
		if len(g.Rows) == 0 {
			continue
		}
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
				if r.InspectTarget != "" {
					rowText := cursor + c.Theme.Warn.Render("◎") + " " + label
					if r.DisabledReason != "" {
						rowText += "  " + c.Theme.Muted.Render(report.SafeText(r.DisabledReason))
					}
					line = rowText
				} else {
					line = c.Theme.Muted.Render(cursor + " –  " + report.SafeText(r.Title))
				}
			}
			lines = append(lines, line)
			if r.ReadOnly && r.DisabledReason != "" {
				lines = append(lines, wrapLines([]string{"    " + r.DisabledReason}, c.Width)...)
			}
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
		start := max(0, cursorLine-n/2)
		if start+n > len(lines) {
			start = max(0, len(lines)-n)
		}
		lines = lines[start:min(len(lines), start+n)]
	}
	help := []string{report.TUIKeyMove, report.TUIKeySelect}
	if !c.Single {
		help = append(help, "A Low risk/None")
	}
	help = append(help, report.TUIKeyReview, report.TUIKeyBack)
	if count == 0 && !slices.ContainsFunc(c.rows(), func(r workflow.PlanRow) bool { return r.Eligible }) {
		help = []string{report.TUIKeyMove, report.TUIKeyBack}
		if slices.ContainsFunc(c.rows(), func(r workflow.PlanRow) bool { return r.InspectTarget != "" }) {
			help = append(help, report.TUIKeyOpen)
		}
	}
	lines = append(lines, fmt.Sprintf(report.TUISelectedCount, count), RenderHelpBar(c.Theme, c.Width, help...))
	return fit(strings.Join(lines, "\n"), c.Width, c.Height)
}
