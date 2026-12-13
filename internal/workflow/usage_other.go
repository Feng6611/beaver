//go:build !darwin

package workflow

import "time"

func FileLastUsed(path string) time.Time { return time.Time{} }
