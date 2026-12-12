package scan

import (
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/Feng6611/beaver/internal/model"
	messages "github.com/Feng6611/beaver/internal/report"
)

// Match whole paths in quoted config values, XML text, and shell words.
// A directory reference is recognized only when the directory itself is named.
var configPath = regexp.MustCompile(`(?m)"(/[^"\r\n]*)"|'(/[^'\r\n]*)'|>(/[^<\r\n]*)<|(?:^|[ \t=:"'>(,;])(/[^\s"'<>:;,()]+)`)

func (s *Scanner) indexConfigReferences() {
	s.configRefs = map[string][]model.Reference{}
	locations := make([]string, 0, len(s.configs))
	for location := range s.configs {
		locations = append(locations, location)
	}
	sort.Strings(locations)
	resolved := map[string]string{}
	for _, location := range locations {
		ref := model.Reference{Kind: "path-reference", Location: location, Detail: messages.PathReferenceDetail}
		seen := map[string]bool{}
		for _, match := range configPath.FindAllStringSubmatch(s.configs[location], -1) {
			for _, value := range match[1:] {
				if value == "" {
					continue
				}
				for _, path := range strings.Split(value, ":") {
					if !filepath.IsAbs(path) {
						continue
					}
					path = filepath.Clean(path)
					real, ok := resolved[path]
					if !ok && s.FS != nil {
						real, _ = s.FS.EvalSymlinks(path)
						resolved[path] = real
					}
					for _, spelling := range []string{path, real} {
						if spelling != "" && !seen[spelling] {
							s.configRefs[spelling] = append(s.configRefs[spelling], ref)
							seen[spelling] = true
						}
					}
				}
			}
		}
	}
}

func (s *Scanner) references(c *model.Copy) {
	if s.configRefs == nil {
		s.indexConfigReferences()
	}
	keys := []string{c.Path, c.RealPath}
	if root := treeRoot(c.RealPath, "/Python.framework/Versions/", 1); root != "" {
		keys = append(keys, root)
	}
	if c.Channel == "nvm-node" {
		keys = append(keys, s.Home+"/.nvm/versions/node/"+c.OwnerDetail)
	}
	seen := map[model.Reference]bool{}
	for _, key := range keys {
		for _, ref := range s.configRefs[key] {
			if !seen[ref] {
				c.References = append(c.References, ref)
				seen[ref] = true
			}
		}
	}
	if c.Channel == "nvm-node" {
		for path, contents := range s.configs {
			if filepath.Base(path) == ".nvmrc" || path == s.Home+"/.nvm/alias/default" {
				selector := strings.TrimSpace(contents)
				if selector == c.OwnerDetail || "v"+selector == c.OwnerDetail {
					c.References = append(c.References, model.Reference{Kind: "version-selector", Location: path, Detail: messages.PathReferenceDetail})
				}
			}
		}
	}
	sort.SliceStable(c.References, func(i, j int) bool {
		a, b := c.References[i], c.References[j]
		if a.Location == b.Location {
			return a.Kind > b.Kind
		}
		return a.Location < b.Location
	})
	if c.Channel == "brew-formula" {
		for _, ref := range s.uses[c.OwnerDetail] {
			c.References = append(c.References, model.Reference{Kind: "brew-dependent", Location: ref, Detail: messages.BrewReceiptDependent})
		}
	}
}
