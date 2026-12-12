package apply

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"reflect"
	"slices"
	"strings"

	"github.com/Feng6611/beaver/internal/model"
	messages "github.com/Feng6611/beaver/internal/report"
	"github.com/Feng6611/beaver/internal/rules"
)

func (e Engine) checkUndo(a model.Action) error {
	records, err := e.History()
	if err != nil {
		return err
	}
	for _, record := range records {
		if record.ID == a.UndoID && record.Status == "done" &&
			record.Undo.Action == a.Action && record.UnitID == a.UnitID &&
			record.Before == a.Before && record.Before.Path == a.Path &&
			slices.Equal(a.Argv, record.Undo.Argv) &&
			(a.Action == "restore-unit" || reflect.DeepEqual(a.Undo, record.Undo)) {
			return nil
		}
	}
	return errors.New(messages.TODO_UndoUnavailable)
}

// UndoEvidence inspects the recorded paths before confirmation and again under
// the execution lock. Reinstall checks both the inventory and physical root.
func (e Engine) UndoEvidence(record model.HistoryEntry, r model.Report, m Managers) (string, error) {
	path := record.Before.Path
	conflict := func() (string, error) { return "", fmt.Errorf(messages.UndoConflict, path) }
	switch record.Undo.Action {
	case "restore-unit":
		if r.ScanStatus == "partial" || !Allowed(record.Undo.Action, record.Undo.Argv, m) ||
			slices.ContainsFunc(r.Units, func(u model.InstallUnit) bool { return u.ID == record.UnitID }) {
			return conflict()
		}
		argv := record.Undo.Argv
		var roots []string
		switch filepath.Base(argv[0]) {
		case "brew":
			prefix := filepath.Dir(filepath.Dir(argv[0]))
			dir := "Cellar"
			if argv[2] == "--cask" {
				dir = "Caskroom"
			}
			roots = []string{path, filepath.Join(prefix, dir, argv[3])}
		case "npm":
			pkg := argv[5][:strings.LastIndexByte(argv[5], '@')]
			expected := filepath.Join(argv[2], "lib", "node_modules", pkg)
			if path != expected {
				return conflict()
			}
			roots = []string{expected}
		}
		for _, root := range roots {
			if !filepath.IsAbs(root) || filepath.Clean(root) != root ||
				root == "/" || root == e.Home {
				return conflict()
			}
			if _, err := e.FS.Lstat(root); !errors.Is(err, fs.ErrNotExist) {
				return conflict()
			}
		}
		return path, nil
	case "restore-rc":
		backup := filepath.Join(e.state(), "backups", record.ID, filepath.Base(path))
		if record.Undo.BackupPath != backup || e.rcPath(path) != nil ||
			e.checkPath(backup, false, false) != nil || rules.RCPath(record.Undo.Original, e.Home) == "" ||
			!strings.HasSuffix(record.Undo.Marker, " :: "+record.Undo.Original) ||
			!(strings.HasPrefix(record.Undo.Marker, "# muster: disabled "+record.Time+" ") ||
				strings.HasPrefix(record.Undo.Marker, "# beaver: disabled "+record.Time+" ")) ||
			strings.ContainsAny(record.Undo.Marker, "\r\n") {
			return conflict()
		}
		current, err := e.FS.ReadFile(path)
		if err != nil {
			return "", err
		}
		if _, err := restoreLine(current, record.Undo); err != nil {
			return conflict()
		}
		return rules.Digest(current), nil
	case "restore-trash":
		src := record.Undo.TrashPath
		if !e.validTrashOriginal(path) || filepath.Dir(src) != filepath.Join(e.Home, ".Trash") ||
			!strings.HasPrefix(filepath.Base(src), filepath.Base(path)+" ") || (path != filepath.Join(e.Home, ".claude") && e.LinkIdentity(src) == "") {
			return conflict()
		}
		if _, err := e.FS.Lstat(path); !errors.Is(err, fs.ErrNotExist) {
			return conflict()
		}
		identity := e.trashIdentity(src)
		if identity == "" || identity != record.Undo.Identity {
			return conflict()
		}
		return identity, nil
	}
	return "", errors.New(messages.TODO_UndoUnavailable)
}
