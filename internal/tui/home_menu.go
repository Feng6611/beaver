package tui

import (
	"github.com/Feng6611/beaver/internal/report"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"strings"
)

type MenuSelectMsg struct{ Index int }
type QuickFilterMsg struct{}
type StaticOverviewMsg struct{}
type HomeMenu struct {
	Theme                 Theme
	Width, Height, Cursor int
	Status                string
	Badges                [6]string
	FindingsPreview       []string
}

func (h *HomeMenu) SetSize(w, v int) { h.Width = w; h.Height = v }
func (h *HomeMenu) Update(msg tea.Msg) tea.Cmd {
	switch {
	case Match(msg, "up", "k"):
		h.Cursor = (h.Cursor + 5) % 6
	case Match(msg, "down", "j"):
		h.Cursor = (h.Cursor + 1) % 6
	case Match(msg, "enter"):
		i := h.Cursor
		return func() tea.Msg { return MenuSelectMsg{i} }
	case Match(msg, "/"):
		return func() tea.Msg { return QuickFilterMsg{} }
	case Match(msg, "d"):
		return func() tea.Msg { return StaticOverviewMsg{} }
	}
	return nil
}
func (h HomeMenu) View() string {
	titles := []string{report.TUIMenuFixTitle, report.TUIMenuWhyTitle, report.TUIMenuListTitle, report.TUIMenuRemoveTitle, report.TUIMenuUpgradeTitle, report.TUIMenuUndoTitle}
	desc := []string{report.TUIMenuFixDesc, report.TUIMenuWhyDesc, report.TUIMenuListDesc, report.TUIMenuRemoveDesc, report.TUIMenuUpgradeDesc, report.TUIMenuUndoDesc}
	header := h.Theme.Primary.Render(report.TUIAppName)
	status := h.Theme.Muted.Render(report.SafeText(h.Status))
	if h.Width > 0 {
		gap := max(2, h.Width-lipgloss.Width(header)-lipgloss.Width(status))
		header = header + strings.Repeat(" ", gap) + status
	} else if h.Status != "" {
		header = header + "  " + status
	}
	lines := []string{
		header,
		h.Theme.Muted.Render(report.TUITagline),
		h.Theme.Muted.Render(strings.Repeat("─", max(1, h.Width))),
	}
	for i, title := range titles {
		cursor := "  "
		if i == h.Cursor {
			cursor = SymCursor + " "
		}
		label := cursor + title
		if i == h.Cursor {
			label = h.Theme.Primary.Render(label)
		}
		badge := report.SafeText(h.Badges[i])
		styled := h.Theme.Safe.Render(badge)
		if strings.Contains(badge, "!") {
			styled = h.Theme.Warn.Render(badge)
		} else if strings.Contains(badge, report.TUIScanning) || badge == report.TUIBadgeCheckOnline {
			styled = h.Theme.Muted.Render(badge)
		}
		pad := max(1, h.Width-lipgloss.Width(label)-lipgloss.Width(styled))
		if h.Width <= 0 {
			pad = 2
		}
		lines = append(lines, label+strings.Repeat(" ", pad)+styled, h.Theme.Muted.Render("    "+desc[i]))
	}
	if len(h.FindingsPreview) > 0 {
		lines = append(lines, "", h.Theme.Primary.Render(SymSection+" "+report.TUIHomeAttentionTitle))
		for _, p := range h.FindingsPreview {
			styled := report.SafeText(p)
			if strings.HasPrefix(p, SymReview) {
				styled = h.Theme.Warn.Render(styled)
			} else if strings.HasPrefix(p, SymRemovable) {
				styled = h.Theme.Safe.Render(styled)
			} else {
				styled = h.Theme.Muted.Render(styled)
			}
			lines = append(lines, "  "+styled)
		}
	}
	help := RenderHelpBar(h.Theme, h.Width, report.TUIKeyMove, report.TUIKeyOpen, report.TUIKeyQuickWhy, report.TUIKeyOverviewDump, report.TUIKeyQuit)
	if h.Height > 0 {
		available := max(0, h.Height-1)
		if len(lines) > available {
			start := 0
			if h.Cursor*2+5 > available {
				start = min(len(lines)-available, h.Cursor*2+5-available)
			}
			lines = lines[start : start+available]
		}
	}
	return fit(strings.Join(append(lines, help), "\n"), h.Width, h.Height)
}
