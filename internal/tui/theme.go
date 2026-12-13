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

type Theme struct {
	Primary  lipgloss.Style // Mole-style violet/purple for headings & active tabs
	Warn     lipgloss.Style // Warm amber for review / major / medium risk
	Accent   lipgloss.Style // Bold primary text for active labels
	Safe     lipgloss.Style // Crisp emerald green for safe / removable / done
	Danger   lipgloss.Style // Clear red for high-risk / errors
	Muted    lipgloss.Style // Slate gray for secondary metadata & help
	Dim      lipgloss.Style // Subtle light gray for pipe dividers & Unknown
	Selected lipgloss.Style // Airy sky-blue text highlight (Mole style, no heavy box)
	NoColor  bool
}

func NewTheme(r *lipgloss.Renderer, noColor bool) Theme {
	if r == nil {
		r = lipgloss.DefaultRenderer()
	}
	fg := func(l, d string) lipgloss.Style {
		s := r.NewStyle()
		if !noColor {
			s = s.Foreground(lipgloss.AdaptiveColor{Light: l, Dark: d})
		}
		return s
	}
	primary := fg("#0066CC", "#58A6FF")
	accent := fg("#0F172A", "#F1F5F9")
	selected := fg("#0284C7", "#38BDF8")
	if !noColor {
		primary = primary.Bold(true)
		accent = accent.Bold(true)
		selected = selected.Bold(true)
	}
	return Theme{
		Primary:  primary,
		Warn:     fg("#D97706", "#FBBF24"),
		Accent:   accent,
		Safe:     fg("#16A34A", "#4ADE80"),
		Danger:   fg("#DC2626", "#F87171"),
		Muted:    fg("#6B7280", "#9CA3AF"),
		Dim:      fg("#D1D5DB", "#374151"),
		Selected: selected,
		NoColor:  noColor,
	}
}
