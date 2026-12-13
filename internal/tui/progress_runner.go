package tui

import (
	"fmt"
	"github.com/Feng6611/beaver/internal/report"
	"github.com/Feng6611/beaver/internal/workflow"
	tea "github.com/charmbracelet/bubbletea"
	"strings"
)

type ProgressRunner struct {
	Theme            Theme
	Width, Height    int
	Rows             []workflow.PlanRow
	Phases           map[workflow.ActionID]workflow.StepPhase
	InterruptPending bool
	Interrupting     bool
	Finished         bool
	Outcome          workflow.Outcome
}

func (p *ProgressRunner) SetSize(w, h int) { p.Width = w; p.Height = h }
func (p *ProgressRunner) Update(msg tea.Msg) tea.Cmd {
	if r, ok := msg.(workflow.ActionResult); ok {
		if p.Phases == nil {
			p.Phases = map[workflow.ActionID]workflow.StepPhase{}
		}
		p.Phases[r.ID] = r.Phase
	}
	return nil
}
func (p ProgressRunner) View() string {
	labels := map[workflow.StepPhase]string{workflow.Unverified: "unverified", workflow.Pending: report.TUIStatePending, workflow.Revalidating: report.TUIStateRevalidating, workflow.Running: report.TUIStateRunning, workflow.Done: report.TUIStateDone, workflow.Skipped: report.TUIStateSkipped, workflow.Changed: report.TUIStateChanged, workflow.Failed: report.TUIStateFailed, workflow.RolledBack: report.TUIStateRolledBack, workflow.RollbackFailed: report.TUIStateRollbackFailed, workflow.JournalUncertain: report.TUIStateJournalUncertain}
	var b strings.Builder
	b.WriteString(report.TUITitleExecuting + "\n")
	for _, r := range p.Rows {
		state := labels[p.Phases[r.ID]]
		if state == "" {
			state = report.TUIStatePending
		}
		switch p.Phases[r.ID] {
		case workflow.Done:
			state = p.Theme.Safe.Render(state)
		case workflow.Failed, workflow.RollbackFailed:
			state = p.Theme.Danger.Render(state)
		case workflow.RolledBack, workflow.Changed, workflow.JournalUncertain:
			state = p.Theme.Warn.Render(state)
		case workflow.Pending, workflow.Skipped, "":
			state = p.Theme.Muted.Render(state)
		}
		b.WriteString(report.SafeText(r.Title) + " · " + state + "\n")
	}
	if p.InterruptPending || p.Interrupting {
		b.WriteString(report.TUIStoppingAfterStep + "\n")
	}
	if p.Finished {
		b.WriteString(fmt.Sprintf(report.TUISummaryCounts, p.Outcome.Done, p.Outcome.Failed, p.Outcome.Skipped, p.Outcome.RolledBack))
		if p.Outcome.UndoID != "" {
			id := p.Outcome.UndoID
			if len(id) > 8 {
				id = id[:8]
			}
			b.WriteString("\n" + fmt.Sprintf(report.TUIUndoCommandHint, report.SafeText(id)))
			b.WriteString("\n" + RenderHelpBar(p.Theme, p.Width, report.TUIKeyUndoThis, report.TUIKeyBack, report.TUIKeyQuit))
		} else {
			b.WriteString("\n" + RenderHelpBar(p.Theme, p.Width, report.TUIKeyBack, report.TUIKeyQuit))
		}
	}
	return fit(b.String(), p.Width, p.Height)
}
