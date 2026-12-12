package apply

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/Feng6611/beaver/internal/model"
	messages "github.com/Feng6611/beaver/internal/report"
)

var recordID = regexp.MustCompile(`^[a-f0-9]{32}$`)

func (e Engine) state() string {
	return filepath.Join(e.Home, "Library", "Application Support", "beaver")
}

// MigrateState moves the legacy directory atomically without replacing an existing one.
func (e Engine) MigrateState() error {
	old := filepath.Join(e.Home, "Library", "Application Support", "muster")
	if _, err := e.FS.Lstat(e.state()); err == nil {
		return nil
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	info, err := e.FS.Lstat(old)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if !info.IsDir() || info.Mode()&fs.ModeSymlink != 0 {
		return fs.ErrPermission
	}
	if err = e.checkPath(old, true, false); err != nil {
		return err
	}
	err = e.FS.Move(old, e.state())
	if errors.Is(err, fs.ErrExist) {
		return nil
	}
	return err
}

func (e Engine) historyPath() string { return filepath.Join(e.state(), "history.jsonl") }

func (e Engine) readState() string {
	if _, err := e.FS.Lstat(e.state()); errors.Is(err, fs.ErrNotExist) {
		old := filepath.Join(e.Home, "Library", "Application Support", "muster")
		if _, oldErr := e.FS.Lstat(old); oldErr == nil {
			return old
		}
	}
	return e.state()
}

func (e Engine) History() ([]model.HistoryEntry, error) {
	historyPath := filepath.Join(e.readState(), "history.jsonl")
	if err := e.checkPath(historyPath, false, false); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	body, err := e.FS.ReadFile(historyPath)
	records := []model.HistoryEntry{}
	if errors.Is(err, fs.ErrNotExist) {
		return records, nil
	}
	if err != nil {
		return nil, err
	}
	index := map[string]int{}
	for i, line := range bytes.Split(bytes.TrimSuffix(body, []byte("\n")), []byte("\n")) {
		if len(body) == 0 {
			break
		}
		var record model.HistoryEntry
		if json.Unmarshal(line, &record) != nil || record.Schema != 1 || !recordID.MatchString(record.ID) {
			return nil, fmt.Errorf(messages.HistoryInvalid, i+1)
		}
		old := filepath.Join(e.Home, "Library", "Application Support", "muster") + string(filepath.Separator)
		for _, path := range []*string{&record.Undo.BackupPath, &record.Undo.TrashPath} {
			if strings.HasPrefix(*path, old) {
				*path = filepath.Join(e.readState(), strings.TrimPrefix(*path, old))
			}
		}
		pos, exists := index[record.ID]
		switch {
		case !exists && record.Status == "pending":
			index[record.ID] = len(records)
			records = append(records, record)
		case exists && records[pos].Status == "pending" && (record.Status == "done" || record.Status == "failed"):
			records[pos] = record
			if record.Status == "done" && record.UndoID != "" {
				original, ok := index[record.UndoID]
				if !ok || records[original].Status != "done" {
					return nil, fmt.Errorf(messages.HistoryInvalid, i+1)
				}
				records[original].Status = "undone"
			}
		default:
			return nil, fmt.Errorf(messages.HistoryInvalid, i+1)
		}
	}
	slices.Reverse(records)
	return records, nil
}

func (e Engine) append(entry model.HistoryEntry) error {
	data, err := json.Marshal(entry)
	if err != nil {
		return err
	}
	return e.FS.Append(e.historyPath(), append(data, '\n'))
}
