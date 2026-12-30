package scan

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Feng6611/beaver/internal/model"
)

// Homebrew resolves node into a versioned keg while npm and its global
// packages stay in the prefix.
func TestHomebrewNodeManager(t *testing.T) {
	const prefixCLI = "lib/node_modules/npm/bin/npm-cli.js"
	for _, root := range []string{"/opt/homebrew", "/usr/local"} {
		for _, tc := range []struct {
			name, node, npm string
			want            bool
		}{
			{"npm in prefix", "Cellar/node/25.3.0/bin/node", prefixCLI, true},
			{"npm in the same keg", "Cellar/node@22/22.1.0/bin/node", "Cellar/node@22/22.1.0/" + prefixCLI, true},
			{"npm in another keg", "Cellar/node/25.3.0/bin/node", "Cellar/node@22/22.1.0/" + prefixCLI, false},
			{"npm from elsewhere", "Cellar/node/25.3.0/bin/node", "other/npm-cli.js", false},
			{"node from another formula", "Cellar/nodeish/1.0/bin/node", prefixCLI, false},
			{"node is not from a keg", "other/node", prefixCLI, false},
			{"no npm", "Cellar/node/25.3.0/bin/node", "", false},
		} {
			t.Run(root+" "+tc.name, func(t *testing.T) {
				host, err := filepath.EvalSymlinks(t.TempDir())
				if err != nil {
					t.Fatal(err)
				}
				base := filepath.Join(host, root)
				if err := os.MkdirAll(filepath.Join(base, "bin"), 0755); err != nil {
					t.Fatal(err)
				}
				for link, target := range map[string]string{"node": tc.node, "npm": tc.npm} {
					if target == "" {
						continue
					}
					target = filepath.Join(base, target)
					if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
						t.Fatal(err)
					}
					if err := os.WriteFile(target, []byte("fixture"), 0755); err != nil {
						t.Fatal(err)
					}
					if err := os.Symlink(target, filepath.Join(base, "bin", link)); err != nil {
						t.Fatal(err)
					}
				}
				got := Managers(Config{FS: mappedFS{root: host}, Home: "/home"}, model.Report{}).NPM
				if tc.want && (len(got) != 1 || got[root] != root+"/bin/npm") || !tc.want && len(got) != 0 {
					t.Fatalf("npm managers: %v", got)
				}
			})
		}
	}
}
