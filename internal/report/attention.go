package report

import (
	"fmt"
	"github.com/Feng6611/muster/internal/model"
	"sort"
	"strings"
)

func attentionTools(r model.Report, all bool) ([]model.Tool, int) {
	groups := map[string][]model.Tool{}
	hidden := 0
	for _, t := range sortedTools(r) {
		if model.ProviderCount(t) < 2 {
			continue
		}
		levels := map[string]string{}
		for _, c := range t.Copies {
			dependency := false
			for _, u := range r.Units {
				if u.ID == c.UnitID {
					dependency = BrewDependency(r, u)
					break
				}
			}
			if dependency {
				c.Level = "protected"
			}
			if levels[c.UnitID] == "protected" {
				c.Level = "protected"
			}
			levels[c.UnitID] = c.Level
		}
		adjusted := t
		adjusted.Copies = append([]model.Copy{}, t.Copies...)
		for i := range adjusted.Copies {
			if levels[adjusted.Copies[i].UnitID] == "protected" {
				adjusted.Copies[i].Level = "protected"
			}
		}
		a, b, _ := unitLevels(adjusted)
		if !all && a == 0 && b == 0 {
			hidden++
			continue
		}
		ids := []string{}
		seen := map[string]bool{}
		for _, c := range t.Copies {
			if !seen[c.UnitID] {
				ids = append(ids, c.UnitID)
				seen[c.UnitID] = true
			}
		}
		sort.Strings(ids)
		groups[strings.Join(ids, "\x00")] = append(groups[strings.Join(ids, "\x00")], adjusted)
	}
	out := []model.Tool{}
	for _, group := range groups {
		if all {
			out = append(out, group...)
			continue
		}
		primary := 0
		for i, t := range group {
			// Prefer the runtime command over its helper commands. Versioned Python
			// runtimes keep their version in the displayed primary command name.
			if t.Name == "node" || t.Name == "python3" || t.Name == "claude" || t.Name == "git" || strings.HasPrefix(t.Name, "python3.") && !strings.HasSuffix(t.Name, "-config") {
				primary = i
				break
			}
		}
		t := group[primary]
		if len(group) > 1 {
			t.Name += fmt.Sprintf(" +%d", len(group)-1)
		}
		out = append(out, t)
	}
	sort.Slice(out, func(i, j int) bool {
		ai, bi, _ := unitLevels(out[i])
		aj, bj, _ := unitLevels(out[j])
		rank := func(a, b int) int {
			if b > 0 {
				return 2
			}
			if a > 0 {
				return 1
			}
			return 0
		}
		if rank(ai, bi) != rank(aj, bj) {
			return rank(ai, bi) > rank(aj, bj)
		}
		if model.ProviderCount(out[i]) != model.ProviderCount(out[j]) {
			return model.ProviderCount(out[i]) > model.ProviderCount(out[j])
		}
		return out[i].Name < out[j].Name
	})
	return out, hidden
}
