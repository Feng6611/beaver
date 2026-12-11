package update

import (
	"encoding/json"
	"errors"
	"io/fs"
	"path/filepath"
	"slices"

	messages "github.com/Feng6611/muster/internal/report"
	"github.com/Feng6611/muster/internal/run"
	"github.com/Feng6611/muster/internal/scan"
)

func caskArtifactsSafe(details brewInstalled) bool {
	if len(details.Artifacts) == 0 {
		return false
	}
	for _, raw := range details.Artifacts {
		var artifact map[string]json.RawMessage
		if json.Unmarshal(raw, &artifact) != nil || len(artifact) != 1 {
			return false
		}
		for key := range artifact {
			switch key {
			case "app", "binary", "manpage", "bash_completion", "fish_completion", "zsh_completion", "zap":
				// The allowlist never includes --zap.
			default:
				return false
			}
		}
	}
	return true
}

func installedCaskSafe(c scan.Config, brewPath, token string) bool {
	if !safePackageSegment(token) {
		return false
	}
	root := filepath.Join(filepath.Dir(filepath.Dir(brewPath)), "Caskroom", token, ".metadata")
	files, err := c.FS.Glob(filepath.Join(root, "*", "*", "Casks", token+".*"))
	if err != nil || len(files) == 0 {
		return false
	}
	for _, path := range files {
		if filepath.Ext(path) != ".json" {
			return false
		}
		data, err := c.FS.ReadFile(path)
		var details brewInstalled
		if err != nil || json.Unmarshal(data, &details) != nil || !caskArtifactsSafe(details) {
			return false
		}
	}
	return true
}

// BrewOrigin verifies a bare token against Homebrew's selected tap before any
// removal or reinstall and rejects cask artifacts that may run installers.
func BrewOrigin(c scan.Config, argv []string) (origin, blocked string) {
	path, verb, flag, token := argv[0], argv[1], argv[2], argv[3]
	if !brewCacheSafe(c) {
		return "", messages.TODO_UnverifiedTap
	}
	var view struct{ Formulae, Casks []brewInstalled }
	res := c.Runner.Run(path, "info", "--json=v2", flag, token)
	if res.Err != nil || res.TimedOut || json.Unmarshal([]byte(res.Stdout), &view) != nil {
		return "", messages.TODO_UnverifiedTap
	}
	list, kind, official := view.Formulae, "formulae", "homebrew/core"
	if flag == "--cask" {
		list, kind, official = view.Casks, "casks", "homebrew/cask"
	}
	if len(list) != 1 || list[0].shortName() != token || list[0].Tap == "" {
		return "", messages.TODO_UnverifiedTap
	}
	meta := list[0]
	if meta.Tap != official && !trusted(c.Runner, path, meta.Tap, kind, token) {
		return "", messages.TapUntrusted
	}
	if flag == "--cask" && (!caskArtifactsSafe(meta) || verb != "install" && !installedCaskSafe(c, path, token)) {
		return "", messages.TODO_CaskInstaller
	}
	return meta.Tap, ""
}

func trusted(r run.Runner, path, tap, kind, token string) bool {
	res := r.Run(path, "trust", "--json=v1")
	grants := map[string][]string{}
	if res.Err != nil || res.TimedOut || json.Unmarshal([]byte(res.Stdout), &grants) != nil {
		return false
	}
	return slices.Contains(grants["taps"], tap) || slices.Contains(grants[kind], tap+"/"+token)
}

func brewCacheSafe(c scan.Config) bool {
	for current := filepath.Join(c.Home, "Library", "Caches", "muster", "homebrew"); ; current = filepath.Dir(current) {
		real, err := c.FS.EvalSymlinks(current)
		if err == nil {
			return real == current
		}
		if !errors.Is(err, fs.ErrNotExist) || current == c.Home || current == filepath.Dir(current) {
			return false
		}
	}
}
