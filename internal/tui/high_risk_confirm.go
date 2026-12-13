package tui

import (
	"github.com/Feng6611/beaver/internal/report"
	"github.com/Feng6611/beaver/internal/workflow"
	tea "github.com/charmbracelet/bubbletea"
	"strings"
)

type HighRiskConfirmedMsg struct {
	ID     workflow.ActionID
	UnitID string
}
type HighRiskCanceledMsg struct{}
type HighRiskConfirm struct {
	Theme         Theme
	Width, Height int
	Row           workflow.PlanRow
	Input         string
	Mismatch      bool
}

func (h *HighRiskConfirm) SetSize(w, v int) { h.Width = w; h.Height = v }
func (h *HighRiskConfirm) Update(msg tea.Msg) tea.Cmd {
	if Match(msg, "esc") {
		return func() tea.Msg { return HighRiskCanceledMsg{} }
	}
	if Match(msg, "enter") {
		if h.small() {
			return nil
		}
		if h.Input == h.Row.RequiresTypedID && h.Input != "" {
			id, unit := h.Row.ID, h.Input
			return func() tea.Msg { return HighRiskConfirmedMsg{id, unit} }
		}
		h.Mismatch = true
		return nil
	}
	if k, ok := msg.(tea.KeyMsg); ok {
		if k.Type == tea.KeyBackspace {
			h.Mismatch = false
			r := []rune(h.Input)
			if len(r) > 0 {
				h.Input = string(r[:len(r)-1])
			}
		} else if k.Type == tea.KeyRunes {
			h.Mismatch = false
			h.Input += string(k.Runes)
		}
	}
	return nil
}
func (h HighRiskConfirm) small() bool {
	return h.Height > 0 && h.Height < 6+len(wrapLines([]string{h.Row.RequiresTypedID}, h.Width)) || h.Width > 0 && h.Width < 44
}
func (h HighRiskConfirm) View() string {
	if h.small() {
		return "Resize to see the full installation ID · Esc Back"
	}
	var b strings.Builder
	b.WriteString(h.Theme.Danger.Render(report.TUIHighRiskTitle) + "\n")

	b.WriteString("Type full unit ID to review removal\n" + strings.Join(wrapLines([]string{h.Row.RequiresTypedID}, h.Width), "\n") + "\n> " + report.SafeText(h.Input))
	if h.Mismatch {
		b.WriteString("\n" + report.TUIHighRiskMismatch)
	}
	b.WriteString("\n" + RenderHelpBar(h.Theme, h.Width, report.TUIKeyConfirm, report.TUIKeyBack))
	return fit(b.String(), h.Width, h.Height)
}
