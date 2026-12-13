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
type HistoryMsg struct{}

type HomeMenu struct {
	Theme                 Theme
	Width, Height, Cursor int
	Status                string
	Badges                [4]string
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
		h.Cursor = (h.Cursor + 3) % 4
	case Match(msg, "down", "j"):
		h.Cursor = (h.Cursor + 1) % 4
	case Match(msg, "enter"):
		i := h.Cursor
		return func() tea.Msg { return MenuSelectMsg{i} }
	case Match(msg, "1", "2", "3", "4"):
		k := msg.(tea.KeyMsg).String()
		idx := int(k[0] - '1')
		h.Cursor = idx
		return func() tea.Msg { return MenuSelectMsg{idx} }
	case Match(msg, "h", "H"):
		return func() tea.Msg { return HistoryMsg{} }
	case Match(msg, "r", "R", "d", "D"):
		return func() tea.Msg { return StaticOverviewMsg{} }
	case Match(msg, "/"):
		return func() tea.Msg { return QuickFilterMsg{} }
	}
	return nil
}

func (h HomeMenu) View() string {
	// Order: 1. Installed -> 2. Update -> 3. Duplicates -> 4. PATH
	titles := []string{
		report.TUIMenuInstalledTitle,
		report.TUIMenuUpdateTitle,
		report.TUIMenuDuplicatesTitle,
		report.TUIMenuPathTitle,
	}
	desc := []string{
		report.TUIMenuInstalledDesc,
		report.TUIMenuUpdateDesc,
		report.TUIMenuDuplicatesDesc,
		report.TUIMenuPathDesc,
	}

	var lines []string
	if (h.Width == 0 || h.Width >= 72) && (h.Height == 0 || h.Height >= 15) {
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
		left := fmt.Sprintf("%s%d. %-11s", prefix, i+1, title)
		row := left + "  " + desc[i]
		if h.Width > 0 && h.Width < 66 {
			row = left
		}

		badge := report.SafeText(h.Badges[i])
		suffix := ""
		if badge != "" && !strings.Contains(badge, report.TUIScanning) {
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

	// Mole-style pipe-separated footer
	lines = append(lines, "", RenderHelpBar(
		h.Theme, h.Width,
		"↑↓", "Enter", report.TUIKeyHistory, report.TUIKeyReport, "Q Quit",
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
