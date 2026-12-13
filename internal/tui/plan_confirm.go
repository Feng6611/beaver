package tui

import (
	"fmt"
	"github.com/Feng6611/beaver/internal/report"
	"github.com/Feng6611/beaver/internal/workflow"
	tea "github.com/charmbracelet/bubbletea"
	"strings"
)

type PlanApprovedMsg struct{ Approval workflow.Approval }
type PlanCanceledMsg struct{}
type PlanConfirm struct {
	Theme         Theme
	Width, Height int
	Rows          []workflow.PlanRow
	Approval      workflow.Approval
	mediumStep    bool
}

func (p *PlanConfirm) SetSize(w, h int) { p.Width = w; p.Height = h }
func (p *PlanConfirm) Update(msg tea.Msg) tea.Cmd {
	if Match(msg, "esc", "left") {
		return func() tea.Msg { return PlanCanceledMsg{} }
	}
	if Match(msg, "enter") {
		medium := false
		for _, r := range p.Rows {
			if r.Risk == "medium" {
				medium = true
			}
		}
		if medium && !p.mediumStep {
			p.mediumStep = true
			return nil
		}
		p.Approval.MediumConfirmed = medium
		a := p.Approval
		return func() tea.Msg { return PlanApprovedMsg{a} }
	}
	return nil
}
func (p PlanConfirm) View() string {
	var b strings.Builder
	b.WriteString(report.TUITitlePlanReview + "\n")
	for _, r := range p.Rows {
		badge := report.TUIBadgeIrreversible
		if r.Reversible {
			badge = report.TUIBadgeReversible
		}
		b.WriteString(report.SafeText(r.Title) + " " + report.SafeText(r.Risk) + " " + badge + "\n")
		for _, d := range r.Details {
			b.WriteString(SymDetail + " " + report.SafeText(d) + "\n")
		}
		if r.Risk == "medium" {
			b.WriteString(p.Theme.Warn.Render(report.TUIMediumWarning) + "\n")
		}
	}
	if p.mediumStep {
		b.WriteString(report.TUIMediumConfirmPrompt)
	} else {
		b.WriteString(fmt.Sprintf(report.TUIPlanConfirmPrompt, len(p.Rows)))
	}
	b.WriteString("\n" + RenderHelpBar(p.Theme, p.Width, report.TUIKeyConfirm, report.TUIKeyBack))
	return fit(b.String(), p.Width, p.Height)
}
