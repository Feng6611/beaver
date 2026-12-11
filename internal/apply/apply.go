// Package apply owns confirmed mutations and their durable journal.
package apply

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/Feng6611/muster/internal/model"
	messages "github.com/Feng6611/muster/internal/report"
	"github.com/Feng6611/muster/internal/run"
)

var ErrChanged = errors.New(messages.TODO_Revalidate)

type Refresh func(model.Action) (model.Action, Managers, error)

type Engine struct {
	Home   string
	FS     FS
	Writer Writer
	Reader run.Runner
	Now    func() time.Time
}

func New(home string) Engine {
	return Engine{Home: home, FS: OSFS{}, Writer: osWriter{}, Reader: run.OS{}}
}

func (e Engine) now() time.Time {
	if e.Now != nil {
		return e.Now().UTC()
	}
	return time.Now().UTC()
}

// Apply serializes changes across muster processes, then regenerates the
// approved action under the lock. No manager is invoked before pending is durable.
func (e Engine) Apply(action model.Action, commandLine []string, refresh Refresh) (model.HistoryEntry, error) {
	if action.Action == "cache-outdated" {
		return e.applyCache(action)
	}
	if refresh == nil || !slices.Contains([]string{
		"uninstall-unit", "upgrade-unit", "restore-unit",
		"rc-disable-line", "restore-rc", "trash-path", "restore-trash",
	}, action.Action) {
		return model.HistoryEntry{}, fmtRejected(action.Action)
	}
	if err := e.checkPath(e.state(), true, true); err != nil {
		return model.HistoryEntry{}, err
	}
	unlock, err := e.FS.Lock(filepath.Join(e.state(), ".lock"))
	if err != nil {
		return model.HistoryEntry{}, err
	}
	defer unlock()
	records, err := e.History()
	if err != nil {
		return model.HistoryEntry{}, err
	}
	for _, record := range records {
		if record.Status == "pending" && (record.UnitID == action.UnitID || record.Before.Path != "" && record.Before.Path == action.Before.Path) {
			return model.HistoryEntry{}, fmt.Errorf(messages.TODO_PendingHistory, record.ID, record.Action)
		}
	}
	current, managers, err := refresh(action)
	if err != nil {
		return model.HistoryEntry{}, err
	}
	if !reflect.DeepEqual(action, current) {
		return model.HistoryEntry{}, fmt.Errorf("%w %s", ErrChanged, action.UnitID)
	}
	var rawID [16]byte
	if _, err := rand.Read(rawID[:]); err != nil {
		return model.HistoryEntry{}, err
	}
	entry := model.HistoryEntry{
		Schema: 1, ID: hex.EncodeToString(rawID[:]), Time: e.now().Format(time.RFC3339Nano),
		CommandLine: commandLine, Action: action.Action, UnitID: action.UnitID,
		Argv: action.Argv, Before: action.Before, Undo: action.Undo, Status: "pending", UndoID: action.UndoID,
	}
	if action.UndoID != "" || strings.HasPrefix(action.Action, "restore-") {
		if err := e.checkUndo(action); err != nil {
			return model.HistoryEntry{}, err
		}
	}
	perform, err := e.prepare(action, managers, &entry)
	if err != nil {
		return model.HistoryEntry{}, err
	}
	if action.UndoID != "" {
		entry.Undo = model.Undo{}
	}
	if err := e.append(entry); err != nil {
		return entry, err
	}
	entry.Status = "done"
	if err = perform(); err != nil {
		entry.Status = "failed"
		if entry.OutputTail == "" {
			entry.OutputTail = outputTail(err.Error())
		}
	}
	return entry, errors.Join(err, e.append(entry))
}

func (e Engine) prepare(action model.Action, managers Managers, entry *model.HistoryEntry) (func() error, error) {
	switch action.Action {
	case "rc-disable-line":
		if len(action.Argv) == 0 {
			return e.rcEdit(action, entry)
		}
	case "restore-rc":
		if len(action.Argv) == 0 {
			return e.rcRestore(action)
		}
	case "restore-trash":
		if len(action.Argv) == 0 {
			return e.trashRestore(action)
		}
	case "trash-path":
		if len(action.Argv) == 0 {
			return e.trash(action, entry)
		}
	case "uninstall-unit", "restore-unit", "upgrade-unit":
		if Allowed(action.Action, action.Argv, managers) {
			manager := filepath.Base(action.Argv[0])
			cacheName := manager
			if manager == "brew" {
				cacheName = "homebrew"
			}
			if manager == "brew" || manager == "npm" {
				if err := e.CheckManagerCache(cacheName); err != nil {
					return nil, err
				}
			}
			return func() error {
				result := e.Writer.WriteCommand(action.Argv)
				entry.OutputTail = outputTail(result.Stdout + "\n" + result.Stderr)
				if result.Err != nil {
					return fmt.Errorf(messages.TODO_ManagerFailed, filepath.Base(action.Argv[0]), result.Err)
				}
				return nil
			}, nil
		}
	}
	return nil, fmtRejected(action.Action)
}

func fmtRejected(action string) error {
	return fmt.Errorf(messages.TODO_WriteRejected, action)
}

func outputTail(output string) string {
	return strings.TrimSpace(output[max(0, len(output)-tailSize):])
}

// checkPath refuses symlinks in every component below HOME. Only callers
// choosing a fixed write location may request directory creation.
func (e Engine) checkPath(path string, directory, create bool) error {
	home := e.Home
	rel, err := filepath.Rel(home, path)
	if err != nil || !filepath.IsAbs(home) || filepath.Clean(home) != home ||
		home == "/" || rel == "." || rel == ".." || strings.HasPrefix(rel, "../") || filepath.Clean(path) != path {
		return fmt.Errorf(messages.TODO_StateUnsafe, path)
	}
	real, err := e.FS.EvalSymlinks(home)
	if err != nil || real != home {
		return fmt.Errorf(messages.TODO_StateUnsafe, home)
	}
	current := home
	parts := strings.Split(rel, string(filepath.Separator))
	for i, part := range parts {
		current = filepath.Join(current, part)
		wantDir := i < len(parts)-1 || directory
		info, err := e.FS.Lstat(current)
		if errors.Is(err, fs.ErrNotExist) && create && wantDir {
			if err = e.FS.Mkdir(current, 0700); err != nil && !errors.Is(err, fs.ErrExist) {
				return err
			}
			info, err = e.FS.Lstat(current)
		}
		if err != nil {
			return err
		}
		if wantDir && !info.IsDir() || !wantDir && !info.Mode().IsRegular() {
			return fmt.Errorf(messages.TODO_StateUnsafe, current)
		}
	}
	return nil
}
