package update

import (
	"encoding/json"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/Feng6611/beaver/internal/model"
	messages "github.com/Feng6611/beaver/internal/report"
	"github.com/Feng6611/beaver/internal/rules"
	"github.com/Feng6611/beaver/internal/run"
)

type brewOutdated struct {
	Name      string   `json:"name"`
	Installed []string `json:"installed_versions"`
	Latest    string   `json:"current_version"`
	Pinned    bool     `json:"pinned"`
}

// brewName accepts a formula's string name and a cask's list of display names.
type brewName string

func (n *brewName) UnmarshalJSON(b []byte) error {
	var s string
	if json.Unmarshal(b, &s) == nil {
		*n = brewName(s)
		return nil
	}
	var list []string
	if err := json.Unmarshal(b, &list); err != nil {
		return err
	}
	if len(list) > 0 {
		*n = brewName(list[0])
	}
	return nil
}

type brewInstalled struct {
	Name        brewName          `json:"name"`
	Token       string            `json:"token"`
	Tap         string            `json:"tap"`
	Version     string            `json:"version"`
	Installed   json.RawMessage   `json:"installed"`
	AutoUpdates bool              `json:"auto_updates"`
	Artifacts   []json.RawMessage `json:"artifacts"`
}

func (i brewInstalled) shortName() string {
	if i.Token != "" {
		return i.Token
	}
	return string(i.Name)
}

// A formula is a single unit even if several versions are installed. A
// positive receipt proves it was requested, while a missing receipt flag
// alone does not prove it was installed as a dependency.
func (i brewInstalled) installedOnRequest() *bool {
	var kegs []struct {
		Requested *bool `json:"installed_on_request"`
	}
	if json.Unmarshal(i.Installed, &kegs) != nil || len(kegs) == 0 {
		return nil
	}
	complete := true
	for _, keg := range kegs {
		if keg.Requested != nil && *keg.Requested {
			return keg.Requested
		}
		complete = complete && keg.Requested != nil
	}
	if complete {
		return kegs[0].Requested
	}
	return nil
}

func safePackageSegment(s string) bool {
	return s != "" && s != "." && s != ".." && !strings.ContainsAny(s, "/\\\x00\r\n")
}

func brew(r run.Runner, path string) ([]model.Update, bool) {
	var outdated struct{ Formulae, Casks []brewOutdated }
	res := r.Run(path, "outdated", "--json=v2")
	outdatedOK := res.Err == nil && !res.TimedOut && json.Unmarshal([]byte(res.Stdout), &outdated) == nil && outdated.Formulae != nil && outdated.Casks != nil
	var installed struct{ Formulae, Casks []brewInstalled }
	res = r.Run(path, "info", "--json=v2", "--installed")
	installedOK := res.Err == nil && !res.TimedOut && json.Unmarshal([]byte(res.Stdout), &installed) == nil && installed.Formulae != nil && installed.Casks != nil
	trust := map[string][]string{}
	thirdParty := func(i brewInstalled) bool { return i.Tap != "" && i.Tap != "homebrew/core" && i.Tap != "homebrew/cask" }
	if slices.ContainsFunc(installed.Casks, thirdParty) || slices.ContainsFunc(installed.Formulae, thirdParty) {
		res = r.Run(path, "trust", "--json=v1")
		if res.Err == nil && !res.TimedOut {
			_ = json.Unmarshal([]byte(res.Stdout), &trust)
		}
	}
	prefix := filepath.Dir(filepath.Dir(path))
	rows := []model.Update{}
	for _, input := range []struct {
		kind, dir, trustKey string
		items               []brewOutdated
		metadata            []brewInstalled
	}{
		{"brew-formula", "Cellar", "formulae", outdated.Formulae, installed.Formulae},
		{"brew-cask", "Caskroom", "casks", outdated.Casks, installed.Casks},
	} {
		listed := map[string]bool{}
		for _, item := range input.items {
			name := filepath.Base(item.Name)
			if !safePackageSegment(name) || len(item.Installed) == 0 || item.Latest == "" {
				outdatedOK = false
				continue
			}
			current := item.Installed[0]
			for _, v := range item.Installed[1:] {
				if rank(rules.Change(v, item.Latest)) > rank(rules.Change(current, item.Latest)) {
					current = v
				}
			}
			root := filepath.Join(prefix, input.dir, name)
			u := model.Update{Name: name, Kind: input.kind, Scope: path, Path: root, UnitID: input.kind + ":" + root, Current: current, Latest: item.Latest}
			if input.kind == "brew-cask" {
				u.UnitID = input.kind + ":" + name
			}
			metadata := []brewInstalled{}
			for _, row := range input.metadata {
				if row.shortName() == name {
					metadata = append(metadata, row)
				}
			}
			switch {
			case len(metadata) != 1:
				u.Blocked = messages.UnverifiedTap
			default:
				meta := metadata[0]
				u.Tap = meta.Tap
				if input.kind == "brew-formula" {
					u.InstalledOnRequest = meta.installedOnRequest()
				}
				switch {
				case meta.Tap == "":
					u.Blocked = messages.UnverifiedTap
				case strings.Contains(item.Name, "/") && item.Name != meta.Tap+"/"+name:
					u.Blocked = messages.UnverifiedTap
				case thirdParty(meta) && !slices.Contains(trust["taps"], meta.Tap) && !slices.Contains(trust[input.trustKey], meta.Tap+"/"+name):
					u.Blocked = messages.TapUntrusted
				case item.Pinned:
					u.Blocked = messages.BrewPinned
				case meta.AutoUpdates:
					u.Blocked = messages.SelfUpdating
				case input.kind == "brew-cask" && !caskArtifactsSafe(meta):
					u.Blocked = messages.CaskInstaller
				}
				if app := meta.appPath(); app != "" {
					u.Path = app
				}
			}
			listed[name] = true
			rows = append(rows, u)
		}
		for _, meta := range input.metadata {
			if !meta.AutoUpdates || listed[meta.shortName()] || !safePackageSegment(meta.shortName()) {
				continue
			}
			var version string
			_ = json.Unmarshal(meta.Installed, &version)
			blocked := messages.SelfUpdating
			if thirdParty(meta) && !slices.Contains(trust["taps"], meta.Tap) && !slices.Contains(trust[input.trustKey], meta.Tap+"/"+meta.shortName()) {
				blocked = messages.TapUntrusted
			}
			rows = append(rows, model.Update{Name: meta.shortName(), Kind: input.kind, Scope: path,
				UnitID: input.kind + ":" + meta.shortName(), Path: meta.appPath(), Current: version, Latest: meta.Version, Tap: meta.Tap, Blocked: blocked})
		}
	}
	return rows, outdatedOK && installedOK
}

func rank(change string) int {
	switch change {
	case "patch":
		return 1
	case "minor":
		return 2
	case "major":
		return 3
	default:
		return 4
	}
}

func (i brewInstalled) appPath() string {
	for _, raw := range i.Artifacts {
		var artifact map[string][]json.RawMessage
		if json.Unmarshal(raw, &artifact) != nil {
			continue
		}
		for _, value := range artifact["app"] {
			var app string
			if json.Unmarshal(value, &app) == nil && safePackageSegment(app) && strings.HasSuffix(app, ".app") {
				return filepath.Join("/Applications", app)
			}
		}
	}
	return ""
}

func npm(r run.Runner, executable, prefix string) ([]model.Update, bool) {
	type version struct{ Current, Latest string }
	var rows map[string]json.RawMessage
	res := r.Run(executable, "--prefix", prefix, "outdated", "--global", "--json")
	// npm outdated uses exit 1 to signal available updates. Its stderr can
	// contain diagnostics alongside a valid report.
	if res.TimedOut || (res.ExitCode != 0 && res.ExitCode != 1) ||
		json.Unmarshal([]byte(res.Stdout), &rows) != nil || rows == nil {
		return nil, false
	}
	out := []model.Update{}
	for name, raw := range rows {
		var row version
		scope, pkg, scoped := strings.Cut(name, "/")
		if json.Unmarshal(raw, &row) != nil || row.Current == "" || row.Latest == "" ||
			!safePackageSegment(scope) || scoped && (!strings.HasPrefix(scope, "@") || !safePackageSegment(pkg)) {
			continue
		}
		path := filepath.Join(prefix, "lib", "node_modules", name)
		u := model.Update{Name: name, Kind: "npm-global", Path: path, Scope: prefix, UnitID: "npm-global:" + path, Current: row.Current, Latest: row.Latest}
		if u.IsNodeHelper() {
			u.Blocked = messages.NodeBundledUpdate
			if strings.Contains(prefix, "/.nvm/versions/node/") {
				u.Blocked = messages.NvmUpdate
			}
		}
		out = append(out, u)
	}
	return out, true
}

var masRow = regexp.MustCompile(`^\s*([1-9][0-9]*)\s+(.+?)\s+\(([^() ]+)\s*(?:->|→)\s*([^() ]+)\)\s*$`)

var masArrowRow = regexp.MustCompile(`^\s*([1-9][0-9]*)\s+(.+?)\s+([^() ]+)\s*(?:->|→)\s*([^() ]+)\s*$`)
var masColumns = regexp.MustCompile(`(?: {2,}|\t+)`)

func mas(r run.Runner, path string) ([]model.Update, bool) {
	res := r.Run(path, "outdated")
	if res.Err != nil || res.TimedOut {
		return nil, false
	}
	out := []model.Update{}
	ok := true
	for _, line := range strings.Split(res.Stdout, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		match := masRow.FindStringSubmatch(line)
		if match == nil {
			match = masArrowRow.FindStringSubmatch(line)
		}
		if match == nil {
			fields := masColumns.Split(strings.TrimSpace(line), -1)
			if len(fields) == 4 && masRow.MatchString(fields[0]+" "+fields[1]+" ("+fields[2]+" -> "+fields[3]+")") {
				match = append([]string{line}, fields...)
			}
		}
		if match == nil {
			ok = false
			continue
		}
		out = append(out, model.Update{Name: match[2], Kind: "mas", Scope: path, UnitID: "mas:" + match[1],
			Current: match[3], Latest: match[4], Blocked: messages.MasPrivileges})
	}
	return out, ok
}
