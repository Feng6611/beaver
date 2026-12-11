package rules

import (
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/Feng6611/muster/internal/model"
	messages "github.com/Feng6611/muster/internal/report"
)

type ReadFile func(string) ([]byte, error)

// Restrict automatic edits to one literal absolute directory in one standalone
// zsh export. The execution phase separately verifies its xtrace line.
var pathExport = regexp.MustCompile(`^export[ \t]+PATH=(?:"([^"]+)"|([^" \t]+))[ \t]*$`)
var literalDirectory = regexp.MustCompile(`^(?:/|\$HOME/|\$\{HOME\}/)[a-zA-Z0-9_./+ -]*$`)

func RCPath(line, home string) string {
	m := pathExport.FindStringSubmatch(strings.TrimSpace(line))
	if m == nil {
		return ""
	}
	value := m[1]
	if value == "" {
		value = m[2]
	}
	a, b, ok := strings.Cut(value, ":")
	if !ok {
		return ""
	}
	if a == "$PATH" || a == "${PATH}" {
		a = b
	} else if m[1] == "" || b != "$PATH" && b != "${PATH}" {
		return ""
	}
	if !literalDirectory.MatchString(a) {
		return ""
	}
	a = strings.ReplaceAll(strings.ReplaceAll(a, "${HOME}", home), "$HOME", home)
	if filepath.Clean(a) != a || a == "/" {
		return ""
	}
	return a
}

func RCActionList(r model.Report, read ReadFile, home, removedRoot string) []model.Action {
	out := []model.Action{}
	names := []string{}
	for _, t := range r.Tools {
		if t.ActiveCopyID != "" {
			names = append(names, t.Name)
		}
	}
	slices.Sort(names)
	seen := map[string][]model.RCLocation{}
	for _, base := range []string{".zshenv", ".zprofile", ".zshrc", ".zlogin"} {
		path := filepath.Join(home, base)
		body, err := read(path)
		if err != nil {
			continue
		}
		for i, line := range strings.Split(string(body), "\n") {
			dir := RCPath(line, home)
			if dir == "" {
				continue
			}
			reason := ""
			if removedRoot != "" {
				if dir == removedRoot || strings.HasPrefix(dir, removedRoot+"/") {
					reason = "removed-unit"
				}
			} else {
				for _, f := range r.Findings {
					loc := fmt.Sprintf(messages.StaticPathSource, path, i+1)
					if f.Path != dir || !slices.Contains(f.SourceLocations, loc) {
						continue
					}
					if f.Kind == "path-not-a-dir" || f.Kind == "path-missing-dir" {
						reason = f.Kind
						break
					}
					if f.Kind == "path-duplicate" && len(seen[dir]) > 0 {
						reason = f.Kind
					}
				}
			}
			var earlier []model.RCLocation
			if reason == "path-duplicate" {
				earlier = seen[dir]
			}
			seen[dir] = append(seen[dir], model.RCLocation{Path: path, Line: i + 1})
			if reason == "" {
				continue
			}
			out = append(out, model.Action{
				UnitID: path, Action: "rc-disable-line", Path: path, Before: model.Before{Path: path},
				Edit: model.RCEdit{Line: i + 1, Text: line, Reason: reason, Directory: dir, Digest: Digest(body), Earlier: earlier},
				Risk: "medium", RequiresTTY: true, Reversible: true, ActiveNames: names,
				Reasons: []string{fmt.Sprintf(messages.TODO_RCStaticPathEvidence, path, i+1), line},
			})
		}
	}
	return out
}

func SharedTrash(r model.Report, request Removal, home, identity string) []model.Action {
	if !request.All || request.Target != "claude" || len(Targets(r, request.Target)) != 0 || identity == "" {
		return nil
	}
	path := filepath.Join(home, ".claude")
	return []model.Action{{UnitID: path, Path: path, Before: model.Before{Path: path},
		Action: "trash-path", Evidence: identity, Risk: "medium", RequiresTTY: true, Reversible: true}}
}
