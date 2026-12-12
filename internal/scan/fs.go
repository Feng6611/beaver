package scan

import (
	"io"
	"os"
	"path/filepath"
)

type FS interface {
	ReadFile(string) ([]byte, error)
	ReadHead(string, int) ([]byte, error)
	ReadDir(string) ([]os.DirEntry, error)
	Stat(string) (os.FileInfo, error)
	EvalSymlinks(string) (string, error)
	Glob(string) ([]string, error)
}
type OSFS struct{}

func (OSFS) Readlink(p string) (string, error)       { return os.Readlink(p) }
func (OSFS) ReadFile(p string) ([]byte, error)       { return os.ReadFile(p) }
func (OSFS) ReadDir(p string) ([]os.DirEntry, error) { return os.ReadDir(p) }
func (OSFS) Stat(p string) (os.FileInfo, error)      { return os.Stat(p) }
func (OSFS) EvalSymlinks(p string) (string, error)   { return filepath.EvalSymlinks(p) }
func (OSFS) Glob(p string) ([]string, error)         { return filepath.Glob(p) }

func (OSFS) ReadHead(p string, n int) ([]byte, error) {
	f, e := os.Open(p)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	return io.ReadAll(io.LimitReader(f, int64(n)))
}
