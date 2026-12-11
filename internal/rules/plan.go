package rules

import (
	"sort"
	"strings"

	"github.com/Feng6611/muster/internal/model"
	messages "github.com/Feng6611/muster/internal/report"
)

func assessUnit(r model.Report, u model.InstallUnit) model.UnitAssessment {
	a := model.UnitAssessment{Notes: []string{}}
	removed := map[string]bool{u.ID: true}
	// Removing a runtime/formula also removes physically nested package units.
	switch u.Kind {
	case "nvm-node", "brew-formula", "brew-cask", "python-framework":
		for _, child := range r.Units {
			if child.Kind != "pkg" && u.Root != "" && strings.HasPrefix(child.Root, u.Root+"/") {
				removed[child.ID] = true
			}
		}
	}
	members := []model.UnitCopy{}
	impacts := []string{}
	seenImpacts := map[string]bool{}
	hasPrimary, duplicate, referenced := false, false, false
	primaryUsed, otherUsed, unique, review := false, false, false, false
	for _, t := range r.Tools {
		onPath, survives, component := false, false, false
		for _, c := range t.Copies {
			if !removed[c.UnitID] {
				survives = survives || c.OnPath
				continue
			}
			members = append(members, model.UnitCopy{ID: c.ID, Name: t.Name, Path: c.Path, RealPath: c.RealPath, RuntimeComponent: c.RuntimeComponent})
			primary := c.UnitID == u.ID && u.IsPrimaryCommand(t.Name, c.RuntimeComponent)
			hasPrimary = hasPrimary || primary
			duplicate = duplicate || primary && model.ProviderCount(t) >= 2
			a.Protected = a.Protected || c.Level == "protected" || c.Level == "app-bundled" || c.Channel == "system" || c.Channel == "app-bundled"
			// in-use can describe a reference or an alias of an active copy.
			// Actual resolution and running facts determine the primary block.
			used := c.Resolution == "active" || c.Level == "active" || c.Running
			primaryUsed = primaryUsed || primary && used
			a.Running = a.Running || c.Running
			a.Active = a.Active || used && !c.Running
			otherUsed = otherUsed || !primary && used
			// A legacy in-use copy without supporting facts still blocks removal.
			if c.Level == "in-use" && !c.Running && len(c.References) == 0 && len(c.LevelReasons) == 0 {
				primaryUsed = true
				a.Running = true
			}
			for _, ref := range c.References {
				if ref.Kind != "brew-dependent" {
					referenced = true
					if a.ReferenceLocation == "" {
						a.ReferenceLocation = ref.Location
					}
				}
			}
			review = review || c.Level == "review"
			for _, impact := range c.TakesWithIt {
				if !seenImpacts[impact] {
					seenImpacts[impact] = true
					impacts = append(impacts, impact)
				}
			}
			onPath = onPath || c.OnPath
			component = component || c.UnitID == u.ID && c.RuntimeComponent && (c.OnPath || c.Resolution == "active")
		}
		if onPath && !survives {
			unique = true
			a.WouldLose = append(a.WouldLose, t.Name)
			if component {
				a.SoleComponents = append(a.SoleComponents, t.Name)
			}
		}
	}

	if !hasPrimary {
		a.Notes = append(a.Notes, messages.UnitRuntimeOnly)
	}
	if !duplicate {
		a.Notes = append(a.Notes, messages.UnitNotDuplicate)
	}
	dependency := messages.BrewDependency(r, u)
	a.Protected = a.Protected || dependency
	switch {
	case dependency:
		a.KeptReason = messages.Dependency
	case a.Protected:
		a.KeptReason = messages.UnitProtected
	case u.Kind == "pip-script":
		a.KeptReason = messages.UnitPipScript
	case primaryUsed:
		a.KeptReason = messages.UnitUsed
	}
	if u.Kind == "brew-formula" {
		for _, gap := range r.ReferencesNotChecked {
			if strings.HasPrefix(gap, messages.BrewGraphIncomplete) {
				a.KeptReason = messages.UnitDependencyUnknown
				break
			}
		}
	}
	if a.KeptReason != "" {
		a.Notes = append(a.Notes, a.KeptReason)
	}
	if otherUsed || referenced {
		review = true
		if a.KeptReason != messages.UnitUsed {
			a.Notes = append(a.Notes, messages.UnitUsed)
		}
	}
	if unique {
		review = review || len(a.SoleComponents) > 0
		a.Notes = append(a.Notes, messages.UnitSolePathProvider)
	}
	if len(impacts) > 0 {
		review = true
		a.Notes = append(a.Notes, messages.UnitImpacts)
	}
	if u.Kind == "pkg" || u.Kind == "python-framework" {
		review = true
		a.Notes = append(a.Notes, messages.UnitInstallerReview)
	}
	a.HasPrimary = hasPrimary
	a.Impacts = impacts
	a.NeedsDecision = review
	a.InPlan = duplicate || referenced || hasPrimary && (otherUsed || len(a.SoleComponents) > 0)
	if !a.InPlan || a.KeptReason != "" {
		return a
	}
	action := model.Action{UnitID: u.ID, Path: u.Root, Action: "review", Risk: "medium", RequiresTTY: true, TakesWithIt: impacts, Reasons: a.Notes, Copies: members}
	sort.Slice(action.Copies, func(i, j int) bool { return action.Copies[i].ID < action.Copies[j].ID })
	if !review && !unique {
		switch u.Kind {
		case "brew-formula":
			action.Command = messages.PlanBrewFormula + Quote(u.OwnerDetail)
		case "brew-cask":
			action.Command = messages.PlanBrewCask + Quote(u.OwnerDetail)
		case "npm-global":
			prefix := strings.Split(u.Root, "/lib/node_modules/")[0]
			action.Command = messages.PlanNpmPrefix + Quote(prefix) + messages.PlanNpmUninstall + Quote(u.OwnerDetail)
		case "nvm-node":
			action.Command = messages.PlanNvmUninstall + Quote(u.OwnerDetail)
		}
		if action.Command != "" {
			action.Action = "uninstall"
			action.Reversible = true
		}
	}
	if review || action.Command != "" {
		a.Action = &action
	}
	return a
}

// AssessUnits evaluates the complete inventory before applying any tool filter.
func AssessUnits(r model.Report) map[string]model.UnitAssessment {
	assessments := make(map[string]model.UnitAssessment, len(r.Units))
	for _, u := range r.Units {
		if u.ID == "" {
			continue
		}
		if _, ok := assessments[u.ID]; !ok {
			assessments[u.ID] = assessUnit(r, u)
		}
	}
	return assessments
}

func Plan(r model.Report) []model.Action { return PlanFor(r, "") }

func PlanFor(r model.Report, target string) []model.Action {
	assessments := r.UnitAssessments
	if assessments == nil {
		assessments = AssessUnits(r)
	}
	selected := map[string]bool{}
	if target != "" {
		for _, t := range r.Tools {
			if t.Name == target {
				for _, c := range t.Copies {
					selected[c.UnitID] = true
				}
			}
		}
	}
	out := []model.Action{}
	seen := map[string]bool{}
	for _, u := range r.Units {
		if seen[u.ID] || target != "" && !selected[u.ID] {
			continue
		}
		seen[u.ID] = true
		if a := assessments[u.ID].Action; a != nil {
			out = append(out, *a)
		}
	}
	return out
}
