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
func Plan(r model.Report) []model.Action {
	out := []model.Action{}
	for _, t := range r.Tools {
		for _, c := range t.Copies {
			if c.Level != "removable" && c.Level != "review" {
				continue
			}
			a := model.Action{CopyID: c.ID, Path: c.Path, Action: "review", Risk: "medium", RequiresTTY: true, TakesWithIt: c.TakesWithIt}
			if c.Level == "removable" {
				a.Action = "uninstall"
				a.Reversible = true
			}
			switch c.Channel {
			case "brew-formula":
				a.Command = messages.PlanBrewFormula + Quote(c.OwnerDetail)
			case "brew-cask":
				a.Command = messages.PlanBrewCask + Quote(c.OwnerDetail)
			case "npm-global":
				prefix := strings.Split(c.RealPath, "/lib/node_modules/")[0]
				a.Command = messages.PlanNpmPrefix + Quote(prefix) + messages.PlanNpmUninstall + Quote(c.OwnerDetail)
			case "nvm-node":
				a.Command = messages.PlanNvmUninstall + Quote(c.OwnerDetail)
			default:
				a.Action = "review-installer"
				a.Reversible = false
			}
			if c.Level == "review" {
				a.Action = "review"
				a.Command = ""
				a.Reversible = false
			}
			out = append(out, a)
		}
	}
	for _, f := range r.Findings {
		if f.Kind == "path-inherited" {
			continue
		}
		out = append(out, model.Action{Path: f.Path, Action: "review-shell-config", Risk: "medium", RequiresTTY: true, TakesWithIt: []string{f.Kind + ": " + f.Path + messages.LocationConnector + f.Source}})
	}
	return out
}
