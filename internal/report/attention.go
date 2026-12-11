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
		a, b, _ := unitLevels(r, t)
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
		groups[strings.Join(ids, "\x00")] = append(groups[strings.Join(ids, "\x00")], t)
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
		ai, bi, _ := unitLevels(r, out[i])
		aj, bj, _ := unitLevels(r, out[j])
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
