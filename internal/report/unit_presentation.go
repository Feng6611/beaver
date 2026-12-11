package report

import (
	"fmt"
	"strings"

	"github.com/Feng6611/muster/internal/model"
)

// BrewDependency uses only receipt evidence and the local reverse graph.
func BrewDependency(r model.Report, u model.InstallUnit) bool {
	if u.Kind != "brew-formula" {
		return false
	}
	for _, t := range r.Tools {
		for _, c := range t.Copies {
			if c.UnitID != u.ID {
				continue
			}
			if c.ChannelEvidence == fmt.Sprintf(ReceiptEvidence, false) {
				return true
			}
			for _, ref := range c.References {
				if ref.Kind == "brew-dependent" {
					return true
				}
			}
		}
	}
	return false
}

func unitMembers(r model.Report, u model.InstallUnit) []model.Copy {
	var out []model.Copy
	for _, t := range r.Tools {
		for _, c := range t.Copies {
			if c.UnitID == u.ID || (u.Root != "" && (u.Kind == "nvm-node" || u.Kind == "brew-formula" || u.Kind == "brew-cask" || u.Kind == "python-framework") && strings.HasPrefix(c.RealPath, u.Root+"/")) {
				out = append(out, c)
			}
		}
	}
	return out
}
func keptUnit(r model.Report, u model.InstallUnit) bool {
	if u.Kind == "pip-script" || BrewDependency(r, u) {
		return true
	}
	for _, note := range u.Notes {
		if note == UnitProtected || note == UnitDependencyUnknown {
			return true
		}
	}
	for _, c := range unitMembers(r, u) {
		if c.Resolution == "active" || c.Level == "active" || c.Level == "protected" || c.Level == "app-bundled" || c.Running {
			return true
		}
	}
	return false
}
func keptReason(r model.Report, u model.InstallUnit) string {
	if BrewDependency(r, u) {
		return TODO_Dependency
	}
	if u.Kind == "pip-script" {
		return UnitPipScript
	}
	if len(u.Notes) > 0 {
		return u.Notes[0]
	}
	return UnitUsed
}
func (p *textRenderer) decisionReason(r model.Report, a model.Action) string {
	impacts := append([]string{}, a.TakesWithIt...)
	for _, u := range r.Units {
		if u.ID == a.UnitID {
			for _, c := range unitMembers(r, u) {
				for _, ref := range c.References {
					if ref.Kind != "brew-dependent" {
						return ReasonReferenced + " " + p.home(ref.Location)
					}
				}
				impacts = append(impacts, c.TakesWithIt...)
			}
		}
	}
	seen := map[string]bool{}
	unique := []string{}
	for _, s := range impacts {
		if !seen[s] {
			seen[s] = true
			unique = append(unique, s)
		}
	}
	if len(unique) > 0 {
		return ReasonTakesWithIt + ": " + limited(unique)
	}
	// Safety reasons are ordered for rules, but the text should explain the
	// actionable review boundary rather than duplicate-inventory bookkeeping.
	for _, key := range []string{UnitInstallerReview, UnitSolePathProvider, UnitUsed} {
		for _, reason := range a.Reasons {
			if reason == key {
				return reason
			}
		}
	}
	if len(a.Reasons) > 0 {
		return a.Reasons[0]
	}
	return ReasonNoOwner
}
