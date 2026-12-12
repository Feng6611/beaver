# JSON output

Beaver's JSON output is a single object on stdout. Diagnostics and prompts go
to stderr; check the exit status as well as `scan_status` when it is present.
The current public `schema` value is **1** for every JSON command below.

Within schema 1, fields and enum values will only be added: existing fields,
types, meanings and enum values will not be removed or changed. Consumers
should ignore unknown fields and enum values. A breaking change requires a new
schema version. Fields marked optional may be absent; a collection may also be
`null` when no value was collected, so consumers should not assume every empty
collection is an array.

## Overview, list and why

`beaver --json`, `beaver doctor --json`, `beaver list --json`, and
`beaver why <cmd> --json` share this top-level object:

| Field | Meaning |
| --- | --- |
| `schema` | Integer schema version, currently `1`. |
| `scan_status` | `complete` or `partial`. |
| `skipped_sources` | Sources skipped or not fully read. |
| `tools` | Observed commands, their copies and active-copy IDs. |
| `units` | Observed installation units and their copies. |
| `findings` | PATH and other diagnostic findings; list omits PATH diagnostics. |
| `path_restart_pending` | Optional paths whose completed repair needs a new shell. |
| `source_counts` | Copy counts by source channel. |
| `level_counts` | Copy counts by risk level. |
| `references_checked` | Reference sources examined. |
| `references_not_checked` | Reference sources outside the scan. |
| `other_contexts` | Facts about non-terminal contexts. |
| `notes` | Additional scan notes. |
| `actions` | Actions associated with the report, if any. |
| `untrusted_text` | Third-party text, if any. |

Overview filters the displayed tool inventory to multiple-unit tools. List
shows non-system tools by default; `--all` includes system tools and `--source`
filters by channel. Why describes the requested command; a missing command
returns exit status 1 even when the JSON is valid.

## Fix and remove plans

`beaver fix --plan --json` and `beaver remove <cmd> --plan --json` return:

| Field | Meaning |
| --- | --- |
| `schema` | Integer schema version, currently `1`. |
| `scan_status` | `complete` or `partial`. |
| `skipped_sources` | Sources skipped or not fully read. |
| `references_not_checked` | Reference sources outside the scan. |
| `units` | Unit summaries relevant to the plan. |
| `actions` | Proposed actions, including target, risk and reversibility. |

Plans are observations, not authorization to execute. Actions are revalidated
before execution. JSON output is supported for these commands only with `--plan`.

## Upgrade plan

`beaver upgrade --plan --json` returns:

| Field | Meaning |
| --- | --- |
| `schema` | Integer schema version, currently `1`. |
| `scan_status` | `complete` or `partial`. |
| `skipped_sources` | Update or scan sources that could not be checked. |
| `updates` | Observed update entries and their selection or blocked state. |
| `hidden_dependencies` | Optional count of folded dependencies. |
| `hidden_unknown_installs` | Optional count of folded entries with unknown install origin. |

`--all`, `--refresh`, and name filters affect the returned observations.

## Undo history

`beaver undo --list --json` returns `schema` (integer `1`) and `records` (the
visible history records). Each record contains its ID, time, action, status,
before state and undo information where available. Failed bulk-removal attempts
remain in the durable journal but are excluded from this visible list; see
[IMPLEMENTATION.md](IMPLEMENTATION.md).

`beaver undo <id>` and write-mode fix, remove and upgrade do not offer JSON
output. Completion scripts and help/version output are not JSON commands.
