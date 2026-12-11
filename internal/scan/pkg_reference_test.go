package scan

import (
	"path/filepath"
	"testing"

	"github.com/Feng6611/muster/internal/model"
	"github.com/Feng6611/muster/internal/run"
)

type referenceFixtureFS struct{ FS }

func (f referenceFixtureFS) EvalSymlinks(path string) (string, error) {
	if path == "/aliases/python" {
		return frameworkPython, nil
	}
	return f.FS.EvalSymlinks(path)
}

const (
	editorSettings  = "/home/Library/Application Support/Code/User/settings.json"
	frameworkPython = "/Library/Frameworks/Python.framework/Versions/3.10/bin/python3"
)

type referenceFixtureRunner struct{ run.Runner }

func (r referenceFixtureRunner) Run(name string, args ...string) run.Result {
	if name == "pkgutil" && args[0] == "--file-info" && args[1] == "/usr/local/bin/foreign" {
		return run.Result{Stdout: "pkgid: org.nodejs.node.pkg\npkg-version: v20.5.1"}
	}
	return r.Runner.Run(name, args...)
}

func TestEditorReferenceFollowsPythonSymlink(t *testing.T) {
	cfg, runner := fixture(t)
	root, err := filepath.Abs("../../testdata/references")
	if err != nil {
		t.Fatal(err)
	}
	cfg.FS = referenceSettingsFS{referenceFixtureFS{cfg.FS}, mappedFS{root: root}}
	r := Scan(cfg)
	want := map[string]bool{"/usr/local/bin/python3": false, frameworkPython: false}
	for _, tool := range r.Tools {
		for _, copy := range tool.Copies {
			for _, ref := range copy.References {
				if ref.Location != editorSettings {
					continue
				}
				if _, ok := want[copy.Path]; !ok || copy.UnitID != "python-framework:"+filepath.Dir(filepath.Dir(frameworkPython)) {
					t.Errorf("unexpected editor reference on %s (%s)", copy.Path, copy.UnitID)
					continue
				}
				want[copy.Path] = true
			}
		}
	}
	for path, found := range want {
		if !found {
			t.Errorf("no editor reference on %s", path)
		}
	}

	// When the reference uses an alias outside PATH, the observed real path
	// still receives the reference.
	s := Scanner{Config: cfg, configs: map[string]string{editorSettings: `{"python.defaultInterpreterPath":"/aliases/python"}`}}
	copy := model.Copy{Path: frameworkPython, RealPath: frameworkPython}
	s.references(&copy)
	if len(copy.References) != 1 {
		t.Errorf("unscanned alias references = %+v", copy.References)
	}

	s.Runner = referenceFixtureRunner{runner}
	s.pkgReceipts = map[string]map[string]string{}
	if got := s.pkgReceipt("/usr/local/bin/foreign")["pkgid"]; got != "" {
		t.Errorf("unlisted executable claims receipt %q", got)
	}
}

type referenceSettingsFS struct {
	referenceFixtureFS
	settings FS
}

func (f referenceSettingsFS) ReadFile(path string) ([]byte, error) {
	if path == editorSettings {
		return f.settings.ReadFile("/settings.json")
	}
	return f.referenceFixtureFS.ReadFile(path)
}
