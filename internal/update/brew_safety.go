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
	return safeCaskArtifacts(details.Artifacts)
}

func safeCaskArtifacts(items []json.RawMessage) bool {
	if len(items) == 0 {
		return false
	}
	for _, raw := range items {
		var artifact map[string]json.RawMessage
		if json.Unmarshal(raw, &artifact) != nil {
			return false
		}
		if target, present := artifact["target"]; present {
			var path string
			if json.Unmarshal(target, &path) != nil || path == "" {
				return false
			}
			delete(artifact, "target")
		}
		if len(artifact) != 1 {
			return false
		}
		for key, value := range artifact {
			switch key {
			case "app", "binary", "manpage", "bash_completion", "fish_completion", "zsh_completion":
				var args []json.RawMessage
				if json.Unmarshal(value, &args) != nil || len(args) == 0 {
					return false
				}
			case "zap":
				// Data-only zap directives are inert for plain uninstall.
				if !dataOnlyZap(value) {
					return false
				}
			default:
				return false
			}
		}
	}
	return true
}

func dataOnlyZap(raw json.RawMessage) bool {
	var directives []map[string]json.RawMessage
	if json.Unmarshal(raw, &directives) != nil || len(directives) == 0 {
		return false
	}
	for _, directive := range directives {
		if len(directive) == 0 {
			return false
		}
		for key := range directive {
			switch key {
			case "trash", "rmdir", "delete":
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
	needsReceipt := false
	for _, path := range files {
		if filepath.Ext(path) != ".json" {
			return false
		}
		data, err := c.FS.ReadFile(path)
		var details brewInstalled
		if err != nil || json.Unmarshal(data, &details) != nil {
			return false
		}
		if details.Artifacts == nil {
			// Current Homebrew stores installed artifact evidence in the tab
			// when the installed caskfile only records overrides.
			needsReceipt = true
		} else if !caskArtifactsSafe(details) {
			return false
		}
	}
	data, err := c.FS.ReadFile(filepath.Join(root, "INSTALL_RECEIPT.json"))
	if errors.Is(err, fs.ErrNotExist) {
		return !needsReceipt
	}
	var receipt struct {
		Artifacts    []json.RawMessage `json:"uninstall_artifacts"`
		FlightBlocks *bool             `json:"uninstall_flight_blocks"`
	}
	if err != nil || json.Unmarshal(data, &receipt) != nil || receipt.FlightBlocks != nil && *receipt.FlightBlocks {
		return false
	}
	if needsReceipt {
		return receipt.FlightBlocks != nil && safeCaskArtifacts(receipt.Artifacts)
	}
	return receipt.Artifacts == nil || safeCaskArtifacts(receipt.Artifacts)
}

// BrewOrigin verifies a bare token against Homebrew's selected tap before any
// removal or reinstall and rejects cask artifacts that may run installers.
func BrewOrigin(c scan.Config, argv []string) (origin, blocked string) {
	path, verb, flag, token := argv[0], argv[1], argv[2], argv[3]
	var view struct{ Formulae, Casks []brewInstalled }
	res := c.Runner.Run(path, "info", "--json=v2", flag, token)
	if res.Err != nil || res.TimedOut || json.Unmarshal([]byte(res.Stdout), &view) != nil {
		return "", messages.UnverifiedTap
	}
	list, kind, official := view.Formulae, "formulae", "homebrew/core"
	if flag == "--cask" {
		list, kind, official = view.Casks, "casks", "homebrew/cask"
	}
	if len(list) != 1 || list[0].shortName() != token || list[0].Tap == "" {
		return "", messages.UnverifiedTap
	}
	meta := list[0]
	if meta.Tap != official && !trusted(c.Runner, path, meta.Tap, kind, token) {
		return "", messages.TapUntrusted
	}
	if flag == "--cask" && (!caskArtifactsSafe(meta) || verb != "install" && !installedCaskSafe(c, path, token)) {
		return "", messages.CaskInstaller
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
