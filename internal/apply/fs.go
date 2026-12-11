package apply

import (
	"bytes"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"

	"github.com/Feng6611/muster/internal/scan"
)

// FS owns mutation primitives. Apply checks the destination of every write.
type FS interface {
	scan.FS
	Lstat(string) (fs.FileInfo, error)
	Mkdir(string, fs.FileMode) error
	Lock(string) (unlock func(), err error)
	Append(string, []byte) error
	Create(string, []byte, fs.FileMode) error
	Replace(string, []byte, []byte, fs.FileMode) error
	Move(string, string) error
}

type OSFS struct{ scan.OSFS }

func (OSFS) Lstat(p string) (fs.FileInfo, error)    { return os.Lstat(p) }
func (OSFS) Mkdir(p string, mode fs.FileMode) error { return os.Mkdir(p, mode) }

func openLocal(path string, flags int, mode uint32) (*os.File, error) {
	fd, err := syscall.Open(path, flags|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, mode)
	if err != nil {
		return nil, err
	}
	f := os.NewFile(uintptr(fd), path)
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Sys().(*syscall.Stat_t).Nlink != 1 {
		f.Close()
		return nil, fs.ErrPermission
	}
	return f, nil
}

func (OSFS) Lock(path string) (func(), error) {
	f, err := openLocal(path, syscall.O_RDWR|syscall.O_CREAT, 0600)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		f.Close()
		return nil, err
	}
	return func() { f.Close() }, nil
}

func (OSFS) Append(path string, data []byte) error {
	f, err := openLocal(path, syscall.O_WRONLY|syscall.O_CREAT|syscall.O_APPEND, 0600)
	if err != nil {
		return err
	}
	defer f.Close()
	if err := f.Sync(); err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		return err
	}
	return errors.Join(f.Sync(), syncDir(filepath.Dir(path)))
}

func (OSFS) Create(path string, data []byte, mode fs.FileMode) error {
	f, err := openLocal(path, syscall.O_WRONLY|syscall.O_CREAT|syscall.O_EXCL, uint32(mode.Perm()))
	if err != nil {
		return err
	}
	defer f.Close()
	if _, err := f.Write(data); err != nil {
		return err
	}
	return errors.Join(f.Sync(), syncDir(filepath.Dir(path)))
}

func syncDir(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return f.Sync()
}

func (OSFS) Replace(path string, expected, data []byte, mode fs.FileMode) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".muster-*")
	if err != nil {
		return err
	}
	var moved bool
	defer func() {
		if !moved {
			_ = os.Remove(tmp.Name())
		}
	}()
	_, writeErr := tmp.Write(data)
	if err := errors.Join(writeErr, tmp.Chmod(mode.Perm()), tmp.Sync(), tmp.Close()); err != nil {
		return err
	}
	f, err := openLocal(path, syscall.O_RDONLY, 0)
	if err != nil {
		return err
	}
	current, err := io.ReadAll(io.LimitReader(f, int64(len(expected))+1))
	original, statErr := f.Stat()
	f.Close()
	if err != nil {
		return err
	}
	latest, latestErr := os.Lstat(path)
	if statErr != nil || latestErr != nil || !os.SameFile(original, latest) ||
		!latest.ModTime().Equal(original.ModTime()) || latest.Size() != original.Size() || !bytes.Equal(current, expected) {
		return fs.ErrExist
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		return err
	}
	moved = true
	return nil
}
