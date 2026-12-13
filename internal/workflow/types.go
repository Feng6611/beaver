// Package workflow prepares and executes explicitly approved operations.
package workflow

import (
	"github.com/Feng6611/beaver/internal/apply"
	"github.com/Feng6611/beaver/internal/model"
	"time"
)

type ActionID string
type Request struct {
	Fix     FixOptions
	Remove  RemoveOptions
	Upgrade UpgradeOptions
	Undo    UndoOptions
	List    ListOptions
	Why     WhyOptions
}
type FixOptions struct {
	Target string
	Only   map[string]bool
}
type Target struct{ Name, Unit string }
type RemoveOptions struct {
	Targets    []Target
	Unit       string
	All, Force bool
}
type UpgradeOptions struct {
	Targets   []Target
	Unit      string
	Live, All bool
	Names     []string
}
type UndoOptions struct{ ID string }
type ListOptions struct {
	Query, Source string
	All           bool
}
type WhyOptions struct {
	Name            string
	All, TraceShell bool
}
type Snapshot struct {
	Report   model.Report
	Managers model.Managers
	History  []model.HistoryEntry
	Usage    map[string]UsageStats

	Timestamp time.Time
}
type Plan struct {
	Groups []PlanGroup
	verify func(model.Action, string) error
	engine apply.Engine
	argv   []string
	force  bool
}
type PlanGroup struct {
	Title string
	Rows  []PlanRow
}
type PlanRow struct {
	ID                                            ActionID
	Title, Subtitle                               string
	Details                                       []string
	Risk                                          string
	Reversible, Eligible, DefaultSelected         bool
	DisabledReason                                string
	RequiresForce                                 bool
	RequiresTypedID, UnitID, ObservedVersionNote  string
	CommandName                                   string
	InspectTarget, Recovery                       string
	ReadOnly, ShellEdit                           bool
	Source, CurrentVersion, LatestVersion, Change string
	action                                        model.Action
	refresh                                       apply.Refresh
}
type Approval struct {
	Selected               []ActionID
	MediumConfirmed, Force bool
	TypedUnitIDs           map[ActionID]string
}
type StepPhase string

const (
	Pending          StepPhase = "pending"
	Revalidating     StepPhase = "revalidating"
	Running          StepPhase = "running"
	Done             StepPhase = "done"
	Unverified       StepPhase = "unverified"
	Skipped          StepPhase = "skipped"
	Changed          StepPhase = "changed"
	Failed           StepPhase = "failed"
	RolledBack       StepPhase = "rolled_back"
	RollbackFailed   StepPhase = "rollback_failed"
	JournalUncertain StepPhase = "journal_uncertain"
)

type ActionResult struct {
	ID    ActionID
	Phase StepPhase
	Entry model.HistoryEntry
	Err   error
}
type Outcome struct {
	Done, Failed, Skipped, RolledBack, Unverified int
	UndoID                                        string
	Results                                       []ActionResult
}
