package rules

import (
	"github.com/Feng6611/beaver/internal/model"
	"strings"
	"testing"
)

func planFixture() model.Report {
	return model.Report{Units: []model.InstallUnit{{ID: "old", Kind: "npm-global", OwnerDetail: "a'b", Root: "/old/lib/node_modules/a'b"}, {ID: "new", Kind: "npm-global", OwnerDetail: "a'b", Root: "/new/lib/node_modules/a'b"}}, Tools: []model.Tool{{Name: "claude", Copies: []model.Copy{{ID: "claude#1", UnitID: "old", Path: "/old/bin/claude", RealPath: "/old/lib/node_modules/a'b/cli.js", OnPath: true, Resolution: "shadowed", Level: "removable"}, {ID: "claude#2", UnitID: "new", Path: "/new/bin/claude", RealPath: "/new/lib/node_modules/a'b/cli.js", OnPath: true, Resolution: "active", Level: "active"}}}}}
}
func TestUnitSafetyRules(t *testing.T) {
	for _, tt := range []struct {
		name   string
		change func(*model.Report)
		want   string
	}{
		{"duplicate package", func(r *model.Report) {}, "uninstall"},
		{"pip script never removed", func(r *model.Report) { r.Units[0].Kind = "pip-script" }, "none"},
		{"runtime-only components", func(r *model.Report) { r.Tools[0].Copies[0].RuntimeComponent = true }, "none"},
		{"same installation aliases", func(r *model.Report) {
			r.Tools[0].Copies[1].UnitID = "old"
			r.Tools[0].Copies[1].Resolution = "shadowed"
			r.Tools[0].Copies[1].Level = "removable"
		}, "none"},
		{"active member", func(r *model.Report) {
			r.Tools = append(r.Tools, model.Tool{Name: "other", Copies: []model.Copy{{ID: "other#1", UnitID: "old", Resolution: "active"}}})
		}, "none"},
		{"in-use member", func(r *model.Report) {
			r.Tools = append(r.Tools, model.Tool{Name: "other", Copies: []model.Copy{{ID: "other#1", UnitID: "old", Level: "in-use"}}})
		}, "none"},
		{"unique PATH provider", func(r *model.Report) { r.Tools[0].Copies[1].OnPath = false }, "none"},
		{"installer review", func(r *model.Report) { r.Units[0].Kind = "pkg" }, "review"},
		{"associated packages", func(r *model.Report) { r.Tools[0].Copies[0].TakesWithIt = []string{"another package"} }, "review"},
		{"dependency installed automatically", func(r *model.Report) {
			r.Units[0].Kind = "brew-formula"
			r.Tools[0].Copies[0].ChannelEvidence = "INSTALL_RECEIPT.json installed_on_request=false"
		}, "none"},
		{"receipt reverse dependency", func(r *model.Report) {
			r.Units[0].Kind = "brew-formula"
			r.Tools[0].Copies[0].References = []model.Reference{{Kind: "brew-dependent", Location: "fontforge"}}
		}, "none"},
		{"missing dependency graph", func(r *model.Report) {
			r.Units[0].Kind = "brew-formula"
			r.ReferencesNotChecked = []string{"brew dependency receipts incomplete: 1"}
		}, "none"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := planFixture()
			tt.change(&r)
			actions := Plan(r)
			if tt.want == "none" {
				if len(actions) != 0 {
					t.Fatal(actions)
				}
				return
			}
			if len(actions) != 1 || actions[0].Action != tt.want || actions[0].UnitID != "old" || len(actions[0].Copies) != 1 {
				t.Fatal(actions)
			}
			if tt.want == "uninstall" && actions[0].Command != "npm --prefix '/old' uninstall --global 'a'\"'\"'b'" {
				t.Fatal(actions[0].Command)
			}
		})
	}
}
func TestOneActionPerUnitAndWholeUnitProtection(t *testing.T) {
	r := planFixture()
	alias := r.Tools[0].Copies[0]
	alias.ID = "alias"
	alias.Path = "/old/alias"
	r.Tools[0].Copies = append(r.Tools[0].Copies, alias)
	a := Plan(r)
	if len(a) != 1 || len(a[0].Copies) != 2 {
		t.Fatal(a)
	}
	r.Tools = append(r.Tools, model.Tool{Name: "only-old", Copies: []model.Copy{{UnitID: "old", OnPath: true}}})
	if len(Plan(r)) != 0 {
		t.Fatal("removal loses unique command")
	}
}
func TestParentRuntimeCannotRemoveActiveChildPackage(t *testing.T) {
	r := planFixture()
	r.Units = append(r.Units, model.InstallUnit{ID: "runtime", Kind: "nvm-node", Root: "/old"})
	r.Tools = append(r.Tools, model.Tool{Name: "node", Copies: []model.Copy{{UnitID: "runtime", OnPath: true, Resolution: "shadowed"}, {UnitID: "new-node", OnPath: true, Resolution: "active"}}})
	r.Tools[0].Copies[0].Level = "in-use"
	for _, a := range Plan(r) {
		if a.UnitID == "runtime" {
			t.Fatal("active descendant removed")
		}
	}
}
func TestTargetedPlanUsesOtherCommandSafety(t *testing.T) {
	r := planFixture()
	r.Tools = append(r.Tools, model.Tool{Name: "2to3-3.10", Copies: []model.Copy{{UnitID: "old", Resolution: "active"}}})
	if a := PlanFor(r, "claude"); len(a) != 0 {
		t.Fatal(a)
	}
	if a := PlanFor(planFixture(), "missing"); len(a) != 0 {
		t.Fatal(a)
	}
}
func TestEveryUninstallUsesInstallationManager(t *testing.T) {
	for _, a := range Plan(planFixture()) {
		if a.Action == "uninstall" && (a.UnitID == "" || len(a.Copies) == 0 || strings.Contains(a.Command, "npm uninstall npm")) {
			t.Fatal(a)
		}
	}
}

func TestPrimaryUseAndProtectedUnitsStayKept(t *testing.T) {
	for _, tc := range []struct {
		name, kind, command string
		change              func(*model.Copy)
	}{
		{"running versioned python", "python-framework", "python3.10", func(c *model.Copy) { c.Running = true }},
		{"active node", "nvm-node", "node", func(c *model.Copy) { c.Resolution = "active" }},
		{"active package command", "npm-global", "codex", func(c *model.Copy) { c.Resolution = "active" }},
		{"protected system", "system", "python3", func(c *model.Copy) { c.Channel = "system" }},
		{"app-bundled", "app-bundled", "node", func(c *model.Copy) { c.Channel = "app-bundled" }},
		{"brew dependency", "brew-formula", "python3", func(c *model.Copy) {
			c.References = append(c.References, model.Reference{Kind: "brew-dependent", Location: "fontforge"})
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := planFixture()
			r.Units[0].Kind = tc.kind
			r.Tools[0].Name = tc.command
			copy := &r.Tools[0].Copies[0]
			copy.References = []model.Reference{{Kind: "path-reference", Location: "/home/settings.json"}}
			tc.change(copy)
			got := AssessUnits(r)["old"]
			if !got.InPlan || got.KeptReason == "" || got.Action != nil {
				t.Fatalf("expected kept unit, got %+v", got)
			}
		})
	}
}

func TestFixNeverPlansActiveOrReviewUnits(t *testing.T) {
	baseline := planFixture()
	managers := model.Managers{NPM: map[string]string{"/old": "/old/bin/npm", "/new": "/new/bin/npm"}}
	if got := RemovalActions(baseline, managers, Removal{}); len(got) != 1 || got[0].UnitID != "old" {
		t.Fatalf("fixture has no removable baseline: %+v", got)
	}
	for _, tc := range []struct {
		name   string
		change func(*model.Report)
	}{
		{"active", func(r *model.Report) { r.Tools[0].Copies[0].Resolution = "active" }},
		{"review", func(r *model.Report) { r.Tools[0].Copies[0].TakesWithIt = []string{"dependent"} }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := planFixture()
			tc.change(&r)
			m := model.Managers{NPM: map[string]string{"/old": "/old/bin/npm", "/new": "/new/bin/npm"}}
			for _, a := range RemovalActions(r, m, Removal{}) {
				if a.UnitID == "old" {
					t.Fatalf("%s entered fix plan: %+v", tc.name, a)
				}
			}
		})
	}
}
