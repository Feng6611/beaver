// Package report renders the same facts as text or JSON.
package report

import (
	"encoding/json"
	"fmt"
	"github.com/Feng6611/muster/internal/model"
	"io"
	"strings"
	"time"
	"unicode"
)

func clean(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return '�'
		}
		return r
	}, s)
}
func Write(w io.Writer, r model.Report, command string, all, jsonOutput bool) error {
	return WriteWithOptions(w, r, command, TextOptions{All: all}, jsonOutput)
}

// WriteWithOptions leaves the established JSON views unchanged.
func WriteWithOptions(w io.Writer, r model.Report, command string, opts TextOptions, jsonOutput bool) error {
	if !jsonOutput {
		return writeText(w, r, command, opts)
	}
	if command == "fix" {
		return writePlan(w, r, true)
	}
	r = visibleReport(r, command, opts.All)
	e := json.NewEncoder(w)
	e.SetIndent("", "  ")
	return e.Encode(r)
}

// Broad diagnostic reports focus on distinct executable files. why and list
// --all retain every alias path for inspection. Both encodings use this view.
func visibleReport(r model.Report, command string, all bool) model.Report {
	r.Tools = append([]model.Tool{}, r.Tools...)
	for i := range r.Tools {
		r.Tools[i].UnitCount = model.ProviderCount(r.Tools[i])
	}
	if command != "doctor" && (command != "list" || all) {
		return r
	}
	tools := []model.Tool{}
	for _, tool := range r.Tools {

		if model.ProviderCount(tool) > 1 {
			tools = append(tools, tool)
		}
	}
	r.Tools = tools
	selected := map[string]bool{}
	for _, t := range tools {
		for _, c := range t.Copies {
			selected[c.UnitID] = true
		}
	}
	units := []model.InstallUnit{}
	for _, u := range r.Units {
		if selected[u.ID] {
			units = append(units, u)
		}
	}
	r.Units = units
	return r
}

func WriteProfile(w io.Writer, stage string, d time.Duration) {
	fmt.Fprintf(w, ProfileLine, stage, d.Round(time.Microsecond))
}

// Plans carry actions and their target summaries, never the scan inventory.
func writePlan(w io.Writer, r model.Report, jsonOutput bool) error {
	units := planUnits(r)
	if jsonOutput {
		view := struct {
			Units                []model.InstallUnit `json:"units"`
			Schema               int                 `json:"schema"`
			ScanStatus           string              `json:"scan_status"`
			SkippedSources       []string            `json:"skipped_sources"`
			ReferencesNotChecked []string            `json:"references_not_checked"`
			Actions              []model.Action      `json:"actions"`
		}{units, r.Schema, r.ScanStatus, r.SkippedSources, r.ReferencesNotChecked, r.Actions}
		e := json.NewEncoder(w)
		e.SetIndent("", "  ")
		return e.Encode(view)
	}
	return writeText(w, r, "fix", TextOptions{})
}

func planUnits(r model.Report) []model.InstallUnit {
	ids := map[string]bool{}
	for _, a := range r.Actions {
		ids[a.UnitID] = true
	}
	for _, t := range r.Tools {
		if model.ProviderCount(t) < 2 {
			continue
		}
		for _, c := range t.Copies {
			if !c.RuntimeComponent {
				ids[c.UnitID] = true
			}
		}
	}
	out := []model.InstallUnit{}
	for _, u := range r.Units {
		// A version-specific Framework command can be the only spelling of its
		// runtime. Its configuration references still require an explicit decision.
		if u.Kind == "python-framework" {
			for _, c := range unitMembers(r, u) {
				for _, ref := range c.References {
					if ref.Kind != "brew-dependent" {
						ids[u.ID] = true
					}
				}
			}
		}
		if ids[u.ID] {
			out = append(out, u)
		}
	}
	return out
}
