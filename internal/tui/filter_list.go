package tui

import (
	"fmt"
	"github.com/Feng6611/beaver/internal/report"
	tea "github.com/charmbracelet/bubbletea"
	"strings"
)

type FilterItem struct {
	ID, Title, Subtitle, Source string
	Kind                        string // "", "tool", "path"
}
type ItemSelectMsg struct{ Item FilterItem }
type FilterList struct {
	Theme                      Theme
	Width, Height, Cursor, Tab int
	Query                      string
	Filtering                  bool
	Loading                    bool
	HideTabs                   bool
	Header                     string
	Items                      []FilterItem
}

var Sources = []string{report.TUISourceAll, "brew", "cask", "app", "npm", "nvm", "pip", "pkg", "mas", "manual"}

func (f *FilterList) SetSize(w, h int) { f.Width = w; f.Height = h }
func (f FilterList) visible() []FilterItem {
	out := []FilterItem{}
	for _, v := range f.Items {
		if f.Tab > 0 && !strings.EqualFold(v.Source, Sources[f.Tab]) {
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
	case Match(msg, "tab"):
		f.Tab = (f.Tab + 1) % len(Sources)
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
	}
	return nil
}
func (f FilterList) View() string {
	lines := []string{}
	if !f.HideTabs {
		counts := map[string]int{}
		for _, item := range f.Items {
			counts[strings.ToLower(item.Source)]++
		}
		tabs := make([]string, len(Sources))
		for i, source := range Sources {
			label := source
			if len(f.Items) > 0 {
				n := len(f.Items)
				if i > 0 {
					n = counts[strings.ToLower(source)]
				}
				label = fmt.Sprintf("%s(%d)", source, n)
			}
			if i == f.Tab {
				tabs[i] = f.Theme.Primary.Render("[" + label + "]")
			} else {
				tabs[i] = f.Theme.Muted.Render(label)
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
	}
	v := f.visible()
	chrome := len(lines) + 1
	available := len(v)
	if f.Height > 0 {
		available = max(0, f.Height-chrome)
	}
	start := max(0, f.Cursor-available+1)
	if len(v) == 0 && available > 0 {
		lines = append(lines, f.Theme.Muted.Render("  "+report.TUINoMatches))
	}
	for i := start; i < len(v) && i < start+available; i++ {
		text := report.SafeText(v[i].Title)
		if v[i].Subtitle != "" {
			text += " " + report.SafeText(v[i].Subtitle)
		}
		line := "  " + text
		if i == f.Cursor {
			line = f.Theme.Accent.Render(SymCursor + " " + text)
		}
		lines = append(lines, line)
	}
	if f.HideTabs {
		lines = append(lines, RenderHelpBar(f.Theme, f.Width, report.TUIKeyMove, report.TUIKeyOpen, report.TUIKeyFilter, report.TUIKeyBack))
	} else {
		lines = append(lines, RenderHelpBar(f.Theme, f.Width, report.TUIKeyMove, report.TUIKeyOpen, report.TUIKeyFilter, report.TUIKeySourceTab, report.TUIKeyBack))
	}
	return fit(strings.Join(lines, "\n"), f.Width, f.Height)
}
