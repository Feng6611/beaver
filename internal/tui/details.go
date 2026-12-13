package tui

import (
	"fmt"
	"github.com/Feng6611/beaver/internal/report"
	"github.com/Feng6611/beaver/internal/workflow"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"strings"
)

func wrapLines(lines []string, width int) []string {
	var out []string
	for _, line := range lines {
		line = report.SafeText(line)
		if width > 0 {
			line = ansi.Hardwrap(line, width, true)
		}
		out = append(out, strings.Split(line, "\n")...)
	}
	return out
}

func (a *App) whyKey(msg tea.Msg) tea.Cmd {
	if len(a.whyReport.Tools) == 0 {
		return nil
	}
	copies := a.whyReport.Tools[0].Copies
	if len(copies) == 0 {
		return nil
	}
	c := copies[a.whyCursor]
	switch {
	case Match(msg, "up", "k"):
		a.whyCursor = max(0, a.whyCursor-1)
		a.whyScroll = a.selectedOffset()
	case Match(msg, "down", "j"):
		a.whyCursor = min(len(copies)-1, a.whyCursor+1)
		a.whyScroll = a.selectedOffset()
	case Match(msg, "pgdown", "right", " "):
		a.whyScroll = min(max(0, len(a.whyLines())-max(1, a.height-3)), a.whyScroll+max(1, a.height-4))
	case Match(msg, "pgup", "b"):
		a.whyScroll = max(0, a.whyScroll-max(1, a.height-4))
	case Match(msg, "r", "R") || Match(msg, "enter") && a.pendingAction == "remove":
		if c.UnitID != "" {
			a.Options.Remove.Unit = c.UnitID
			return a.push(RouteRemove)
		}
	case Match(msg, "u", "U") || Match(msg, "enter") && a.pendingAction == "update":
		if c.UnitID != "" {
			a.Options.Upgrade = workflow.UpgradeOptions{Live: true, Unit: c.UnitID}
			return a.push(RouteUpgrade)
		}
	case Match(msg, "f"):
		a.Options.Fix.Target = a.Options.Why.Name
		return a.push(RouteFix)
	}
	return nil
}

func (a *App) whyLines() []string {
	r := a.whyReport
	if len(r.Tools) == 0 {
		return []string{"No executable found in this scan."}
	}
	t := r.Tools[0]
	if len(t.Copies) == 0 {
		return []string{"No visible PATH match. Press A for all discovered copies."}
	}
	c := t.Copies[a.whyCursor]
	lines := []string{}
	if r.ScanStatus == "partial" {
		lines = append(lines, "Partial scan · "+strings.Join(r.SkippedSources, ", "))
	}
	for i, v := range t.Copies {
		mark := "  "
		if i == a.whyCursor {
			mark = SymCursor + " "
		}
		ver := "—"
		if v.Version != nil {
			ver = *v.Version
		}
		lines = append(lines, fmt.Sprintf("%s%s %s · %s · %s", mark, sourceTab(v.Channel), ver, pathState(v, t), v.Path))
	}
	lines = append(lines, "", "Installation · "+c.UnitID)
	if c.Level == "protected" || c.Level == "app-bundled" {
		lines = append(lines, "Protected · inspect only")
	}
	if c.RealPath != "" && c.RealPath != c.Path {
		lines = append(lines, "Resolves to "+c.RealPath)
	}
	if c.OnPath {
		lines = append(lines, fmt.Sprintf("PATH #%d · %s", c.PathIndex+1, c.PathSource))
	}
	if c.ChannelEvidence != "" {
		lines = append(lines, c.ChannelEvidence)
	}
	if c.Running {
		lines = append(lines, fmt.Sprintf("Running · PID %v", c.RunningPIDs))
	} else {
		lines = append(lines, "No matching process detected")
	}
	if len(c.References) == 0 {
		lines = append(lines, "No references found in checked locations")
	}
	for _, ref := range c.References {
		lines = append(lines, ref.Kind+" · "+ref.Location)
	}
	for _, v := range c.TakesWithIt {
		lines = append(lines, fmt.Sprintf(report.TUITakesWithIt, v))
	}
	u := a.snapshot.Usage[t.Name]
	usage := "Unknown · no matching history found"
	if u.Count > 0 {
		usage = fmt.Sprintf("%d entries in %s", u.Count, strings.Join(u.Sources, ", "))
		if !u.LastUsed.IsZero() {
			usage += " · last dated " + u.LastUsed.Local().Format("2006-01-02 15:04")
		} else {
			usage += " · no dates"
		}
	}
	lines = append(lines, "", "Used · "+usage, "Command name across installations · last 2 MiB per shell history.", "Entries may include failed commands and omit scripts, IDEs and aliases.")
	for _, src := range u.Sources {
		if n, ok := u.EntriesAfter[src]; ok {
			lines = append(lines, fmt.Sprintf("%s · %d recorded entries after last match", src, n))
		}
	}
	lines = append(lines, a.signals[c.UnitID].Details()...)
	lines = append(lines, t.Notes...)
	if len(r.ReferencesNotChecked) > 0 {
		lines = append(lines, "Unchecked · "+strings.Join(r.ReferencesNotChecked, ", "))
	}
	return wrapLines(lines, a.width)
}
func (a *App) selectedOffset() int {
	for i, line := range a.whyLines() {
		if strings.HasPrefix(line, SymCursor) {
			return max(0, i-max(0, (a.height-3)/3))
		}
	}
	return 0
}
func (a *App) whyView() string {
	lines := a.whyLines()
	title := fmt.Sprintf(report.TUITitleWhy, report.SafeText(a.Options.Why.Name))
	if len(a.whyReport.Tools) > 0 {
		t := a.whyReport.Tools[0]
		scope := "inventory"
		if a.Options.Why.All {
			scope = "incl. bundles"
		}
		title += fmt.Sprintf(" · %d installs (%s) · %d paths shown", t.UnitCount, scope, len(t.Copies))
	}
	if a.pendingAction != "" {
		title = "Enter to " + a.pendingAction + " · " + title
	}
	n := max(1, a.height-3)
	if a.height == 0 {
		n = len(lines)
	}
	start := min(a.whyScroll, max(0, len(lines)-n))
	end := min(start+n, len(lines))
	hint := fmt.Sprintf("%d–%d/%d · Space/B scroll · ↑↓ path · A All · T Trace · R Remove · U Update · Esc", start+1, end, len(lines))
	note := "First = first PATH match. Shell aliases and functions may override it."

	return fit(a.Theme.Primary.Render(title)+"\n"+strings.Join(lines[start:end], "\n")+"\n"+note+"\n"+hint, a.width, a.height)
}
