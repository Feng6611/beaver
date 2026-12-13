package tui

import (
	"github.com/Feng6611/beaver/internal/report"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"strings"
)

func Match(msg tea.Msg, keys ...string) bool {
	k, ok := msg.(tea.KeyMsg)
	if !ok {
		return false
	}
	for _, s := range keys {
		if k.String() == s {
			return true
		}
	}
	return false
}
func RenderHelpBar(t Theme, width int, items ...string) string {
	safe := make([]string, len(items))
	for i, v := range items {
		safe[i] = report.SafeText(v)
	}
	s := strings.Join(safe, "  |  ")
	if width > 0 {
		s = lipgloss.NewStyle().MaxWidth(width).Render(s)
	}
	return t.Muted.Render(s)
}
