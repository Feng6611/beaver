package rules

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/Feng6611/muster/internal/model"
	messages "github.com/Feng6611/muster/internal/report"
)

var stableVersion = regexp.MustCompile(`^v?([0-9]+)(?:\.([0-9]+))?(?:\.([0-9]+))?(?:_([0-9]+))?$`)

func versionParts(s string) ([4]uint64, bool) {
	var parts [4]uint64
	m := stableVersion.FindStringSubmatch(s)
	if m == nil {
		return parts, false
	}
	for i, text := range m[1:] {
		if text == "" {
			continue
		}
		n, err := strconv.ParseUint(text, 10, 64)
		if err != nil {
			return parts, false
		}
		parts[i] = n
	}
	return parts, true
}

func Change(current, latest string) string {
	a, ok := versionParts(current)
	b, valid := versionParts(latest)
	if !ok || !valid {
		return "unknown"
	}
	for i, n := range a {
		if n > b[i] {
			return "unknown"
		}
		if n < b[i] {
			return []string{"major", "minor", "patch", "patch"}[i]
		}
	}
	return "unknown"
}

func EvaluateUpdate(u model.Update, r model.Report) model.Update {
	u.Change = Change(u.Current, u.Latest)
	if u.Blocked == "" {
		if u.Change == "unknown" {
			u.Blocked = messages.TODO_UnverifiedUpdate
		}
		for _, t := range r.Tools {
			for _, c := range t.Copies {
				if c.UnitID != u.UnitID && (u.Path == "" || !strings.HasPrefix(c.RealPath, u.Path+"/")) {
					continue
				}
				if c.UpdateBy == "self-updating(Sparkle)" {
					u.Blocked = messages.TODO_SelfUpdating
				} else if u.Blocked == "" && (c.Running || len(c.TakesWithIt) > 0 ||
					slices.ContainsFunc(c.References, func(ref model.Reference) bool { return ref.Kind != "brew-dependent" })) {
					u.Blocked = messages.TODO_UpdateInUse
				}
			}
		}
	}
	u.Selected = u.Blocked == "" && (u.Change == "patch" || u.Change == "minor")
	return u
}

func UpgradeAction(u model.Update, r model.Report, managers model.Managers, explicit bool) (model.Action, bool) {
	u = EvaluateUpdate(u, r)
	if u.Blocked != "" || !u.Selected && !(explicit && u.Change == "major") {
		return model.Action{}, false
	}
	var argv []string
	switch u.Kind {
	case "brew-formula", "brew-cask":
		argv = []string{managers.Brew, "upgrade", "--" + strings.TrimPrefix(u.Kind, "brew-"), u.Name}
	case "npm-global":
		argv = []string{managers.NPM[u.Scope], "--prefix", u.Scope, "install", "--global", u.Name + "@" + u.Latest}
	default:
		return model.Action{}, false
	}
	encoded, _ := json.Marshal(u)
	a := model.Action{UnitID: u.UnitID, Action: "upgrade-unit", Argv: argv, Path: u.Path,
		Before: model.Before{Path: u.Path, Version: u.Current}, Risk: "low",
		Reasons:  []string{fmt.Sprintf(messages.TODO_UpdateVersion, u.Current, u.Latest, u.Change)},
		Evidence: Digest(encoded), Command: messages.ActionCommand(argv)}
	for _, unit := range r.Units {
		if unit.ID == u.UnitID {
			a.Evidence += UnitEvidence(r, unit)
			a.Copies = actionCopies(unit)
			break
		}
	}
	if u.Change == "major" {
		a.Risk, a.RequiresTTY = "medium", true
	}
	return a, true
}
