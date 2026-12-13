package workflow

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Feng6611/beaver/internal/apply"
	"github.com/Feng6611/beaver/internal/model"
	"github.com/Feng6611/beaver/internal/run"
)

func TestRecordedHistoryOnly(t *testing.T) {
	h := t.TempDir()
	for file, body := range map[string]string{
		".zsh_history":                   ": 1700000000:0;env FOO=bar node file\nnode -v\nsudo -u other echo\n",
		".bash_history":                  "#18000000000\nnode\n/usr/local/bin/tsc\n",
		".local/share/fish/fish_history": "- cmd: command tsc --version\n  when: 1700000001\n",
	} {
		path := filepath.Join(h, file)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	stats := ReadShellUsage(h)
	n := stats["node"]
	if n.Count != 3 || !n.LastUsed.Equal(time.Unix(1700000000, 0)) || n.EntriesAfter["zsh"] != 1 || strings.Join(n.Sources, ",") != "zsh,bash" {
		t.Fatal(n)
	}
	if len(stats) != 2 || stats["tsc"].Count != 2 || stats["tsc"].LastUsed.Unix() != 1700000001 {
		t.Fatal(stats)
	}
}

func TestInstalledUpgradeUsesPackageAndExactRuntime(t *testing.T) {
	s, h := fixture(t)
	s.Config.FS = confinedFS{root: h}
	prefix := h + "/node22"
	other := h + "/node20"
	root := prefix + "/lib/node_modules/typescript"
	id := "npm-global:" + root
	s.Config.Runner = fakeRunner(func(name string, args ...string) run.Result {
		if name != prefix+"/bin/npm" || args[1] != prefix {
			t.Errorf("wrong manager %s %v", name, args)
		}
		return run.Result{Stdout: `{"tsc":{"current":"1.0.0","latest":"1.0.1"},"typescript":{"current":"5.1.0","latest":"5.2.0"}}`}
	})
	snap := Snapshot{Managers: model.Managers{NPM: map[string]string{prefix: prefix + "/bin/npm", other: other + "/bin/npm"}}, Report: model.Report{Units: []model.InstallUnit{{Kind: "npm-global", ID: id, Root: root, OwnerDetail: "typescript"}}, Tools: []model.Tool{{Name: "tsc", Copies: []model.Copy{{UnitID: id}}}}}}
	p, err := s.PrepareUpgrade(context.Background(), snap, UpgradeOptions{Live: true, Unit: id})
	if err != nil || len(p.Groups[0].Rows) != 1 {
		t.Fatalf("%v %+v", err, p)
	}
	v := p.Groups[0].Rows[0]
	if v.Title != "typescript" || v.UnitID != id || v.DefaultSelected || v.action.Argv[2] != prefix || v.action.Argv[5] != "typescript@5.2.0" {
		t.Fatal(v)
	}
	if err = s.verifyUnit(v.action, v.LatestVersion); !errors.Is(err, errUnverified) {
		t.Fatal("missing package accepted")
	}
	if err = os.MkdirAll(root, 0700); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(root+"/package.json", []byte(`{"name":"typescript","version":"5.2.0"}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err = s.verifyUnit(v.action, v.LatestVersion); err != nil {
		t.Fatal(err)
	}
	if _, err = s.PrepareUpgrade(context.Background(), snap, UpgradeOptions{Unit: "other"}); err == nil {
		t.Fatal("unknown installation accepted")
	}
}

func TestPathReviewAndLegacyPending(t *testing.T) {
	s, h := fixture(t)
	link := h + "/link"
	if err := os.Symlink(h+"/missing", link); err != nil {
		t.Fatal(err)
	}
	p, err := s.PreparePath(context.Background(), Snapshot{Report: model.Report{Findings: []model.Finding{{Kind: "path-broken-link", Path: link}, {Kind: "path-broken-brew", Path: h + "/brew"}}}})
	if err != nil || len(p.Groups) != 2 || p.Groups[1].Rows[0].Eligible || !p.Groups[1].Rows[0].ReadOnly {
		t.Fatalf("%+v %v", p, err)
	}
	v := p.Groups[0].Rows[0]
	legacy := h + "/Library/Application Support/muster"
	if err = os.MkdirAll(legacy, 0700); err != nil {
		t.Fatal(err)
	}
	rec := model.HistoryEntry{ID: strings.Repeat("a", 32), Schema: 1, Status: "pending", UnitID: link}
	data, _ := json.Marshal(rec)
	if err = os.WriteFile(legacy+"/history.jsonl", append(data, '\n'), 0600); err != nil {
		t.Fatal(err)
	}
	_, err = s.Engine.Apply(v.action, nil, func(a model.Action) (model.Action, apply.Managers, error) {
		t.Fatal("pending record bypassed")
		return a, apply.Managers{}, nil
	})
	if err == nil {
		t.Fatal("missing pending error")
	}
	records, err := s.Engine.History()
	if err != nil || len(records) != 1 || records[0].Status != "pending" {
		t.Fatal(records, err)
	}
	if _, err = os.Lstat(link); err != nil {
		t.Fatal(err)
	}
}

func TestVerifyBrewVersion(t *testing.T) {
	s, _ := fixture(t)
	s.Config.Runner = fakeRunner(func(string, ...string) run.Result {
		return run.Result{Stdout: `{"formulae":[{"name":"go","installed":[{"version":"1.2"}]}]}`}
	})
	a := model.Action{Action: "upgrade-unit", Argv: []string{"/opt/homebrew/bin/brew", "upgrade", "--formula", "go"}}
	if s.verifyUnit(a, "1.2") != nil || s.verifyUnit(a, "1.3") == nil {
		t.Fatal("version verification")
	}
	a.Action = "uninstall-unit"
	if s.verifyUnit(a, "") == nil {
		t.Fatal("still installed")
	}
}

func TestPackageEvidenceAndBatchImpact(t *testing.T) {
	dep := model.Reference{Kind: "brew-dependent", Location: "consumer"}
	r := model.Report{Tools: []model.Tool{
		{Name: "one", Copies: []model.Copy{{UnitID: "foo", References: []model.Reference{dep, dep}, OnPath: true, Path: "/one"}, {UnitID: "bar", OnPath: true, Path: "/two"}}},
		{Name: "two", Copies: []model.Copy{{UnitID: "foo"}, {UnitID: "foo"}}},
	}}
	signals := PackageSignals(r, map[string]UsageStats{"two": {Count: 2}})
	if signals["foo"].Label() != "Needed by 1" || len(signals["foo"].Commands) != 2 || len(signals["foo"].RelatedHistory) != 1 || signals["bar"].Label() != "Unknown" {
		t.Fatal(signals)
	}
	rows := []PlanRow{{UnitID: "foo", action: model.Action{Action: "uninstall-unit"}}, {UnitID: "bar", action: model.Action{Action: "uninstall-unit"}}}
	single := ReviewRows([]PlanRow{rows[0]}, r)
	if !strings.Contains(single[0].Details[0], "/two") {
		t.Fatal(single)
	}
	both := ReviewRows(rows, r)
	for _, v := range both {
		if !strings.Contains(v.Details[0], "no match on PATH") {
			t.Fatal(v)
		}
	}
}

func TestMarkedUnitsDeduplicatedAndScoped(t *testing.T) {
	s, h := fixture(t)
	s.Config.FS = confinedFS{root: h}
	prefix := h + "/node"
	npm := prefix + "/bin/npm"
	s.Config.Runner = fakeRunner(func(name string, args ...string) run.Result {
		if name != npm {
			t.Errorf("unselected manager %s", name)
		}
		return run.Result{Stdout: `{"foo":{"current":"1.0.0","latest":"1.0.1"},"bar":{"current":"1.0.0","latest":"1.2.0"},"other":{"current":"1.0.0","latest":"1.1.0"}}`}
	})
	snap := Snapshot{Managers: model.Managers{NPM: map[string]string{prefix: npm, "/other": "/other/bin/npm"}}}
	var targets []Target
	for _, name := range []string{"foo", "bar", "unchanged"} {
		root := prefix + "/lib/node_modules/" + name
		id := "npm-global:" + root
		snap.Report.Units = append(snap.Report.Units, model.InstallUnit{ID: id, Kind: "npm-global", Root: root, OwnerDetail: name})
		snap.Report.Tools = append(snap.Report.Tools, model.Tool{Name: name, Copies: []model.Copy{{UnitID: id}}})
		targets = append(targets, Target{Unit: id, Name: name})
	}
	targets = append(targets, targets[0])
	p, err := s.PrepareUpgrade(context.Background(), snap, UpgradeOptions{Targets: targets, Live: true})
	if err != nil || len(p.Groups[0].Rows) != 2 || len(p.Groups[1].Rows) != 1 || p.Groups[1].Rows[0].Title != "unchanged" {
		t.Fatal(err, p)
	}
	p, err = s.PrepareRemove(context.Background(), snap, "foo", RemoveOptions{Targets: targets})
	if err != nil || len(p.Groups) != 3 {
		t.Fatal(err, p)
	}
}
