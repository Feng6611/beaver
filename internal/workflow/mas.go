package workflow

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// MASApp represents a Mac App Store application discovered via its _MASReceipt.
type MASApp struct {
	Name     string
	Path     string
	Version  string
	LastUsed time.Time
}

var plistShortVerRe = regexp.MustCompile(`<key>CFBundleShortVersionString</key>\s*<string>([^<]+)</string>`)

// ScanMASApps discovers Mac App Store apps in /Applications and ~/Applications
// using read-only filesystem checks (no subprocesses, <2ms).
func ScanMASApps(home string) []MASApp {
	dirs := []string{"/Applications"}
	if home != "" {
		dirs = append(dirs, filepath.Join(home, "Applications"))
	}
	seen := map[string]bool{}
	var out []MASApp
	for _, dir := range dirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if !e.IsDir() || !strings.HasSuffix(e.Name(), ".app") {
				continue
			}
			appPath := filepath.Join(dir, e.Name())
			if _, err := os.Stat(filepath.Join(appPath, "Contents", "_MASReceipt", "receipt")); err != nil {
				continue
			}
			name := strings.TrimSuffix(e.Name(), ".app")
			if seen[name] {
				continue
			}
			seen[name] = true
			ver := readAppShortVersion(filepath.Join(appPath, "Contents", "Info.plist"))
			last := appLastUsed(appPath)
			out = append(out, MASApp{
				Name:     name,
				Path:     appPath,
				Version:  ver,
				LastUsed: last,
			})
		}
	}
	return out
}

func readAppShortVersion(plistPath string) string {
	data, err := os.ReadFile(plistPath)
	if err != nil {
		return "—"
	}
	if m := plistShortVerRe.FindSubmatch(data); len(m) == 2 {
		v := strings.TrimSpace(string(m[1]))
		if v != "" {
			return v
		}
	}
	return "—"
}

func appLastUsed(appPath string) time.Time {
	// Check main executable inside Contents/MacOS/ first, fall back to bundle dir atime.
	macOSDir := filepath.Join(appPath, "Contents", "MacOS")
	if entries, err := os.ReadDir(macOSDir); err == nil {
		var newest time.Time
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			if t := FileLastUsed(filepath.Join(macOSDir, e.Name())); t.After(newest) {
				newest = t
			}
		}
		if !newest.IsZero() {
			return newest
		}
	}
	return FileLastUsed(appPath)
}
