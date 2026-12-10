package scan

import (
	"encoding/json"
	"os"
	"strings"
	"sync"
	"testing"
)

type deniedFS struct {
	mu sync.Mutex
	FS
	denied    map[string]bool
	attempted map[string]bool
}

func (f *deniedFS) ReadDir(p string) ([]os.DirEntry, error) {
	f.mu.Lock()
	f.attempted[p] = true
	f.mu.Unlock()
	if f.denied[p] {
		return nil, &os.PathError{Op: "readdir", Path: p, Err: os.ErrPermission}
	}
	return f.FS.ReadDir(p)
}
func (f *deniedFS) ReadFile(p string) ([]byte, error) {
	if f.denied[p] {
		return nil, &os.PathError{Op: "read", Path: p, Err: os.ErrPermission}
	}
	return f.FS.ReadFile(p)
}
func TestPermissionDenialIsCoverageNotPartial(t *testing.T) {
	cfg, r := fixture(t)
	b, e := os.ReadFile("../../testdata/privacy/denied.json")
	if e != nil {
		t.Fatal(e)
	}
	var paths []string
	if e = json.Unmarshal(b, &paths); e != nil {
		t.Fatal(e)
	}
	f := &deniedFS{FS: cfg.FS, denied: map[string]bool{}, attempted: map[string]bool{}}
	for _, p := range paths {
		f.denied[p] = true
	}
	cfg.FS = f
	cfg.Why = "node"
	got := Scan(cfg)
	if got.ScanStatus != "complete" || len(got.SkippedSources) != 0 {
		t.Fatal(got.SkippedSources)
	}
	found := 0
	for _, v := range got.ReferencesNotChecked {
		if strings.HasPrefix(v, "permission denied:") {
			found++
			if !strings.Contains(v, "4 filesystem") {
				t.Fatal(v)
			}
		}
	}
	if found != 1 {
		t.Fatal(got.ReferencesNotChecked)
	}
	for _, p := range got.ReferencesChecked {
		if f.denied[p] {
			t.Fatalf("denied path marked checked: %s", p)
		}
	}
	for _, p := range []string{"/home/Library/Application Support/AddressBook", "/home/Library/Application Support/FaceTime"} {
		if f.attempted[p] {
			t.Fatal("private system directory opened", p)
		}
	}
	r.timeout = true
	got = Scan(cfg)
	if got.ScanStatus != "partial" {
		t.Fatal("external timeout must remain partial")
	}
}
