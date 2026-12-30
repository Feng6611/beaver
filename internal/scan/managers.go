package scan

import (
	"path/filepath"
	"strings"

	"github.com/Feng6611/beaver/internal/model"
)

// Managers identifies the exact executables used by phase two. The node
// runtime and npm CLI must both belong to the same observed installation.
func Managers(c Config, r model.Report) model.Managers {
	m := model.Managers{NPM: map[string]string{}}
	for _, root := range []string{"/opt/homebrew", "/usr/local"} {
		brew := root + "/bin/brew"
		if real, ok := executable(c.FS, brew); m.Brew == "" && ok &&
			(real == brew || real == root+"/Homebrew/bin/brew" || real == root+"/brew/bin/brew") {
			m.Brew = brew
		}
		mas := root + "/bin/mas"
		if real, ok := executable(c.FS, mas); m.Mas == "" && ok &&
			(real == mas || strings.HasPrefix(real, root+"/Cellar/mas/") && filepath.Base(real) == "mas") {
			m.Mas = mas
		}
		if npm := homebrewNPM(c.FS, root); npm != "" {
			m.NPM[root] = npm
		}
	}
	for _, t := range r.Tools {
		if t.Name != "node" {
			continue
		}
		for _, node := range t.Copies {
			prefix := filepath.Dir(filepath.Dir(node.RealPath))
			nvm := node.Channel == "nvm-node" && filepath.Dir(prefix) == filepath.Join(c.Home, ".nvm", "versions", "node")
			pkg := node.Channel == "pkg" && node.OwnerDetail == "org.nodejs.node.pkg" && prefix == "/usr/local"
			if !nvm && !pkg {
				continue
			}
			npm := filepath.Join(prefix, "bin", "npm")
			real, ok := executable(c.FS, npm)
			if ok && real == filepath.Join(prefix, "lib", "node_modules", "npm", "bin", "npm-cli.js") {
				m.NPM[prefix] = npm
			}
		}
	}
	return m
}

// homebrewNPM returns the npm linked into a Homebrew prefix. Global packages
// live under the prefix, not under the keg that node resolves to, so the
// prefix cannot be derived from the node executable's real path.
func homebrewNPM(fs FS, root string) string {
	node, ok := executable(fs, filepath.Join(root, "bin", "node"))
	keg := strings.TrimSuffix(node, "/bin/node")
	formula := filepath.Base(filepath.Dir(keg))
	if !ok || node != filepath.Join(root, "Cellar", formula, filepath.Base(keg), "bin", "node") ||
		formula != "node" && !strings.HasPrefix(formula, "node@") {
		return ""
	}
	npm := filepath.Join(root, "bin", "npm")
	real, ok := executable(fs, npm)
	cli := filepath.Join("lib", "node_modules", "npm", "bin", "npm-cli.js")
	// npm is either installed into the prefix or kept inside the same keg.
	if !ok || real != filepath.Join(root, cli) && real != filepath.Join(keg, cli) {
		return ""
	}
	return npm
}

func executable(fs FS, path string) (string, bool) {
	info, err := fs.Stat(path)
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0111 == 0 {
		return "", false
	}
	real, err := fs.EvalSymlinks(path)
	return real, err == nil
}
