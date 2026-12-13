package workflow

import (
	"fmt"
	"slices"
	"strings"

	"github.com/Feng6611/beaver/internal/model"
)

// Evidence for a package is separate from execution evidence for a command.
// Never assign a shell entry to a particular version or installation.
type PackageEvidence struct {
	Commands, RelatedHistory, Dependents, Running, References []string
	Requested                                                 bool
}

func PackageSignals(r model.Report, usage map[string]UsageStats) map[string]*PackageEvidence {
	out := map[string]*PackageEvidence{}
	for _, t := range r.Tools {
		for _, c := range t.Copies {
			if c.UnitID == "" {
				continue
			}
			e := out[c.UnitID]
			if e == nil {
				e = &PackageEvidence{}
				out[c.UnitID] = e
			}
			e.Commands = append(e.Commands, t.Name)
			if usage[t.Name].Count > 0 {
				e.RelatedHistory = append(e.RelatedHistory, t.Name)
			}
			if c.Running {
				e.Running = append(e.Running, t.Name)
			}
			for _, ref := range c.References {
				if ref.Kind == "brew-dependent" {
					e.Dependents = append(e.Dependents, ref.Location)
				} else {
					e.References = append(e.References, ref.Location)
				}
			}
			e.Requested = e.Requested || c.Channel == "brew-formula" && strings.HasSuffix(c.ChannelEvidence, "installed_on_request=true")
		}
	}
	for _, e := range out {
		for _, p := range []*[]string{&e.Commands, &e.RelatedHistory, &e.Dependents, &e.Running, &e.References} {
			slices.Sort(*p)
			*p = slices.Compact(*p)
		}
	}
	return out
}

func (e *PackageEvidence) Label() string {
	if e == nil {
		return "Unknown"
	}
	switch {
	case len(e.Running) > 0:
		return "Pkg running"
	case len(e.Dependents) > 0:
		return fmt.Sprintf("Needed by %d", len(e.Dependents))
	case len(e.References) > 0:
		return "Pkg reference"
	case len(e.RelatedHistory) > 0:
		return "Pkg history"
	case len(e.Commands) > 1:
		return fmt.Sprintf("Shared ×%d", len(e.Commands))
	case e.Requested:
		return "Requested"
	}
	return "Unknown"
}

func (e *PackageEvidence) Details() []string {
	if e == nil {
		return nil
	}
	var lines []string
	if len(e.Commands) > 1 {
		lines = append(lines, fmt.Sprintf("Same installation · %d commands · %s", len(e.Commands), strings.Join(e.Commands, ", ")))
	}
	if len(e.Running) > 0 {
		lines = append(lines, "Running in this installation · "+strings.Join(e.Running, ", "))
	}
	if len(e.Dependents) > 0 {
		lines = append(lines, "Homebrew dependents · "+strings.Join(e.Dependents, ", "))
	}
	if len(e.References) > 0 {
		lines = append(lines, "Installation references · "+strings.Join(e.References, ", "))
	}
	if len(e.RelatedHistory) > 0 {
		lines = append(lines, "Names in shell history (version unknown) · "+strings.Join(e.RelatedHistory, ", "))
	}
	if e.Requested {
		lines = append(lines, "Homebrew receipt · installed on request. Usage unknown from receipt.")
	}
	return lines
}
