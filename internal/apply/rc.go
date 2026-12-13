package apply

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"

	"github.com/Feng6611/beaver/internal/model"
	messages "github.com/Feng6611/beaver/internal/report"
	"github.com/Feng6611/beaver/internal/rules"
	"github.com/Feng6611/beaver/internal/run"
	"github.com/Feng6611/beaver/internal/scan"
)

func (e Engine) rcPath(path string) error {
	if filepath.Dir(path) != e.Home || !slices.Contains([]string{".zshenv", ".zprofile", ".zshrc", ".zlogin"}, filepath.Base(path)) {
		return fmt.Errorf(messages.StateUnsafe, path)
	}
	return e.checkPath(path, false, false)
}

type shellState struct {
	dirs       map[string]bool
	resolution string
	trace      string
}

func (e Engine) probe(names []string) (shellState, error) {
	if e.Reader == nil {
		return shellState{}, errors.New(messages.RCUnverified)
	}
	args := []string{"-xlic", run.VerifyTraceScript, "muster"}
	for _, name := range names {
		if !run.VerificationName(name) {
			return shellState{}, errors.New(messages.RCUnverified)
		}
		args = append(args, name)
	}
	r := e.Reader.Run("zsh", args...)
	if r.Err != nil || r.TimedOut {
		return shellState{}, errors.New(messages.RCUnverified)
	}
	const end = "__MUSTER_RESOLUTION_END__"
	_, body, ok := strings.Cut(r.Stdout, run.TracePathMarker)
	path, rest, newline := strings.Cut(body, "\n")
	resolution, _, ended := strings.Cut(rest, end+"\n")
	if !ok || !newline || !ended || strings.Count(resolution, "__MUSTER_RESOLUTION__=") != len(names) {
		return shellState{}, errors.New(messages.RCUnverified)
	}
	state := shellState{dirs: map[string]bool{}, resolution: resolution, trace: r.Stderr}
	for _, dir := range strings.Split(path, ":") {
		info, err := e.FS.Stat(dir)
		if err == nil && info.IsDir() {
			state.dirs[dir] = true
		}
	}
	return state, nil
}

func (e Engine) rcEdit(a model.Action, entry *model.HistoryEntry) (func() error, error) {
	if err := e.rcPath(a.Path); err != nil {
		return nil, err
	}
	body, err := e.FS.ReadFile(a.Path)
	if err != nil {
		return nil, err
	}
	lines := strings.Split(string(body), "\n")
	if a.Edit.Line < 1 || a.Edit.Line > len(lines) || lines[a.Edit.Line-1] != a.Edit.Text ||
		a.Edit.Digest != rules.Digest(body) || rules.RCPath(a.Edit.Text, e.Home) != a.Edit.Directory ||
		!slices.Contains([]string{"path-missing-dir", "path-not-a-dir", "path-duplicate", "removed-unit"}, a.Edit.Reason) {
		return nil, ErrChanged
	}
	info, err := e.FS.Lstat(a.Path)
	if err != nil {
		return nil, err
	}
	if info.Mode()&(fs.ModeSetuid|fs.ModeSetgid|fs.ModeSticky) != 0 {
		return nil, ErrChanged
	}
	marker := fmt.Sprintf(messages.RCMarker, entry.Time, a.Edit.Reason, a.Edit.Text)
	lines[a.Edit.Line-1] = marker
	edited := []byte(strings.Join(lines, "\n"))
	backup := filepath.Join(e.state(), "backups", entry.ID, filepath.Base(a.Path))
	entry.Undo = model.Undo{Action: "restore-rc", BackupPath: backup, Original: a.Edit.Text, Marker: marker, EditedHash: rules.Digest(edited), Identity: rules.Digest(body)}
	return func() error {
		before, err := e.probe(a.ActiveNames)
		if err != nil || !scan.TraceHasPathExport(before.trace, a.Path, a.Edit.Line, a.Edit.Directory, a.Edit.Earlier) {
			return errors.New(messages.RCUnverified)
		}
		if err := e.checkPath(filepath.Dir(backup), true, true); err != nil {
			return err
		}
		if err := e.FS.Create(backup, body, info.Mode().Perm()); err != nil {
			return err
		}
		if err := e.rcPath(a.Path); err != nil {
			return err
		}
		if err := e.FS.Replace(a.Path, body, edited, info.Mode()); err != nil {
			return err
		}
		after, probeErr := e.probe(a.ActiveNames)
		verified := probeErr == nil && before.resolution == after.resolution
		for dir := range before.dirs {
			verified = verified && after.dirs[dir]
		}
		if verified {
			return nil
		}
		if err := e.rcPath(a.Path); err != nil {
			entry.RollbackFailed = true
			return fmt.Errorf(messages.RCRollbackFailed, backup, err)
		}
		if err := e.FS.Replace(a.Path, edited, body, info.Mode()); err != nil {
			entry.RollbackFailed = true
			return fmt.Errorf(messages.RCRollbackFailed, backup, err)
		}
		entry.RolledBack = true
		return errors.New(messages.RCRolledBack)
	}, nil
}

func (e Engine) rcRestore(a model.Action, entry *model.HistoryEntry) (func() error, error) {
	if err := e.rcPath(a.Path); err != nil {
		return nil, err
	}
	if err := e.checkPath(a.Undo.BackupPath, false, false); err != nil {
		return nil, err
	}
	current, err := e.FS.ReadFile(a.Path)
	if err != nil || rules.Digest(current) != a.Evidence {
		return nil, ErrChanged
	}
	original, err := e.FS.ReadFile(a.Undo.BackupPath)
	if err != nil || rules.Digest(original) != a.Undo.Identity {
		return nil, ErrChanged
	}
	var restored []byte
	if a.Evidence == a.Undo.EditedHash {
		restored = original
	} else {
		restored, err = restoreLine(current, a.Undo)
		if err != nil {
			return nil, err
		}
	}
	info, err := e.FS.Lstat(a.Path)
	if err != nil || info.Mode()&(fs.ModeSetuid|fs.ModeSetgid|fs.ModeSticky) != 0 {
		return nil, ErrChanged
	}
	return func() error {
		before, err := e.probe(a.ActiveNames)
		if err != nil {
			return err
		}
		if err := e.FS.Replace(a.Path, current, restored, info.Mode()); err != nil {
			return err
		}
		after, err := e.probe(a.ActiveNames)
		valid := err == nil && before.resolution == after.resolution
		for dir := range before.dirs {
			valid = valid && after.dirs[dir]
		}
		if valid {
			return nil
		}
		if err := e.rcPath(a.Path); err != nil {
			entry.RollbackFailed = true
			return fmt.Errorf(messages.RCRollbackFailed, a.Undo.BackupPath, err)
		}
		if err := e.FS.Replace(a.Path, restored, current, info.Mode()); err != nil {
			entry.RollbackFailed = true
			return fmt.Errorf(messages.RCRollbackFailed, a.Undo.BackupPath, err)
		}
		entry.RolledBack = true
		return errors.New(messages.RCRolledBack)
	}, nil
}

func restoreLine(current []byte, undo model.Undo) ([]byte, error) {
	lines := bytes.Split(current, []byte("\n"))
	found := -1
	for i, line := range lines {
		if string(line) == undo.Marker {
			if found >= 0 {
				return nil, ErrChanged
			}
			found = i
		}
	}
	if found < 0 {
		return nil, ErrChanged
	}
	lines[found] = []byte(undo.Original)
	return bytes.Join(lines, []byte("\n")), nil
}
