// Package tui contains pure presentation components for the interactive client.
package tui

import "github.com/charmbracelet/lipgloss"

const (
	SymActive    = "●"
	SymShadowed  = "○"
	SymOffPath   = "·"
	SymProtected = "◆"
	SymReview    = "!"
	SymRemovable = "✓"
	SymDetail    = "↳"
	SymCursor    = "▸"
	SymSection   = "➤"
	SymChecked   = "[×]"
	SymUnchecked = "[ ]"
)

type Theme struct{ Primary, Warn, Accent, Safe, Danger, Muted lipgloss.Style }

func NewTheme(r *lipgloss.Renderer, noColor bool) Theme {
	if r == nil {
		r = lipgloss.DefaultRenderer()
	}
	style := func(l, d string) lipgloss.Style {
		s := r.NewStyle()
		if !noColor {
			s = s.Foreground(lipgloss.AdaptiveColor{Light: l, Dark: d})
		}
		return s
	}
	return Theme{style("#1F4E5A", "#4FB3BF"), style("#9A6318", "#C8893E"), style("#1A1A1A", "#E8D9B5"), style("#2E7D32", "#6BBF7B"), style("#B3261E", "#E06C75"), style("#6B7280", "#8B949E")}
}
