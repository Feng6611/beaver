package apply

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/Feng6611/beaver/internal/model"
	messages "github.com/Feng6611/beaver/internal/report"
)

func (e Engine) PathIdentity(path string) string {
	if err := e.checkPath(path, true, false); err != nil {
		return ""
	}
	info, err := e.FS.Lstat(path)
	if err != nil {
		return ""
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return ""
	}
	return fmt.Sprintf("%d:%d", stat.Dev, stat.Ino)
}

// LinkIdentity identifies the link itself, not its (possibly missing) target.
func (e Engine) LinkIdentity(path string) string {
	if !filepath.IsAbs(path) || filepath.Clean(path) != path || path == "/" {
		return ""
	}
	info, err := e.FS.Lstat(path)
	if err != nil || info.Mode()&fs.ModeSymlink == 0 {
		return ""
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return ""
	}
	return fmt.Sprintf("%d:%d", stat.Dev, stat.Ino)
}
func (e Engine) trashIdentity(path string) string {
	if id := e.LinkIdentity(path); id != "" {
		return id
	}
	return e.PathIdentity(path)
}
func (e Engine) validTrashOriginal(path string) bool {
	return path == filepath.Join(e.Home, ".claude") || filepath.IsAbs(path) && filepath.Clean(path) == path && path != "/" && !strings.HasPrefix(path, filepath.Join(e.Home, ".Trash")+"/")
}

func (e Engine) trash(a model.Action, entry *model.HistoryEntry) (func() error, error) {
	if !e.validTrashOriginal(a.Path) || (a.Path != filepath.Join(e.Home, ".claude") && e.LinkIdentity(a.Path) == "") {
		return nil, fmt.Errorf(messages.StateUnsafe, a.Path)
	}
	if a.Path != filepath.Join(e.Home, ".claude") {
		if _, err := e.FS.Stat(a.Path); !errors.Is(err, fs.ErrNotExist) {
			return nil, ErrChanged
		}
	}
	if a.Evidence == "" || e.trashIdentity(a.Path) != a.Evidence {
		return nil, ErrChanged
	}
	root := filepath.Join(e.Home, ".Trash")
	stamp, _ := time.Parse(time.RFC3339Nano, entry.Time)
	trashPath := filepath.Join(root, filepath.Base(a.Path)+" "+stamp.Format("20060102T150405.000000000Z"))
	entry.Undo = model.Undo{Action: "restore-trash", TrashPath: trashPath, Identity: a.Evidence}
	return func() error {
		if err := e.checkPath(root, true, true); err != nil {
			return err
		}
		if e.trashIdentity(a.Path) != a.Evidence {
			return ErrChanged
		}
		if a.Path != filepath.Join(e.Home, ".claude") {
			if _, err := e.FS.Stat(a.Path); !errors.Is(err, fs.ErrNotExist) {
				return ErrChanged
			}
		}
		return e.FS.Move(a.Path, trashPath)
	}, nil
}

func (e Engine) trashRestore(a model.Action) (func() error, error) {
	src := a.Undo.TrashPath
	if !e.validTrashOriginal(a.Path) || filepath.Dir(src) != filepath.Join(e.Home, ".Trash") || !strings.HasPrefix(filepath.Base(src), filepath.Base(a.Path)+" ") || (a.Path != filepath.Join(e.Home, ".claude") && e.LinkIdentity(src) == "") {
		return nil, fmt.Errorf(messages.StateUnsafe, src)
	}
	if a.Undo.Identity == "" || e.trashIdentity(src) != a.Undo.Identity {
		return nil, ErrChanged
	}
	if _, err := e.FS.Lstat(a.Path); !errors.Is(err, fs.ErrNotExist) {
		if err == nil {
			err = fs.ErrExist
		}
		return nil, err
	}
	return func() error {
		if e.trashIdentity(src) != a.Undo.Identity {
			return ErrChanged
		}
		return e.FS.Move(src, a.Path)
	}, nil
}
