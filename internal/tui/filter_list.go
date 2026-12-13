package tui

import (
	"fmt"
	"strings"

	"github.com/Feng6611/beaver/internal/report"
	tea "github.com/charmbracelet/bubbletea"
)

type FilterItem struct {
	ID, Title, Subtitle, Source string
	Kind                        string // "", "tool", "path"
	MultiCopy                   bool
	// Optional structured columns for crisp per-column visual hierarchy.
	ColTool, ColSrc, ColVer, ColUsed, ColStatus string
	StatusTone                                  string // "", "safe", "warn", "muted"
}
type ItemSelectMsg struct{ Item FilterItem }
type ItemActionMsg struct {
	Action string // "remove", "update"
	Item   FilterItem
}
type ListToggleMsg struct {
	Kind string // "deps", "sort"
}

type FilterList struct {
	Theme                      Theme
	Width, Height, Cursor, Tab int
	Query                      string
	Filtering                  bool
	Loading                    bool
	HideTabs                   bool
	EnableActions              bool
	Header                     string
	Items                      []FilterItem
}

var Sources = []string{report.TUISourceAll, "multi", "brew", "cask", "app", "npm", "nvm", "pip", "pkg", "mas", "manual"}

func (f *FilterList) SetSize(w, h int) { f.Width = w; f.Height = h }

// activeSources returns only tabs that have >0 items (plus All and the currently active tab)
// so the tab bar fits cleanly inside an 80-column terminal without clipping.
func (f FilterList) activeSources() []int {
	if len(f.Items) == 0 {
		out := make([]int, len(Sources))
		for i := range Sources {
			out[i] = i
		}
		return out
	}
	counts := map[string]int{}
	multi := 0
	for _, item := range f.Items {
		counts[strings.ToLower(item.Source)]++
		if item.MultiCopy {
			multi++
		}
	}
	out := []int{0}
	for i := 1; i < len(Sources); i++ {
		n := counts[strings.ToLower(Sources[i])]
		if i == 1 {
			n = multi
		}
		if n > 0 || i == f.Tab {
			out = append(out, i)
		}
	}
	return out
}

func (f FilterList) visible() []FilterItem {
	out := []FilterItem{}
	for _, v := range f.Items {
		if f.Tab == 1 {
			if !v.MultiCopy {
				continue
			}
		} else if f.Tab > 1 && !strings.EqualFold(v.Source, Sources[f.Tab]) {
			continue
		}
		if !strings.Contains(strings.ToLower(v.Title+" "+v.Subtitle), strings.ToLower(f.Query)) {
			continue
		}
		out = append(out, v)
	}
	return out
}

func (f *FilterList) Update(msg tea.Msg) tea.Cmd {
	if f.Filtering {
		if Match(msg, "enter", "esc") {
			f.Filtering = false
			return nil
		}
		if k, ok := msg.(tea.KeyMsg); ok {
			if k.Type == tea.KeyBackspace {
				r := []rune(f.Query)
				if len(r) > 0 {
					f.Query = string(r[:len(r)-1])
				}
			} else if k.Type == tea.KeyRunes {
				f.Query += string(k.Runes)
			}
			f.Cursor = 0
		}
		return nil
	}
	v := f.visible()
	switch {
	case Match(msg, "/"):
		f.Filtering = true
	case Match(msg, "tab") && !f.HideTabs:
		active := f.activeSources()
		pos := 0
		for i, idx := range active {
			if idx == f.Tab {
				pos = i
				break
			}
		}
		f.Tab = active[(pos+1)%len(active)]
		f.Cursor = 0
	case Match(msg, "up", "k"):
		if f.Cursor > 0 {
			f.Cursor--
		}
	case Match(msg, "down", "j"):
		if f.Cursor+1 < len(v) {
			f.Cursor++
		}
	case Match(msg, "enter"):
		if f.Cursor < len(v) {
			item := v[f.Cursor]
			return func() tea.Msg { return ItemSelectMsg{item} }
		}
	case f.EnableActions && Match(msg, "r", "R"):
		if f.Cursor < len(v) {
			item := v[f.Cursor]
			return func() tea.Msg { return ItemActionMsg{Action: "remove", Item: item} }
		}
	case f.EnableActions && Match(msg, "u", "U"):
		if f.Cursor < len(v) {
			item := v[f.Cursor]
			return func() tea.Msg { return ItemActionMsg{Action: "update", Item: item} }
		}
	case f.EnableActions && Match(msg, "l", "L"):
		return func() tea.Msg { return ListToggleMsg{Kind: "deps"} }
	case f.EnableActions && Match(msg, "s", "S"):
		return func() tea.Msg { return ListToggleMsg{Kind: "sort"} }
	}
	return nil
}

func (f FilterList) View() string {
	lines := []string{}
	if !f.HideTabs {
		counts := map[string]int{}
		multiCount := 0
		for _, item := range f.Items {
			counts[strings.ToLower(item.Source)]++
			if item.MultiCopy {
				multiCount++
			}
		}
		active := f.activeSources()
		tabs := make([]string, len(active))
		for pos, i := range active {
			source := Sources[i]
			label := source
			if len(f.Items) > 0 {
				n := len(f.Items)
				if i == 1 {
					n = multiCount
				} else if i > 1 {
					n = counts[strings.ToLower(source)]
				}
				label = fmt.Sprintf("%s(%d)", source, n)
			}
			if i == f.Tab {
				tabs[pos] = f.Theme.Primary.Render("[" + label + "]")
			} else {
				tabs[pos] = f.Theme.Muted.Render(label)
			}
		}
		lines = append(lines, strings.Join(tabs, " "))
	}
	query := report.SafeText(f.Query)
	if query == "" && !f.Filtering {
		query = f.Theme.Muted.Render(report.TUIFilterPlaceholder)
	}
	lines = append(lines, report.TUIFilterPrompt+query)
	if f.Loading {
		lines = append(lines, f.Theme.Muted.Render("  "+report.TUIScanningTools))
		lines = append(lines, RenderHelpBar(f.Theme, f.Width, report.TUIKeyBack, report.TUIKeyQuit))
		return fit(strings.Join(lines, "\n"), f.Width, f.Height)
	}
	if f.Header != "" {
		lines = append(lines, f.Theme.Muted.Render("  "+f.Header))
		ruleW := 76
		if f.Width > 2 {
			ruleW = min(f.Width-2, 96)
		}
		lines = append(lines, f.Theme.Dim.Render("  "+strings.Repeat("─", max(1, ruleW))))
	}
	v := f.visible()
	spacer := f.Height == 0 || f.Height >= 8
	chrome := len(lines) + 1
	if spacer {
		chrome++
	}
	available := len(v)
	if f.Height > 0 {
		available = max(0, f.Height-chrome)
	}
	start := max(0, f.Cursor-available+1)
	if len(v) == 0 && available > 0 {
		lines = append(lines, f.Theme.Muted.Render("  "+report.TUINoMatches))
	}
	for i := start; i < len(v) && i < start+available; i++ {
		lines = append(lines, f.renderRow(v[i], i == f.Cursor))
	}
	if spacer {
		lines = append(lines, "")
	}
	if f.HideTabs {
		lines = append(lines, RenderHelpBar(f.Theme, f.Width, report.TUIKeyMove, report.TUIKeyOpen, report.TUIKeyFilter, report.TUIKeyBack))
	} else if f.EnableActions {
		lines = append(lines, RenderHelpBar(f.Theme, f.Width, "↑↓", "⏎ Why", "R Del", "U Upd", "Tab Src", "/ Find", "S Sort", "L Libs", "Esc"))
	} else {
		lines = append(lines, RenderHelpBar(f.Theme, f.Width, report.TUIKeyMove, report.TUIKeyOpen, report.TUIKeyFilter, report.TUIKeySourceTab, report.TUIKeyBack))
	}
	return fit(strings.Join(lines, "\n"), f.Width, f.Height)
}

func (f FilterList) renderRow(item FilterItem, selected bool) string {
	if item.ColTool == "" {
		text := report.SafeText(item.Title)
		if item.Subtitle != "" {
			text += " " + report.SafeText(item.Subtitle)
		}
		if selected {
			return f.Theme.Selected.Render(SymCursor + " " + text)
		}
		return "  " + text
	}
	tool := fmt.Sprintf("%-20s", truncateCol(report.SafeText(item.ColTool), 20))
	src := fmt.Sprintf("%-6s", truncateCol(report.SafeText(item.ColSrc), 6))
	ver := fmt.Sprintf("%-10s", truncateCol(report.SafeText(item.ColVer), 10))
	used := fmt.Sprintf("%9s", truncateCol(report.SafeText(item.ColUsed), 9))
	status := report.SafeText(item.ColStatus)
	if selected {
		return f.Theme.Selected.Render(fmt.Sprintf("%s %s %s %s | %s | %s", SymCursor, tool, src, ver, used, status))
	}
	sep := f.Theme.Dim.Render(" | ")
	usedStyled := f.Theme.Dim.Render(used)
	if strings.TrimSpace(item.ColUsed) != "Unknown" && strings.TrimSpace(item.ColUsed) != "—" && strings.TrimSpace(item.ColUsed) != "" {
		usedStyled = f.Theme.Muted.Render(used)
	}
	statusStyled := f.Theme.Muted.Render(status)
	switch item.StatusTone {
	case "safe":
		statusStyled = f.Theme.Safe.Render(status)
	case "warn":
		statusStyled = f.Theme.Warn.Render(status)
	}
	return "  " + tool + " " + f.Theme.Muted.Render(src) + " " + f.Theme.Muted.Render(ver) + sep + usedStyled + sep + statusStyled
}
