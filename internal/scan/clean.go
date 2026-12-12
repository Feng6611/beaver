package scan

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"sort"
	"strings"

	"github.com/Feng6611/beaver/internal/model"
	messages "github.com/Feng6611/beaver/internal/report"
	"github.com/Feng6611/beaver/internal/rules"
)

type linkReader interface{ Readlink(string) (string, error) }

// cleanFacts supplies both doctor and clean. No target executable is run.
func (s *Scanner) cleanFacts() {
	seen := map[string]bool{}
	for _, f := range s.report.Findings {
		if f.Kind == "path-missing-dir" {
			seen[f.Path+"\x00"+f.Source] = true
		}
	}
	addMissing := func(dir, source string, locations []string) {
		if _, err := s.FS.Stat(dir); !errors.Is(err, fs.ErrNotExist) {
			return
		}
		key := dir + "\x00" + source
		if !seen[key] {
			s.report.Findings = append(s.report.Findings, model.Finding{Kind: "path-missing-dir", Path: dir, Source: source, SourceLocations: locations})
			seen[key] = true
		}
	}
	for _, name := range startupFiles {
		path := filepath.Join(s.Home, name)
		for i, line := range strings.Split(s.configs[path], "\n") {
			if dir := rules.RCPath(line, s.Home); dir != "" {
				loc := fmt.Sprintf(messages.StaticPathSource, path, i+1)
				addMissing(dir, loc, []string{loc})
			}
		}
	}
	origins := s.pathHelperOrigins()
	dirs := make([]string, 0, len(origins))
	for d := range origins {
		dirs = append(dirs, d)
	}
	sort.Strings(dirs)
	for _, d := range dirs {
		addMissing(d, origins[d], nil)
	}
	reader, ok := s.FS.(linkReader)
	if !ok {
		return
	}
	roots := []struct{ path, kind string }{}
	for _, part := range []string{"Cellar", "Caskroom", "opt"} {
		roots = append(roots, struct{ path, kind string }{filepath.Join(s.brewPrefix, part), "brew"})
	}
	prefixes := map[string]bool{}
	for _, t := range s.report.Tools {
		for _, c := range t.Copies {
			if c.Channel == "npm-global" {
				if i := strings.Index(c.RealPath, "/lib/node_modules/"); i >= 0 {
					prefixes[c.RealPath[:i]] = true
				}
			}
			if t.Name == "node" && (c.Channel == "nvm-node" || c.Channel == "pkg" && c.OwnerDetail == "org.nodejs.node.pkg") {
				prefixes[filepath.Dir(filepath.Dir(c.RealPath))] = true
			}
		}
	}
	for prefix := range prefixes {
		roots = append(roots, struct{ path, kind string }{filepath.Join(prefix, "lib/node_modules"), "npm"})
	}
	visited := map[string]bool{}
	for _, dir := range s.dirs {
		if !filepath.IsAbs(dir) || filepath.Clean(dir) != dir || visited[dir] {
			continue
		}
		visited[dir] = true
		entries, err := s.FS.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if entry.Type()&fs.ModeSymlink == 0 {
				continue
			}
			path := filepath.Join(dir, entry.Name())
			if _, err := s.FS.Stat(path); !errors.Is(err, fs.ErrNotExist) {
				continue
			}
			target, err := reader.Readlink(path)
			if err != nil {
				continue
			}
			if !filepath.IsAbs(target) {
				target = filepath.Join(dir, target)
			}
			target = filepath.Clean(target)
			// Resolve existing ancestors too: a parent may itself point into a manager prefix.
			resolvedTarget, ok := s.resolveMissing(target)
			if !ok {
				continue
			}
			resolvedDir, err := s.FS.EvalSymlinks(dir)
			if err != nil {
				continue
			}
			resolvedPath := filepath.Join(resolvedDir, entry.Name())
			kind := "path-broken-link"
			source := target
			for _, root := range roots {
				if within(path, root.path) || within(target, root.path) || within(resolvedPath, root.path) || within(resolvedTarget, root.path) {
					kind = "path-broken-" + root.kind
					break
				}
			}
			s.report.Findings = append(s.report.Findings, model.Finding{Kind: kind, Path: path, Source: source})
		}
	}
}
func within(path, root string) bool {
	return path == root || strings.HasPrefix(path, root+string(filepath.Separator))
}

// resolveMissing resolves existing ancestors without requiring the leaf to exist.
func (s *Scanner) resolveMissing(path string) (string, bool) {
	current := path
	var suffix []string
	for {
		resolved, err := s.FS.EvalSymlinks(current)
		if err == nil {
			for i := len(suffix) - 1; i >= 0; i-- {
				resolved = filepath.Join(resolved, suffix[i])
			}
			return resolved, true
		}
		if !errors.Is(err, fs.ErrNotExist) || current == "/" {
			return "", false
		}
		suffix = append(suffix, filepath.Base(current))
		current = filepath.Dir(current)
	}
}
