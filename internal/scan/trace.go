package scan

import (
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/Feng6611/beaver/internal/model"
	messages "github.com/Feng6611/beaver/internal/report"
	"github.com/Feng6611/beaver/internal/run"
)

var xtraceLine = regexp.MustCompile(`^\++(.+):([0-9]+)>\s?(.*)$`)

// parseShellTrace observes expanded assignments from a clean shell. It never
// seeds origins from the current process environment. path_helper additions
// are attributed to the matching paths file only when its invocation is seen.
func parseShellTrace(trace, initial string, helperPaths map[string]string) (map[string]string, string) {
	sources := map[string]string{}
	current := filepath.SplitList(initial)
	helperPending := false
	context := ""
	for _, line := range strings.Split(trace, "\n") {
		m := xtraceLine.FindStringSubmatch(line)
		if len(m) == 0 {
			continue
		}
		if strings.HasPrefix(strings.TrimSpace(m[3]), "#") {
			continue
		}
		origin := m[1] + ":" + m[2]
		if filepath.IsAbs(m[1]) {
			context = origin
		} else if (m[1] == "(eval)" || m[1] == "eval") && context != "" {
			origin = context
		}
		words, ok := traceWords(m[3])
		if !ok || len(words) == 0 {
			continue
		}
		if words[0] == "print" && strings.Contains(m[3], run.TracePathMarker) {
			break
		}
		if words[0] == "/usr/libexec/path_helper" {
			helperPending = true
			continue
		}
		next, assigned := traceAssignment(words, current)
		if !assigned {
			continue
		}
		previous := pathSet(current)
		for _, dir := range next {
			if sources[dir] != "" {
				continue
			}
			if source := helperPaths[filepath.Clean(dir)]; helperPending && source != "" {
				sources[dir] = source
			} else if !previous[dir] {
				sources[dir] = origin
			}
		}
		current = next
		helperPending = false
	}
	return sources, strings.Join(current, string(filepath.ListSeparator))
}
func traceAssignment(words, current []string) ([]string, bool) {
	// eval's quoted assignment can precede the expanded (eval) xtrace line.
	if len(words) == 2 && words[0] == "eval" {
		if expanded, ok := traceWords(words[1]); ok {
			return traceAssignment(expanded, current)
		}
	}
	for i, w := range words {
		if strings.HasPrefix(w, "PATH=") {
			return filepath.SplitList(strings.TrimPrefix(w, "PATH=")), true
		}
		if w == "path=(" || w == "path+=(" {
			next := []string{}
			if w == "path+=(" {
				next = append(next, current...)
			}
			for _, entry := range words[i+1:] {
				if entry == ")" {
					break
				}
				next = append(next, entry)
			}
			return next, true
		}
	}
	return nil, false
}
func pathSet(dirs []string) map[string]bool {
	out := map[string]bool{}
	for _, dir := range dirs {
		out[dir] = true
	}
	return out
}
func finalTracePath(stdout string) (string, bool) {
	path := ""
	found := false
	for _, line := range strings.Split(stdout, "\n") {
		if strings.HasPrefix(line, run.TracePathMarker) {
			path = strings.TrimPrefix(line, run.TracePathMarker)
			found = true
		}
	}
	return path, found
}

// Current-session PATH stays authoritative for active/shadowed resolution.
func (s *Scanner) compareCleanTrace(trace, final string) {
	origins, _ := parseShellTrace(trace, run.CleanShellPath, s.pathHelperOrigins())
	clean := pathSet(filepath.SplitList(final))
	current := pathSet(filepath.SplitList(s.Path))
	s.sources = map[string]string{}
	for _, dir := range filepath.SplitList(s.Path) {
		source := origins[dir]
		if !clean[dir] {
			source = "inherited"
		} else if source == "" {
			source = "unknown"
		}
		s.sources[dir] = source
	}
	seen := map[string]bool{}
	for _, dir := range filepath.SplitList(final) {
		if !current[dir] && !seen[dir] {
			source := origins[dir]
			if source == "" {
				source = "unknown"
			}
			s.report.Findings = append(s.report.Findings, model.Finding{Kind: "path-not-in-current-session", Path: dir, Source: source})
			seen[dir] = true
		}
	}
	s.report.OtherContexts = append(s.report.OtherContexts, messages.CleanShellPathPrefix+final)
	s.report.Notes = append(s.report.Notes, messages.CleanShellComparison)
}
func (s *Scanner) pathHelperOrigins() map[string]string {
	out := map[string]string{}
	files := []string{"/etc/paths"}
	paths, e := s.FS.Glob("/etc/paths.d/*")
	s.accessError("/etc/paths.d/*", e)
	sort.Strings(paths)
	files = append(files, paths...)
	for _, p := range files {
		body := s.read(p)
		for i, line := range strings.Split(body, "\n") {
			dir := filepath.Clean(strings.TrimSpace(line))
			if filepath.IsAbs(dir) && out[dir] == "" {
				out[dir] = fmt.Sprintf("%s:%d", p, i+1)
			}
		}
	}
	return out
}

// traceWords decodes only expanded quoting/backslashes from xtrace. It does
// not expand variables, command substitutions, globbing or shell operators.
func traceWords(s string) ([]string, bool) {
	out := []string{}
	var word strings.Builder
	quote := rune(0)
	escape := false
	started := false
	for _, r := range s {
		if escape {
			word.WriteRune(r)
			escape = false
			started = true
			continue
		}
		if r == '\\' && quote != '\'' {
			escape = true
			started = true
			continue
		}
		if quote != 0 {
			if r == quote {
				quote = 0
			} else {
				word.WriteRune(r)
			}
			continue
		}
		if r == '\'' || r == '"' {
			quote = r
			started = true
			continue
		}
		if r == ';' {
			if started {
				out = append(out, word.String())
				word.Reset()
				started = false
			}
			out = append(out, ";")
			continue
		}
		if r == ' ' || r == '\t' {
			if started {
				out = append(out, word.String())
				word.Reset()
				started = false
			}
			continue
		}
		word.WriteRune(r)
		started = true
	}
	if escape || quote != 0 {
		return nil, false
	}
	if started {
		out = append(out, word.String())
	}
	return out, true
}

// TraceHasPathExport proves that the exact startup line ran a standalone PATH
// export in the verification shell. Expanded values may be shell-quoted.
func TraceHasPathExport(trace, file string, line int, dir string, earlier []model.RCLocation) bool {
	earlierRan := len(earlier) == 0
	for _, output := range strings.Split(trace, "\n") {
		m := xtraceLine.FindStringSubmatch(output)
		if len(m) == 0 {
			continue
		}
		words, ok := traceWords(m[3])
		if !ok {
			continue
		}
		if len(words) == 2 && words[0] == "export" {
			words = words[1:]
		}
		if len(words) == 1 {
			value, ok := strings.CutPrefix(words[0], "PATH=")
			if !ok || !slices.Contains(filepath.SplitList(value), dir) {
				continue
			}
			if m[1] == file && m[2] == strconv.Itoa(line) && earlierRan {
				return true
			}
			earlierRan = earlierRan || slices.ContainsFunc(earlier, func(location model.RCLocation) bool {
				return m[1] == location.Path && m[2] == strconv.Itoa(location.Line)
			})
		}
	}
	return false
}
