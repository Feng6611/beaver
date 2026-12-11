package report

import (
	"fmt"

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

func primaryLabel(r model.Report, u model.InstallUnit, fallback string) string {
	for _, t := range sortedTools(r) {
		for _, c := range t.Copies {
			if c.UnitID == u.ID && u.IsPrimaryCommand(t.Name, c.RuntimeComponent) {
				return clean(t.Name) + " " + version(c) + " (" + channel(c.Channel) + ")"
			}
		}
	}
	return fallback
}

const TODO_SolePathProvider = "SolePathProvider"

func (p *textRenderer) decisionReason(r model.Report, a model.Action) string {
	assessment := r.UnitAssessments[a.UnitID]
	if assessment.ReferenceLocation != "" {
		return ReasonReferenced + " " + p.home(assessment.ReferenceLocation)
	}
	if len(assessment.SoleComponents) > 0 {
		return TODO_SolePathProvider + " " + limited(assessment.SoleComponents)
	}
	if len(a.TakesWithIt) > 0 {
		return ReasonTakesWithIt + ": " + limited(a.TakesWithIt)
	}
	// Prefer the safety reason to duplicate-inventory bookkeeping.
	for _, key := range []string{UnitSolePathProvider, UnitUsed, UnitInstallerReview} {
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
