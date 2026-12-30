package workflow

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/Feng6611/beaver/internal/model"
	"github.com/Feng6611/beaver/internal/report"
	"github.com/Feng6611/beaver/internal/update"
)

// A successful manager exit is durable history, even if the subsequent
// read-only check times out. Never retry a write to resolve that uncertainty.
var errUnverified = errors.New("Manager completed. Could not verify the installed state. Inspect it before retrying.")

func (s Service) verifyUnit(a model.Action, latest string) error {
	removing := a.Action == "uninstall-unit"
	switch filepath.Base(a.Argv[0]) {
	case "npm":
		root := a.Path
		if removing {
			if _, err := s.Config.FS.Stat(root); errors.Is(err, fs.ErrNotExist) {
				return nil
			}
			return errUnverified
		}
		data, err := s.Config.FS.ReadFile(filepath.Join(root, "package.json"))
		var pkg struct{ Name, Version string }
		i := strings.LastIndexByte(a.Argv[5], '@')
		if err != nil || i <= 0 || json.Unmarshal(data, &pkg) != nil || pkg.Name != a.Argv[5][:i] || pkg.Version != a.Argv[5][i+1:] {
			return errUnverified
		}
		// A new version, or an older undo record, can bring a script that the
		// plan could not know about.
		if update.NpmInstallScripts(s.Config.FS, root) {
			return fmt.Errorf("%w "+report.NpmScriptsSkipped, errUnverified, report.ActionCommand(a.Argv))
		}
	case "brew":
		r := s.Config.Runner.Run(a.Argv[0], "info", "--json=v2", a.Argv[2], a.Argv[3])
		var data struct {
			Formulae []struct {
				Name      string
				Installed []struct{ Version string }
			}
			Casks []struct {
				Token     string
				Installed json.RawMessage
			}
		}
		if r.Err != nil || r.TimedOut || json.Unmarshal([]byte(r.Stdout), &data) != nil {
			return errUnverified
		}
		if a.Argv[2] == "--formula" {
			if len(data.Formulae) != 1 || data.Formulae[0].Name != a.Argv[3] || data.Formulae[0].Installed == nil {
				return errUnverified
			}
			kegs := data.Formulae[0].Installed
			if removing && len(kegs) == 0 {
				return nil
			}
			for _, keg := range kegs {
				if !removing && keg.Version != "" && (latest == "" || keg.Version == latest) {
					return nil
				}
			}
			return errUnverified
		}
		if len(data.Casks) != 1 || data.Casks[0].Token != a.Argv[3] {
			return errUnverified
		}
		raw := data.Casks[0].Installed
		if removing && string(raw) == "null" {
			return nil
		}
		var version string
		if removing || json.Unmarshal(raw, &version) != nil || version == "" || latest != "" && version != latest {
			return errUnverified
		}
	default:
		return errUnverified
	}
	return nil
}
