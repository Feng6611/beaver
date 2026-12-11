package apply

import (
	"errors"
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/Feng6611/muster/internal/model"
)

func (e Engine) cacheDir() string {
	return filepath.Join(e.Home, "Library", "Caches", "muster")
}

func (e Engine) ReadUpdateCache() ([]byte, error) {
	path := filepath.Join(e.cacheDir(), "outdated.json")
	if err := e.checkPath(path, false, false); err != nil {
		return nil, err
	}
	return e.FS.ReadFile(path)
}

// Cache maintenance is a read-command side effect with its own lock and fixed
// paths. It carries no user installation state and has no undo record.
func (e Engine) applyCache(a model.Action) (model.HistoryEntry, error) {
	dir := e.cacheDir()
	if len(a.Argv) != 0 || a.Path != filepath.Join(dir, "outdated.json") {
		return model.HistoryEntry{}, fmtRejected(a.Action)
	}
	if err := e.checkPath(dir, true, true); err != nil {
		return model.HistoryEntry{}, err
	}
	unlock, err := e.FS.Lock(filepath.Join(dir, ".lock"))
	if err != nil {
		return model.HistoryEntry{}, err
	}
	defer unlock()
	before, err := e.ReadUpdateCache()
	switch {
	case errors.Is(err, fs.ErrNotExist) && a.Evidence == "":
		return model.HistoryEntry{}, e.FS.Create(a.Path, a.Data, 0600)
	case err != nil:
		return model.HistoryEntry{}, err
	case string(before) != a.Evidence:
		return model.HistoryEntry{}, ErrChanged
	default:
		return model.HistoryEntry{}, e.FS.Replace(a.Path, before, a.Data, 0600)
	}
}

func (e Engine) CheckManagerCache(manager string) error {
	if manager != "homebrew" && manager != "npm" {
		return fmtRejected(manager)
	}
	err := e.checkPath(filepath.Join(e.cacheDir(), manager), true, false)
	if errors.Is(err, fs.ErrNotExist) && !strings.ContainsAny(e.Home, "\r\n") {
		return nil
	}
	return err
}
