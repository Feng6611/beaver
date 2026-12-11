package rules

import (
	"github.com/Feng6611/muster/internal/model"
	messages "github.com/Feng6611/muster/internal/report"
	"sort"
	"strings"
)

type member struct {
	name string
	c    model.Copy
}
type unitAssessment struct {
	candidate, blocked, unique, review bool
	reasons, impacts                   []string
	members                            []member
}

func assessUnit(r model.Report, u model.InstallUnit) unitAssessment {
	a := unitAssessment{reasons: []string{}, impacts: []string{}, members: []member{}}
	removed := map[string]bool{u.ID: true}
	// Removing a runtime/formula also removes physically nested package units.
	switch u.Kind {
	case "nvm-node", "brew-formula", "brew-cask", "python-framework":
		for _, child := range r.Units {
			if child.Root != "" && strings.HasPrefix(child.Root, u.Root+"/") {
				removed[child.ID] = true
			}
		}
	}
	seenImpacts := map[string]bool{}
	hasPrimary := false
	protected, used := false, false
	for _, t := range r.Tools {
		for _, c := range t.Copies {
			if !removed[c.UnitID] {
				continue
			}
			a.members = append(a.members, member{t.Name, c})
			if c.UnitID == u.ID && !c.RuntimeComponent {
				hasPrimary = true
				if model.ProviderCount(t) >= 2 {
					a.candidate = true
				}
			}
			protected = protected || c.Level == "protected" || c.Level == "app-bundled" || c.Channel == "system" || c.Channel == "app-bundled"
			used = used || c.Resolution == "active" || c.Level == "active" || c.Level == "in-use" || c.Running || len(c.References) > 0
			a.review = a.review || c.Level == "review"
			for _, impact := range c.TakesWithIt {
				if !seenImpacts[impact] {
					seenImpacts[impact] = true
					a.impacts = append(a.impacts, impact)
				}
			}
			// An on-PATH command must survive removal through another installation.
			if c.OnPath {
				remaining := false
				for _, other := range t.Copies {
					if other.OnPath && !removed[other.UnitID] {
						remaining = true
					}
				}
				if !remaining {
					a.unique = true
				}
			}
		}
	}
	if !hasPrimary {
		a.candidate = false
		a.reasons = append(a.reasons, messages.UnitRuntimeOnly)
	}
	if !a.candidate {
		a.reasons = append(a.reasons, messages.UnitNotDuplicate)
	}
	if u.Kind == "pip-script" {
		a.blocked = true
		a.reasons = append(a.reasons, messages.UnitPipScript)
	}
	if protected {
		a.blocked = true
		a.reasons = append(a.reasons, messages.UnitProtected)
	}
	if used {
		a.blocked = true
		a.reasons = append(a.reasons, messages.UnitUsed)
	}
	if a.unique {
		a.reasons = append(a.reasons, messages.UnitSolePathProvider)
	}
	if len(a.impacts) > 0 {
		a.review = true
		a.reasons = append(a.reasons, messages.UnitImpacts)
	}
	if u.Kind == "pkg" || u.Kind == "python-framework" {
		a.review = true
		a.reasons = append(a.reasons, messages.UnitInstallerReview)
	}
	if messages.BrewDependency(r, u) {
		a.blocked = true
		a.reasons = append(a.reasons, messages.TODO_Dependency)
	}
	if u.Kind == "brew-formula" {
		for _, gap := range r.ReferencesNotChecked {
			if strings.HasPrefix(gap, messages.BrewGraphIncomplete) {
				a.blocked = true
				a.reasons = append(a.reasons, messages.UnitDependencyUnknown)
				break
			}
		}
	}
	return a
}

// UnitSafetyReasons is pure and can explain a blocked unit without an action.
func UnitSafetyReasons(r model.Report, u model.InstallUnit) []string { return assessUnit(r, u).reasons }
func Plan(r model.Report) []model.Action                             { return PlanFor(r, "") }
func PlanFor(r model.Report, target string) []model.Action {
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
		if u.ID == "" || seen[u.ID] {
			continue
		}
		seen[u.ID] = true
		if target != "" && !selected[u.ID] {
			continue
		}
		facts := assessUnit(r, u)
		if !facts.candidate || facts.blocked {
			continue
		}
		a := model.Action{UnitID: u.ID, Path: u.Root, Action: "review", Risk: "medium", RequiresTTY: true, TakesWithIt: facts.impacts, Reasons: facts.reasons, Copies: []model.UnitCopy{}}
		for _, m := range facts.members {
			a.Copies = append(a.Copies, model.UnitCopy{ID: m.c.ID, Name: m.name, Path: m.c.Path, RealPath: m.c.RealPath, RuntimeComponent: m.c.RuntimeComponent})
		}
		sort.Slice(a.Copies, func(i, j int) bool { return a.Copies[i].ID < a.Copies[j].ID })
		if !facts.review && !facts.unique {
			switch u.Kind {
			case "brew-formula":
				a.Command = messages.PlanBrewFormula + Quote(u.OwnerDetail)
			case "brew-cask":
				a.Command = messages.PlanBrewCask + Quote(u.OwnerDetail)
			case "npm-global":
				prefix := strings.Split(u.Root, "/lib/node_modules/")[0]
				a.Command = messages.PlanNpmPrefix + Quote(prefix) + messages.PlanNpmUninstall + Quote(u.OwnerDetail)
			case "nvm-node":
				a.Command = messages.PlanNvmUninstall + Quote(u.OwnerDetail)
			}
			if a.Command != "" {
				a.Action = "uninstall"
				a.Reversible = true
			}
		}
		// Managed unique providers get explanation only, never a speculative action.
		if a.Command == "" && !facts.review {
			continue
		}
		out = append(out, a)
	}
	return out
}
