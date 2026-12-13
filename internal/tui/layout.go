package tui

import (
	"github.com/charmbracelet/x/ansi"
	"strings"
)

// fit bounds each rendered line without splitting terminal escape sequences.
func fit(s string, width, height int) string {
	lines := strings.Split(s, "\n")
	if height > 0 && len(lines) > height {
		lines = lines[:height]
	}
	if width > 0 {
		for i := range lines {
			lines[i] = ansi.Truncate(lines[i], width, "")
		}
	}
	return strings.Join(lines, "\n")
}
