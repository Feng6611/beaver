package update

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Feng6611/beaver/internal/model"
	"github.com/Feng6611/beaver/internal/scan"
)

func TestNpmInstallScripts(t *testing.T) {
	for _, tc := range []struct {
		name, manifest string
		gyp, want      bool
	}{
		{"preinstall", `{"scripts":{"preinstall":"x"}}`, false, true},
		{"install", `{"scripts":{"install":"x"}}`, false, true},
		{"postinstall", `{"scripts":{"postinstall":"x"}}`, false, true},
		{"implicit native build", `{"scripts":{"test":"x"}}`, true, true},
		{"unrelated scripts", `{"scripts":{"test":"x","prepare":"x"}}`, false, false},
		{"no scripts", `{}`, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			files := map[string]string{"package.json": tc.manifest}
			if tc.gyp {
				files["binding.gyp"] = "{}"
			}
			for name, body := range files {
				if err := os.WriteFile(filepath.Join(root, name), []byte(body), 0600); err != nil {
					t.Fatal(err)
				}
			}
			if got := NpmInstallScripts(scan.OSFS{}, root); got != tc.want {
				t.Fatalf("got %t", got)
			}
		})
	}
}

// Another node's npm on PATH would install into the wrong prefix.
func TestNpmCommandTargetsPackagePrefix(t *testing.T) {
	m := model.Managers{NPM: map[string]string{"/a": "/a/bin/npm", "/b": "/b/bin/npm"}}
	r := model.Report{Tools: []model.Tool{{Name: "npm", ActiveCopyID: "npm#1", Copies: []model.Copy{{ID: "npm#1", Path: "/a/bin/npm"}, {ID: "npm#2", Path: "/b/bin/npm"}}}}}
	if got := npmCommand(r, m, "/a", "pkg@latest"); got != "npm install -g pkg@latest" {
		t.Fatal(got)
	}
	if got := npmCommand(r, m, "/b", "pkg@latest"); got != "/b/bin/npm --prefix /b install -g pkg@latest" {
		t.Fatal(got)
	}
}
