package scan

import (
	"github.com/Feng6611/muster/internal/model"
	"strings"
	"testing"
)

func TestLocalReceiptReverseDependencies(t *testing.T) {
	cfg, r := fixture(t)
	cfg.Why = "python3"
	got := Scan(cfg)
	found := false
	for _, tool := range got.Tools {
		for _, c := range tool.Copies {
			if c.Channel != "brew-formula" {
				continue
			}
			count := 0
			for _, ref := range c.References {
				if ref.Kind == "brew-dependent" && ref.Location == "no-path-dependent" {
					count++
				}
			}
			if count != 1 {
				t.Fatal(c.References)
			}
			found = true
		}
	}
	if !found {
		t.Fatal("no brew copy")
	}
	for _, call := range r.calls {
		if strings.Contains(call, " uses ") {
			t.Fatal("external brew uses executed", call)
		}
	}
}

type badReceiptFS struct{ FS }

func (f badReceiptFS) ReadFile(p string) ([]byte, error) {
	if strings.HasSuffix(p, "INSTALL_RECEIPT.json") {
		return []byte("not JSON"), nil
	}
	return f.FS.ReadFile(p)
}
func TestInvalidReceiptGraphIsCoverageGap(t *testing.T) {
	cfg, _ := fixture(t)
	cfg.FS = badReceiptFS{cfg.FS}
	cfg.Why = "python3"
	r := Scan(cfg)
	if r.ScanStatus != "complete" {
		t.Fatal(r.SkippedSources)
	}
	found := false
	for _, gap := range r.ReferencesNotChecked {
		if strings.HasPrefix(gap, "brew dependency receipts incomplete") {
			found = true
		}
	}
	if !found {
		t.Fatal(r.ReferencesNotChecked)
	}
	for _, u := range r.Units {
		if u.Kind == "brew-formula" && len(u.Notes) == 0 {
			t.Fatal("missing safety note")
		}
	}
}
func TestAllInstalledReceiptsAreReadEvenWithoutPATHTools(t *testing.T) {
	cfg, _ := fixture(t)
	s := Scanner{Config: cfg, brewPrefix: "/opt/homebrew", report: model.Report{}, tools: map[string]*model.Tool{}}
	s.collectBrewDependencies()
	if len(s.uses["python"]) != 1 || s.uses["python"][0] != "no-path-dependent" {
		t.Fatal(s.uses)
	}
}
