package scan

import (
	"path/filepath"
	"regexp"
	"strings"
)

var xtraceLine = regexp.MustCompile(`^\++(.+):([0-9]+)>\s?(.*)$`)

// parseShellTrace consumes expanded xtrace assignments, never evaluates shell
// source. Existing input PATH entries and additions preceding the first user
// startup file are inherited. Unknown/dynamic syntax is left unclaimed.
func parseShellTrace(trace, home, initial string) (map[string]string, string) {
	sources := map[string]string{}
	current := filepath.SplitList(initial)
	for _, d := range current {
		sources[d] = "inherited"
	}
	userStarted := false
	for _, line := range strings.Split(trace, "\n") {
		m := xtraceLine.FindStringSubmatch(line)
		if len(m) == 0 {
			continue
		}
		source := m[1]
		if strings.HasPrefix(source, home+"/") {
			switch filepath.Base(source) {
			case ".zshenv", ".zprofile", ".zshrc", ".zlogin":
				userStarted = true
			}
		}
		words, ok := traceWords(m[3])
		if !ok {
			continue
		}
		var next []string
		assigned := false
		for i, w := range words {
			if strings.HasPrefix(w, "PATH=") {
				next = filepath.SplitList(strings.TrimPrefix(w, "PATH="))
				assigned = true
				break
			}
			if w == "path=(" || w == "path+=(" {
				if w == "path+=(" {
					next = append([]string{}, current...)
				}
				for _, entry := range words[i+1:] {
					if entry == ")" {
						break
					}
					next = append(next, entry)
				}
				assigned = true
				break
			}
		}
		if !assigned {
			continue
		}
		origin := "inherited"
		if userStarted {
			origin = source + ":" + m[2]
		}
		for _, d := range next {
			if _, seen := sources[d]; !seen {
				sources[d] = origin
			}
		}
		current = next
	}
	return sources, strings.Join(current, string(filepath.ListSeparator))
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
