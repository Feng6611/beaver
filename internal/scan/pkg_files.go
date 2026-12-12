package scan

import (
	"path/filepath"
	"strings"
	"sync"

	messages "github.com/Feng6611/beaver/internal/report"
)

func pkgFields(output string) map[string]string {
	fields := map[string]string{}
	for _, line := range strings.Split(output, "\n") {
		if key, value, ok := strings.Cut(line, ":"); ok {
			fields[strings.TrimSpace(key)] = strings.TrimSpace(value)
		}
	}
	return fields
}

type cachedPkgFiles struct {
	once  sync.Once
	paths map[string]bool
}

// pkgutil lists paths relative to the receipt's volume and install location.
func (s *Scanner) pkgOwns(id, path string) bool {
	cell, _ := s.pkgFileLists.LoadOrStore(id, &cachedPkgFiles{})
	list := cell.(*cachedPkgFiles)
	list.once.Do(func() {
		source := messages.PkgEvidencePrefix + id
		info := pkgFields(s.command(source, "pkgutil", "--pkg-info", id))
		volume, location := info["volume"], info["location"]
		if !filepath.IsAbs(volume) || location == "" {
			return
		}
		root := filepath.Join(volume, location)
		list.paths = map[string]bool{}
		for _, entry := range strings.Split(s.command(source, "pkgutil", "--files", id), "\n") {
			entry = filepath.Clean(strings.TrimSuffix(entry, "\r"))
			if entry != "." && entry != ".." && !filepath.IsAbs(entry) && !strings.HasPrefix(entry, "../") {
				list.paths[filepath.Join(root, entry)] = true
			}
		}
	})
	return list.paths[path]
}
