//go:build darwin

package workflow

import (
	"os"
	"syscall"
	"time"
)

// FileLastUsed returns the access time (atime) of a binary or bundle executable on macOS.
// This is strictly read-only (stat only, never executes the file).
func FileLastUsed(path string) time.Time {
	if path == "" {
		return time.Time{}
	}
	info, err := os.Stat(path)
	if err != nil {
		return time.Time{}
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return time.Time{}
	}
	t := time.Unix(st.Atimespec.Sec, st.Atimespec.Nsec)
	if t.Year() < 2000 || t.After(time.Now().Add(24*time.Hour)) {
		return time.Time{}
	}
	return t
}
