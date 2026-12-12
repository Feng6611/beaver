// Package model defines the shared, versioned facts used by every report.
package model

type Reference struct {
	Kind     string `json:"kind"`
	Location string `json:"location"`
	Detail   string `json:"detail"`
}
type Copy struct {
	UnitID           string      `json:"unit_id"`
	RuntimeComponent bool        `json:"runtime_component,omitempty"`
	ID               string      `json:"id"`
	Path             string      `json:"path"`
	RealPath         string      `json:"real_path"`
	SameFileAs       string      `json:"same_file_as,omitempty"`
	Channel          string      `json:"channel"`
	ChannelEvidence  string      `json:"channel_evidence"`
	OwnerDetail      string      `json:"owner_detail"`
	Version          *string     `json:"version"`
	VersionSource    *string     `json:"version_source"`
	OnPath           bool        `json:"on_path"`
	PathIndex        int         `json:"path_index"`
	PathSource       string      `json:"path_source"`
	Resolution       string      `json:"resolution"`
	Running          bool        `json:"running"`
	RunningPIDs      []int       `json:"running_pids"`
	UpdateBy         string      `json:"update_by"`
	References       []Reference `json:"references"`
	TakesWithIt      []string    `json:"takes_with_it"`
	Level            string      `json:"level"`
	LevelReasons     []string    `json:"level_reasons"`
}
type Tool struct {
	UnitCount    int      `json:"unit_count"`
	Name         string   `json:"name"`
	Copies       []Copy   `json:"copies"`
	ActiveCopyID string   `json:"active_copy_id"`
	Notes        []string `json:"notes"`
}
type Finding struct {
	// SourceLocations preserves static declaration evidence for text only.
	SourceLocations []string `json:"-"`
	Kind            string   `json:"kind"`
	Owner           string   `json:"owner,omitempty"`
	ManagerPrefix   string   `json:"manager_prefix,omitempty"`
	Path            string   `json:"path"`
	Source          string   `json:"source"`
}
type Action struct {
	Argv        []string   `json:"argv,omitempty"`
	Before      Before     `json:"before,omitzero"`
	Undo        Undo       `json:"undo,omitzero"`
	Edit        RCEdit     `json:"rc_edit,omitzero"`
	Decision    bool       `json:"decision,omitempty"`
	Evidence    string     `json:"-"`
	LinkGroup   string     `json:"-"`
	ActiveNames []string   `json:"-"`
	UndoID      string     `json:"-"`
	Data        []byte     `json:"-"`
	UnitID      string     `json:"unit_id"`
	Copies      []UnitCopy `json:"copies"`
	Reasons     []string   `json:"reasons"`
	Path        string     `json:"path,omitempty"`
	CopyID      string     `json:"copy_id,omitempty"`
	Action      string     `json:"action"`
	Command     string     `json:"command"`
	Risk        string     `json:"risk"`
	Reversible  bool       `json:"reversible"`
	RequiresTTY bool       `json:"requires_tty"`
	TakesWithIt []string   `json:"takes_with_it"`
}
type Report struct {
	UnitAssessments      map[string]UnitAssessment `json:"-"`
	Units                []InstallUnit             `json:"units"`
	ReferencesChecked    []string                  `json:"references_checked"`
	ReferencesNotChecked []string                  `json:"references_not_checked"`
	Schema               int                       `json:"schema"`
	ScanStatus           string                    `json:"scan_status"`
	SkippedSources       []string                  `json:"skipped_sources"`
	Tools                []Tool                    `json:"tools"`
	Findings             []Finding                 `json:"findings"`
	PathRestartPending   []string                  `json:"path_restart_pending,omitempty"`
	SourceCounts         map[string]int            `json:"source_counts"`
	LevelCounts          map[string]int            `json:"level_counts"`
	OtherContexts        []string                  `json:"other_contexts"`
	Notes                []string                  `json:"notes"`
	Actions              []Action                  `json:"actions"`
	UntrustedText        []string                  `json:"untrusted_text"`
}
