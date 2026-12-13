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
	offset        int
}

func (p *PlanConfirm) SetSize(w, h int) {
	if w != p.Width || h != p.Height {
		p.offset = 0
		p.mediumStep = false
	}
	p.Width = w
	p.Height = h
}
func (p *PlanConfirm) Update(msg tea.Msg) tea.Cmd {
	if Match(msg, "esc", "left") {
		return func() tea.Msg { return PlanCanceledMsg{} }
	}
	if p.small() {
		return nil
	}
	lines, n := p.body()
	last := max(0, len(lines)-n)
	switch {
	case Match(msg, "up", "k"):
		p.offset = max(0, p.offset-1)
	case Match(msg, "down", "j"):
		p.offset = min(last, p.offset+1)
	case Match(msg, "pgdown", " "):
		p.offset = min(last, p.offset+n)
	case Match(msg, "pgup", "b"):
		p.offset = max(0, p.offset-n)
	}
	if Match(msg, "enter") && p.offset == last {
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
func (p PlanConfirm) small() bool { return p.Width > 0 && p.Width < 44 || p.Height > 0 && p.Height < 7 }
func (p PlanConfirm) body() ([]string, int) {
	var lines []string
	for _, r := range p.Rows {
		badge := report.TUIBadgeIrreversible
		if r.Reversible {
			badge = report.TUIBadgeReversible
		}
		if r.Recovery != "" {
			badge = r.Recovery
		}
		lines = append(lines, r.Title+" · "+r.Risk+" · "+badge)
		if r.Source != "" {
			lines = append(lines, r.Source+" · "+r.CurrentVersion+" → "+r.LatestVersion+" · "+r.Change)
			if r.ObservedVersionNote != "" {
				lines = append(lines, r.ObservedVersionNote)
			}
		}
		if r.Subtitle != "" {
			lines = append(lines, r.Subtitle)
		}
		for _, d := range r.Details {
			if d != "" {
				lines = append(lines, SymDetail+" "+d)
			}
		}
		if r.ShellEdit {
			lines = append(lines, report.TUIMediumWarning)
		}
	}
	lines = wrapLines(lines, p.Width)
	n := max(1, p.Height-3)
	if p.Height == 0 {
		n = max(1, len(lines))
	}
	return lines, n
}
func (p PlanConfirm) View() string {
	if p.small() {
		return fit("Resize to 44×7 to confirm · Esc Back", p.Width, p.Height)
	}
	lines, n := p.body()
	end := min(p.offset+n, len(lines))
	prompt := fmt.Sprintf(report.TUIPlanConfirmPrompt, len(p.Rows))
	if p.mediumStep {
		prompt = report.TUIMediumConfirmPrompt
	}
	help := "↑↓ Scroll · Enter Confirm · Esc Back"
	if end < len(lines) {
		prompt = "Scroll to the end to confirm"
		help = "↑↓ Scroll · Space Next · Esc Back"
	}
	title := fmt.Sprintf("%s · %d actions · %d/%d", report.TUITitlePlanReview, len(p.Rows), end, len(lines))
	return fit(title+"\n"+strings.Join(lines[p.offset:end], "\n")+"\n"+prompt+"\n"+help, p.Width, p.Height)
}
