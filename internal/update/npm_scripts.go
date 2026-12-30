package update

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/Feng6611/beaver/internal/model"
	messages "github.com/Feng6611/beaver/internal/report"
	"github.com/Feng6611/beaver/internal/scan"
)

// NpmInstallScripts reports whether the installed package runs code during
// installation. Beaver disables those scripts, so such a package could be left
// without its native binary while its version looks correct.
func NpmInstallScripts(fs scan.FS, root string) bool {
	data, err := fs.ReadFile(filepath.Join(root, "package.json"))
	var pkg struct{ Scripts map[string]string }
	if err != nil || json.Unmarshal(data, &pkg) != nil {
		return false
	}
	for _, name := range []string{"preinstall", "install", "postinstall"} {
		if pkg.Scripts[name] != "" {
			return true
		}
	}
	// npm builds a package with binding.gyp even when it declares no script.
	_, err = fs.Stat(filepath.Join(root, "binding.gyp"))
	return err == nil
}

// npmCommand is the install command for the user to run. Plain npm is only
// correct when the first npm on PATH serves the same prefix.
func npmCommand(r model.Report, m model.Managers, prefix, spec string) string {
	argv := []string{m.NPM[prefix], "--prefix", prefix, "install", "-g", spec}
	for _, t := range r.Tools {
		for _, c := range t.Copies {
			if t.Name == "npm" && c.ID != "" && c.ID == t.ActiveCopyID && c.Path == m.NPM[prefix] {
				argv = []string{"npm", "install", "-g", spec}
			}
		}
	}
	return messages.ActionCommand(argv)
}

// GuardNpmUndo withdraws the automatic undo of a removal when reinstalling
// without install scripts could leave the package broken.
func GuardNpmUndo(fs scan.FS, r model.Report, m model.Managers, a model.Action) model.Action {
	if len(a.Argv) != 6 || filepath.Base(a.Argv[0]) != "npm" || !NpmInstallScripts(fs, a.Path) {
		return a
	}
	spec := a.Undo.Argv[5]
	a.Undo, a.Reversible = model.Undo{}, false
	a.Reasons = append(append([]string{}, a.Reasons...), fmt.Sprintf(messages.NpmScriptUndo, npmCommand(r, m, a.Argv[2], spec)))
	return a
}

func npmScriptBlock(fs scan.FS, r model.Report, m model.Managers, u model.Update) string {
	if u.Kind != "npm-global" || m.NPM[u.Scope] == "" || !strings.HasPrefix(u.Path, u.Scope+"/") || !NpmInstallScripts(fs, u.Path) {
		return ""
	}
	return fmt.Sprintf(messages.NpmScriptUpdate, npmCommand(r, m, u.Scope, u.Name+"@latest"))
}
