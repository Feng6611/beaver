// Package report owns all user-facing copy, including interactive TUI strings.
// Edit this file to update interactive wording without changing TUI logic.
package report

// Home Hub header and menu items.
const (
	TUIAppName  = "Beaver"
	TUIRepoURL  = "https://github.com/Feng6611/beaver"
	TUITagline  = "Keep every command on one channel."
	TUIScanning = "scanning…"

	TUIMenuInstalledTitle  = "Installed"
	TUIMenuInstalledDesc   = "Browse all CLIs & apps, see which copy runs, remove"
	TUIMenuUpdateTitle     = "Update"
	TUIMenuUpdateDesc      = "Check and update tools via their original managers"
	TUIMenuDuplicatesTitle = "Duplicates"
	TUIMenuDuplicatesDesc  = "Tools installed multiple times — keep one, remove extras"
	TUIMenuPathTitle       = "PATH"
	TUIMenuPathDesc        = "Broken symlinks and dead PATH lines in shell config"

	// Legacy aliases kept for backwards compatibility with existing callers/tests.
	TUIMenuFixTitle     = "Fix"
	TUIMenuFixDesc      = "Clear broken links, dead PATH lines, extra units"
	TUIMenuWhyTitle     = "Issues"
	TUIMenuWhyDesc      = "Inspect multi-unit tools, broken links, and PATH issues"
	TUIMenuListTitle    = "Browse"
	TUIMenuListDesc     = "List all installed CLIs & apps by source"
	TUIMenuRemoveTitle  = "Remove"
	TUIMenuRemoveDesc   = "Uninstall a specific copy (including active)"
	TUIMenuUpgradeTitle = "Upgrade"
	TUIMenuUpgradeDesc  = "Check and update via original managers"
	TUIMenuUndoTitle    = "Undo"
	TUIMenuUndoDesc     = "Review recent changes and roll back"
)

// Home Hub live badges and status lines.
const (
	TUIBadgeReady         = "%d ready"
	TUIBadgeMultiUnit     = "%d issues"
	TUIBadgeSources       = "%d tools · %d sources"
	TUIBadgeCheckOnline   = "check online"
	TUIBadgeRecords       = "%d records"
	TUIBadgeClean         = "clean"
	TUIBadgePartial       = "partial scan"
	TUIHeaderScanned      = "%d scanned"
	TUIHeaderFindings     = "%d findings · %d tools"
	TUIHeaderSummary      = "%d installed · %d duplicates · %d path issues"
	TUIHeaderPartialNote  = "partial: %s"
	TUIHomeAttentionTitle = "Needs attention"
	TUIHomeMoreIssues     = "… %d more — open Duplicates or PATH"
	TUIScanningTools      = "Scanning installed tools and apps…"
)

// Screen titles and section headings.
const (
	TUITitleBrowse       = "Installed CLIs & Apps"
	TUITitleDuplicates   = "Duplicates"
	TUITitlePath         = "PATH & Broken Links"
	TUITitleIssues       = "Issues Overview"
	TUITitleWhy          = "why %s"
	TUITitleWhyPicker    = "Inspect Command"
	TUITitleFix          = "Fix Plan"
	TUITitleFixCommand   = "Fix %s"
	TUITitleRemove       = "Remove %s"
	TUITitleRemovePicker = "Remove Command"
	TUITitleUpgrade      = "Update Tools"
	TUITitleUndo         = "History & Undo"
	TUITitlePlanReview   = "Review Plan"
	TUITitleExecuting    = "Applying Changes"
	TUITitleSummary      = "Summary"

	TUISectionBrokenLinks    = "Broken links"
	TUISectionPathLines      = "Dead PATH lines"
	TUISectionRedundantUnits = "Safe to remove"
	TUISectionNeedsChoice    = "Needs your choice (Enter to inspect)"
	TUISectionUpdates        = "Available updates"
	TUISectionBlockedUpdates = "Not handled here"
	TUISectionPathSources    = "PATH sources"
)

// Filter, list, and detail labels.
const (
	TUIFilterPrompt      = "Filter: "
	TUIFilterPlaceholder = "type to filter…"
	TUISourceAll         = "All"
	TUINoMatches         = "No matching tools."
	TUINoTools           = "No tools found."
	TUICopiesSummary     = "%d on PATH · %d off-PATH"
	TUIOffPathHidden     = "%d off-PATH copies hidden"
	TUITakesWithIt       = "takes with it: %s"
	TUIColTool           = "TOOL"
	TUIColUnits          = "UNITS"
	TUIColActive         = "ACTIVE"
	TUIColStatus         = "STATUS"
	TUIStatusClean       = "clean"
	TUIStatusRemovable   = "%d removable"
	TUIStatusReview      = "%d review"
	TUIForceRequiredHint = "requires CLI: beaver remove %s --unit %s --force"
	TUIUnsupportedUnit   = "automatic removal unsupported"
)

// Checklist, plan preview, and confirmation copy.
const (
	TUIDryRunNotice         = "dry run — nothing changed"
	TUISelectedCount        = "%d selected"
	TUINothingSelected      = "No items selected."
	TUINothingToFix         = "Nothing to fix."
	TUINoUpdates            = "All checked tools are up to date."
	TUINoUndoRecords        = "No recorded operations to undo."
	TUIRiskLow              = "low"
	TUIRiskMedium           = "medium"
	TUIRiskHigh             = "high"
	TUIBadgeReversible      = "reversible"
	TUIBadgeIrreversible    = "irreversible"
	TUIBadgeObservedVersion = "observed latest"
	TUIMediumWarning        = "Includes shell RC PATH edits (commented out, verified in a new shell, auto-rolled back on failure)."
	TUIHighRiskTitle        = "High-risk removal"
	TUIHighRiskPrompt       = "Type full unit ID to confirm (%s):"
	TUIHighRiskMismatch     = "Unit ID does not match. Nothing changed."
	TUIPlanConfirmPrompt    = "Apply %d planned action(s)?"
	TUIMediumConfirmPrompt  = "Confirm shell RC edit(s)?"
	TUIReviewUnitsNotice    = "%d unit(s) need manual review — use Remove to inspect."
	TUIBrewReinstallNote    = "undo runs brew install; reinstalls latest, not %s"
	TUICheckingUpdates      = "Checking package managers for updates…"
	TUIRefreshingPlan       = "Revalidating before apply…"
)

// Execution progress, interruption, and final transcript copy.
const (
	TUIStatePending          = "pending"
	TUIStateRevalidating     = "revalidating…"
	TUIStateRunning          = "running…"
	TUIStateDone             = "done"
	TUIStateSkipped          = "skipped"
	TUIStateChanged          = "skipped (changed)"
	TUIStateFailed           = "failed"
	TUIStateRolledBack       = "rolled back"
	TUIStateRollbackFailed   = "rollback failed"
	TUIStateJournalUncertain = "journal uncertain"
	TUIStoppingAfterStep     = "Interrupt received — stopping after current step finishes…"
	TUICanceled              = "Canceled."
	TUISummaryCounts         = "Done: %d done · %d failed · %d skipped · %d rolled back"
	TUIUndoCommandHint       = "Undo with: beaver undo %s"
	TUIReturnOrQuitHint      = "Enter to return · q to quit"
)

// Consistent bottom-bar keybinding labels.
const (
	TUIKeyMove         = "↑↓ Move"
	TUIKeyOpen         = "Enter Open"
	TUIKeySelect       = "Space Toggle"
	TUIKeyConfirm      = "Enter Confirm"
	TUIKeyReview       = "Enter Review"
	TUIKeyRun          = "Enter Apply"
	TUIKeyBack         = "Esc Back"
	TUIKeyQuit         = "q Quit"
	TUIKeyFilter       = "/ Filter"
	TUIKeyQuickWhy     = "/ Quick inspect"
	TUIKeySourceTab    = "Tab Source"
	TUIKeySafeOnly     = "A All/None"
	TUIKeyAllNone      = "A All/None"
	TUIKeyToggleAll    = "a Show all"
	TUIKeyTraceShell   = "t Trace shell"
	TUIKeyRemoveUnit   = "r Remove"
	TUIKeyFixCommand   = "f Fix safe"
	TUIKeyOverviewDump = "R Report"
	TUIKeyHistory      = "H History"
	TUIKeyReport       = "R Report"
	TUIKeyUndoThis     = "U Undo this"
	TUIKeyJump         = "1-4 Jump"
	TUIKeyHelp         = "? Help"
)
