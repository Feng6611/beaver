package scan

import (
	"github.com/Feng6611/muster/internal/model"
	"github.com/Feng6611/muster/internal/rules"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

var pythonHelper = regexp.MustCompile(`^(pip[23](\.[0-9]+)?|idle[23](\.[0-9]+)?|pydoc[23](\.[0-9]+)?|2to3(-[0-9]+\.[0-9]+)?|python[23](\.[0-9]+)?-config)$`)

func treeRoot(p, marker string, parts int) string {
	i := strings.Index(p, marker)
	if i < 0 {
		return ""
	}
	rest := strings.Split(p[i+len(marker):], "/")
	if len(rest) < parts {
		return ""
	}
	return p[:i] + marker + strings.Join(rest[:parts], "/")
}
func unitIdentity(c model.Copy) (kind, owner, root string) {
	p := c.RealPath
	if root = treeRoot(p, "/Cellar/", 1); root != "" && (c.Channel == "brew-formula" || c.Channel == "npm-global" && (strings.HasPrefix(p, "/opt/homebrew/Cellar/") || strings.HasPrefix(p, "/usr/local/Cellar/"))) {
		return "brew-formula", filepath.Base(root), root
	}
	if root = treeRoot(p, "/Caskroom/", 1); root != "" && (c.Channel == "brew-cask" || strings.HasPrefix(p, "/opt/homebrew/Caskroom/") || strings.HasPrefix(p, "/usr/local/Caskroom/")) {
		return "brew-cask", filepath.Base(root), root
	}
	if root = treeRoot(p, "/Python.framework/Versions/", 1); root != "" && strings.HasPrefix(p, "/Library/Frameworks/") {
		return "python-framework", filepath.Base(root), root
	}
	nvm := treeRoot(p, "/.nvm/versions/node/", 1)
	if c.Channel == "npm-global" && !(nvm != "" && (c.OwnerDetail == "npm" || c.OwnerDetail == "corepack")) {
		prefix := strings.Split(p, "/lib/node_modules/")[0]
		return "npm-global", c.OwnerDetail, prefix + "/lib/node_modules/" + c.OwnerDetail
	}
	if nvm != "" && (c.Channel == "nvm-node" || c.Channel == "npm-global") {
		return "nvm-node", filepath.Base(nvm), nvm
	}
	if c.Channel == "pkg" {
		return "pkg", c.OwnerDetail, filepath.Dir(filepath.Dir(p))
	}
	if c.Channel == "brew-cask" {
		if i := strings.Index(p, ".app/"); i >= 0 {
			return c.Channel, c.OwnerDetail, p[:i+4]
		}
		return c.Channel, c.OwnerDetail, c.OwnerDetail
	}
	if i := strings.Index(p, ".app/"); i >= 0 {
		kind := c.Channel
		if c.UpdateBy == "mas" {
			kind = "mas"
		}
		return kind, p[:i+4], p[:i+4]
	}
	if c.Channel == "app-bundled" && c.OwnerDetail != "" {
		return c.Channel, c.OwnerDetail, c.OwnerDetail
	}
	return c.Channel, c.OwnerDetail, p
}
func buildInstallUnits(r *model.Report, pkgOwns func(id, path string) bool) {
	units := map[string]*model.InstallUnit{}
	runtimes := map[string]model.InstallUnit{}
	ownedApps := map[string]model.InstallUnit{}
	for _, t := range r.Tools {
		for _, c := range t.Copies {
			if c.Channel == "brew-cask" {
				k, o, root := unitIdentity(c)
				if strings.HasSuffix(root, ".app") {
					ownedApps[root] = model.InstallUnit{Kind: k, OwnerDetail: o, Root: root}
				}
			}
		}
	}
	for _, t := range r.Tools {
		if t.Name != "node" {
			continue
		}
		for _, c := range t.Copies {
			k, o, root := unitIdentity(c)
			if k == "npm-global" {
				continue
			}
			idkey := root
			if k == "pkg" {
				idkey = o
			}
			u := model.InstallUnit{ID: k + ":" + idkey, Kind: k, OwnerDetail: o, Root: root}
			runtimes[filepath.Dir(filepath.Dir(c.RealPath))] = u
		}
	}
	for ti := range r.Tools {
		t := &r.Tools[ti]
		for ci := range t.Copies {
			c := &t.Copies[ci]
			kind, owner, root := unitIdentity(*c)
			if app, ok := ownedApps[root]; ok {
				kind, owner = app.Kind, app.OwnerDetail
			}
			builtinNpm := c.Channel == "npm-global" && (c.OwnerDetail == "npm" || c.OwnerDetail == "corepack" || c.OwnerDetail == "npx")
			if builtinNpm {
				prefix := strings.Split(c.RealPath, "/lib/node_modules/")[0]
				if u, ok := runtimes[prefix]; ok && (u.Kind != "pkg" || pkgOwns != nil && pkgOwns(u.OwnerDetail, c.RealPath)) {
					kind, owner, root = u.Kind, u.OwnerDetail, u.Root
				}
			}
			key := root
			if kind == "pkg" {
				key = owner
			}
			if kind == "brew-cask" {
				key = owner
			}
			c.UnitID = kind + ":" + key
			component := builtinNpm || (kind == "nvm-node" || kind == "brew-formula" && (owner == "node" || strings.HasPrefix(owner, "node@"))) && (t.Name == "npm" || t.Name == "npx" || t.Name == "corepack" || c.OwnerDetail == "npm" || c.OwnerDetail == "corepack")
			if (kind == "python-framework" || kind == "brew-formula" && strings.HasPrefix(owner, "python")) && pythonHelper.MatchString(t.Name) {
				component = true
			}
			c.RuntimeComponent = component
			if units[c.UnitID] == nil {
				units[c.UnitID] = &model.InstallUnit{ID: c.UnitID, Kind: kind, OwnerDetail: owner, Root: root, Copies: []model.UnitCopy{}, Notes: []string{}}
			}
			units[c.UnitID].Copies = append(units[c.UnitID].Copies, model.UnitCopy{ID: c.ID, Name: t.Name, Path: c.Path, RealPath: c.RealPath, RuntimeComponent: component})
		}
		t.UnitCount = model.ProviderCount(*t)
	}
	ids := []string{}
	for id := range units {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	r.Units = []model.InstallUnit{}
	for _, id := range ids {
		r.Units = append(r.Units, *units[id])
	}
	r.UnitAssessments = rules.AssessUnits(*r)
	for i := range r.Units {
		r.Units[i].Notes = r.UnitAssessments[r.Units[i].ID].Notes
	}
}
