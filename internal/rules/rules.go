// Package rules classifies facts without filesystem or process access.
package rules

import (
	"github.com/Feng6611/muster/internal/model"
	messages "github.com/Feng6611/muster/internal/report"
	"strings"
)

func Classify(c model.Copy) (string, []string) {
	level, reason := "untouched", messages.ReasonNoOwner
	switch {
	case c.Channel == "system":
		level, reason = "protected", messages.ReasonSystem
	case c.Channel == "app-bundled":
		level, reason = "app-bundled", messages.ReasonBundle
	case c.Resolution == "active":
		level, reason = "active", messages.ReasonActive
	case c.Running:
		level, reason = "in-use", messages.ReasonRunning
	case len(c.References) > 0:
		level, reason = "in-use", messages.ReasonReference
	case len(c.TakesWithIt) > 0:
		level, reason = "review", messages.ReasonPackages
	case c.Channel == "pkg":
		level, reason = "review", messages.ReasonInstaller
	case strings.Contains(c.RealPath, "Python.framework/"):
		level, reason = "review", messages.ReasonFramework
	case c.Channel == "brew-formula" || c.Channel == "brew-cask" || c.Channel == "npm-global" || c.Channel == "nvm-node":
		level, reason = "removable", messages.ReasonRemovable
	}
	return level, []string{reason}
}

// HasIssues excludes protection and ordinary active/in-use facts.
func HasIssues(r model.Report) bool {
	if len(r.Findings) > 0 {
		return true
	}
	for _, t := range r.Tools {
		for _, c := range t.Copies {
			if c.Level == "review" || c.Level == "removable" {
				return true
			}
		}
	}
	return false
}
func Quote(s string) string { return "'" + strings.ReplaceAll(s, "'", "'\"'\"'") + "'" }
