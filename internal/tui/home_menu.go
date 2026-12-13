package tui

import (
	"fmt"
	"strings"

	"github.com/Feng6611/beaver/internal/report"
	tea "github.com/charmbracelet/bubbletea"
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

var beaverBanner = [5]string{
	` ____                             `,
	`| __ )  ___  __ ___   _____ _ __  `,
	`|  _ \ / _ \/ _` + "`" + ` \ \ / / _ \ '__| `,
	`| |_) |  __/ (_| |\ V /  __/ |    `,
	`|____/ \___|\__,_| \_/ \___|_|    `,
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
	case Match(msg, "1", "2", "3", "4", "5", "6"):
		k := msg.(tea.KeyMsg).String()
		idx := int(k[0] - '1')
		h.Cursor = idx
		return func() tea.Msg { return MenuSelectMsg{idx} }
	case Match(msg, "/"):
		return func() tea.Msg { return QuickFilterMsg{} }
	case Match(msg, "d", "D"):
		return func() tea.Msg { return StaticOverviewMsg{} }
	}
	return nil
}

func (h HomeMenu) View() string {
	// Order matches natural triage flow: Issues -> Browse -> Fix -> Remove -> Upgrade -> Undo
	titles := []string{
		report.TUIMenuWhyTitle,
		report.TUIMenuListTitle,
		report.TUIMenuFixTitle,
		report.TUIMenuRemoveTitle,
		report.TUIMenuUpgradeTitle,
		report.TUIMenuUndoTitle,
	}
	desc := []string{
		report.TUIMenuWhyDesc,
		report.TUIMenuListDesc,
		report.TUIMenuFixDesc,
		report.TUIMenuRemoveDesc,
		report.TUIMenuUpgradeDesc,
		report.TUIMenuUndoDesc,
	}

	var lines []string
	if h.Width == 0 || h.Width >= 72 {
		lines = append(lines,
			h.Theme.Safe.Render(beaverBanner[0]),
			h.Theme.Safe.Render(beaverBanner[1]),
			h.Theme.Safe.Render(beaverBanner[2]),
			h.Theme.Safe.Render(beaverBanner[3])+"  "+h.Theme.Primary.Render(report.TUIRepoURL),
			h.Theme.Safe.Render(beaverBanner[4])+"  "+h.Theme.Safe.Render(report.TUITagline),
		)
	} else {
		lines = append(lines,
			h.Theme.Primary.Render(report.TUIAppName),
			h.Theme.Safe.Render(report.TUITagline),
		)
	}

	// Single-line status strip (Mole style)
	lines = append(lines, "")
	statusLine := report.SafeText(h.Status)
	if strings.Contains(statusLine, report.TUIScanning) {
		lines = append(lines, h.Theme.Muted.Render(statusLine))
	} else if statusLine != "" {
		lines = append(lines, statusLine)
	}
	lines = append(lines, "")

	// Compact numbered single-line menu (exact Mole rhythm)
	for i, title := range titles {
		prefix := "  "
		if i == h.Cursor {
			prefix = SymCursor + " "
		}
		left := fmt.Sprintf("%s%d. %-10s", prefix, i+1, title)
		row := left + "  " + desc[i]

		badge := report.SafeText(h.Badges[i])
		suffix := ""
		if badge != "" && !strings.Contains(badge, report.TUIScanning) && badge != report.TUIBadgeCheckOnline {
			suffix = "  (" + badge + ")"
		}
		if i == h.Cursor {
			lines = append(lines, h.Theme.Primary.Render(row+suffix))
		} else {
			if suffix != "" {
				styledSuffix := h.Theme.Muted.Render(suffix)
				if strings.Contains(badge, "!") {
					styledSuffix = h.Theme.Warn.Render(suffix)
				}
				lines = append(lines, row+styledSuffix)
			} else {
				lines = append(lines, row)
			}
		}
	}

	// Mole-style pipe-separated footer right beneath the menu
	lines = append(lines, "", RenderHelpBar(
		h.Theme, h.Width,
		"↑↓", "Enter", report.TUIKeyQuickWhy, report.TUIKeyOverviewDump, report.TUIKeyJump, "Q Quit",
	))

	// Compact live findings preview below the menu once scan completes
	if len(h.FindingsPreview) > 0 {
		lines = append(lines, "", h.Theme.Muted.Render(SymSection+" "+report.TUIHomeAttentionTitle))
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

	return fit(strings.Join(lines, "\n"), h.Width, h.Height)
}
