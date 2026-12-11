package model

import (
	"regexp"
	"strings"
)

// InstallUnit is the smallest boundary delegated to an original installer.
// Copies are path summaries; safety decisions use the complete Report facts.
type UnitCopy struct {
	ID               string `json:"id"`
	Name             string `json:"name"`
	Path             string `json:"path"`
	RealPath         string `json:"real_path"`
	RuntimeComponent bool   `json:"runtime_component,omitempty"`
}
type InstallUnit struct {
	ID          string     `json:"id"`
	Kind        string     `json:"kind"`
	OwnerDetail string     `json:"owner_detail"`
	Root        string     `json:"root"`
	Copies      []UnitCopy `json:"copies"`
	Notes       []string   `json:"notes"`
}

func ProviderCount(t Tool) int {
	ids := map[string]bool{}
	for _, c := range t.Copies {
		if c.UnitID != "" {
			ids[c.UnitID] = true
		}
	}
	return len(ids)
}

// UnitAssessment is the shared plan and summary decision for a scanned unit.
type UnitAssessment struct {
	HasPrimary        bool
	Running           bool
	Active            bool
	WouldLose         []string
	Impacts           []string
	NeedsDecision     bool
	InPlan            bool
	Protected         bool
	KeptReason        string
	ReferenceLocation string
	SoleComponents    []string
	Notes             []string
	Action            *Action
}

var pythonCommand = regexp.MustCompile(`^python3(\.[0-9]+)?$`)

func (u InstallUnit) IsPrimaryCommand(name string, component bool) bool {
	if component {
		return false
	}
	switch {
	case u.Kind == "nvm-node", u.Kind == "pkg" && u.OwnerDetail == "org.nodejs.node.pkg",
		u.Kind == "brew-formula" && (u.OwnerDetail == "node" || strings.HasPrefix(u.OwnerDetail, "node@")):
		return name == "node"
	case u.Kind == "python-framework", u.Kind == "brew-formula" && strings.HasPrefix(u.OwnerDetail, "python"):
		return pythonCommand.MatchString(name)
	default:
		return true
	}
}
