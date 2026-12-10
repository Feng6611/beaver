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
	if command == "fix" {
		return writePlan(w, r, jsonOutput)
	}
	r = visibleReport(r, command, all)
	if jsonOutput {
		e := json.NewEncoder(w)
		e.SetIndent("", "  ")
		return e.Encode(r)
	}
	var b strings.Builder
	fmt.Fprintf(&b, ReportHeading, command, r.ScanStatus)
	for _, t := range r.Tools {
		if command == "list" && !all && len(t.Copies) < 2 {
			continue
		}
		if command == "doctor" && len(t.Copies) < 2 {
			continue
		}
		active := ""
		if t.ActiveCopyID != "" {
			active = fmt.Sprintf(ToolActiveSuffix, clean(t.ActiveCopyID))
		}
		fmt.Fprintf(&b, ToolHeading, clean(t.Name), active)
		folded := 0
		for _, c := range t.Copies {
			if command == "list" && !all && c.Resolution != "active" && !c.Running && len(c.References) == 0 && len(c.TakesWithIt) == 0 && c.PathSource != "inherited" {
				folded++
				continue
			}
			mark := "·"
			if c.Resolution == "active" {
				mark = "●"
			} else if c.Resolution == "shadowed" {
				mark = "○"
			}
			if c.Level == "protected" || c.Level == "app-bundled" {
				mark = "◆"
			}
			v := UnknownVersion
			if c.Version != nil {
				v = *c.Version
			}
			fmt.Fprintf(&b, CopyRow, mark, clean(c.Path), c.Channel, clean(v), c.Running, LevelNames[c.Level], clean(c.ID))
			if command != "list" || all {
				fmt.Fprintf(&b, CopyDetails, clean(c.RealPath), c.Resolution, clean(c.OwnerDetail), clean(c.ChannelEvidence), c.UpdateBy)
				if c.SameFileAs != "" {
					fmt.Fprintf(&b, CopySameFile, clean(c.SameFileAs))
				}
				if c.OnPath && c.PathIndex >= 0 {
					fmt.Fprintf(&b, CopyPathIndex, c.PathIndex, clean(c.PathSource))
				}
				for _, ref := range c.References {
					fmt.Fprintf(&b, ReferenceRow, clean(ref.Location), ref.Kind)
				}
				if len(c.TakesWithIt) > 0 {
					fmt.Fprintf(&b, ImpactRow, clean(strings.Join(c.TakesWithIt, ", ")))
				}
			}
		}
		if folded > 0 {
			fmt.Fprintf(&b, FoldedCopies, folded)
		}
		for _, n := range t.Notes {
			fmt.Fprintf(&b, ToolNote, clean(n))
		}
	}
	fmt.Fprintln(&b, OtherContextsHeading)
	for _, s := range r.OtherContexts {
		fmt.Fprintln(&b, "  "+clean(s))
	}
	for _, f := range r.Findings {
		fmt.Fprintf(&b, FindingRow, f.Kind, clean(f.Path), clean(f.Source))
	}
	fmt.Fprintf(&b, ReferenceScope, clean(strings.Join(r.ReferencesChecked, "; ")), clean(strings.Join(r.ReferencesNotChecked, "; ")))
	fmt.Fprintf(&b, CountsSummary, r.SourceCounts, r.LevelCounts)

	for _, n := range r.Notes {
		fmt.Fprintln(&b, NotePrefix+clean(n))
	}
	for _, s := range r.SkippedSources {
		fmt.Fprintln(&b, SkippedPrefix+clean(s))
	}
	_, err := io.WriteString(w, b.String())
	return err
}

// Broad diagnostic reports focus on distinct executable files. why and list
// --all retain every alias path for inspection. Both encodings use this view.
func visibleReport(r model.Report, command string, all bool) model.Report {
	if command != "doctor" && (command != "list" || all) {
		return r
	}
	tools := []model.Tool{}
	for _, tool := range r.Tools {
		files := map[string]bool{}
		for _, c := range tool.Copies {
			p := c.RealPath
			if p == "" {
				p = c.Path
			}
			files[p] = true
		}
		if len(files) > 1 {
			tools = append(tools, tool)
		}
	}
	r.Tools = tools
	return r
}

func WriteProfile(w io.Writer, stage string, d time.Duration) {
	fmt.Fprintf(w, ProfileLine, stage, d.Round(time.Microsecond))
}

// Plans carry actions and their target summaries, never the scan inventory.
func writePlan(w io.Writer, r model.Report, jsonOutput bool) error {
	if jsonOutput {
		view := struct {
			Schema               int            `json:"schema"`
			ScanStatus           string         `json:"scan_status"`
			SkippedSources       []string       `json:"skipped_sources"`
			ReferencesNotChecked []string       `json:"references_not_checked"`
			Actions              []model.Action `json:"actions"`
		}{r.Schema, r.ScanStatus, r.SkippedSources, r.ReferencesNotChecked, r.Actions}
		e := json.NewEncoder(w)
		e.SetIndent("", "  ")
		return e.Encode(view)
	}
	var b strings.Builder
	fmt.Fprintf(&b, PlanHeading, r.ScanStatus)
	fmt.Fprintln(&b, PlanNotice)
	for _, a := range r.Actions {
		fmt.Fprintf(&b, PlanRow, clean(a.CopyID), clean(a.Path), a.Action, clean(a.Command), a.Risk, a.Reversible, a.RequiresTTY, clean(strings.Join(a.TakesWithIt, ", ")))
	}
	for _, s := range r.ReferencesNotChecked {
		fmt.Fprintln(&b, UncheckedPrefix+clean(s))
	}
	for _, s := range r.SkippedSources {
		fmt.Fprintln(&b, SkippedPrefix+clean(s))
	}
	_, e := io.WriteString(w, b.String())
	return e
}
