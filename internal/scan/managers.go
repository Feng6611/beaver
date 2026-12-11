package scan

import (
	"path/filepath"
	"strings"

	"github.com/Feng6611/muster/internal/model"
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

func executable(fs FS, path string) (string, bool) {
	info, err := fs.Stat(path)
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0111 == 0 {
		return "", false
	}
	real, err := fs.EvalSymlinks(path)
	return real, err == nil
}
