package scan

import (
	"encoding/json"
	"fmt"
	messages "github.com/Feng6611/beaver/internal/report"
	"path/filepath"
	"sort"
	"strings"
)

// All installed receipts participate, including formulas without PATH commands.
// Missing/invalid coverage is explicit and blocks formula uninstall planning.
func (s *Scanner) collectBrewDependencies() {
	pattern := s.brewPrefix + "/Cellar/*/*/INSTALL_RECEIPT.json"
	paths, e := s.FS.Glob(pattern)
	s.accessError(pattern, e)
	gaps := 0
	if e != nil {
		gaps++
	}
	seenOwners := map[string]bool{}
	attemptedOwners := map[string]bool{}
	reverse := map[string]map[string]bool{}
	for _, p := range paths {
		owner := strings.Split(strings.TrimPrefix(p, s.brewPrefix+"/Cellar/"), "/")[0]
		attemptedOwners[owner] = true
		var receipt struct {
			Dependencies *[]struct {
				FullName string `json:"full_name"`
				Name     string `json:"name"`
			} `json:"runtime_dependencies"`
		}
		if json.Unmarshal([]byte(s.read(p)), &receipt) != nil || receipt.Dependencies == nil {
			gaps++
			continue
		}

		seenOwners[owner] = true
		s.report.ReferencesChecked = append(s.report.ReferencesChecked, p)
		for _, dep := range *receipt.Dependencies {
			name := dep.FullName
			if name == "" {
				name = dep.Name
			}
			if name == "" {
				gaps++
				continue
			}
			for _, key := range []string{name, filepath.Base(name)} {
				if reverse[key] == nil {
					reverse[key] = map[string]bool{}
				}
				reverse[key][owner] = true
			}
		}
	}
	missing := map[string]bool{}
	for _, t := range s.tools {
		for _, c := range t.Copies {
			if c.Channel == "brew-formula" && !seenOwners[c.OwnerDetail] && !attemptedOwners[c.OwnerDetail] {
				missing[c.OwnerDetail] = true
			}
		}
	}
	gaps += len(missing)
	if gaps > 0 {
		s.report.ReferencesNotChecked = append(s.report.ReferencesNotChecked, fmt.Sprintf(messages.BrewGraphGapSummary, gaps))
	}
	s.uses = map[string][]string{}
	for dep, owners := range reverse {
		for owner := range owners {
			s.uses[dep] = append(s.uses[dep], owner)
		}
		sort.Strings(s.uses[dep])
	}
}
