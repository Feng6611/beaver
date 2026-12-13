=====README.md=====
# Beaver

**Find out which command-line tools are on your Mac. Then remove, clean, upgrade, and fix them.**

You run `which node` and get a version you forgot you installed two years ago. You upgrade a CLI tool, open a new tab, and the old version is still running. Or you are about to set up a new Mac and want a single list of every tool currently on your machine.

Beaver builds one table across Homebrew, nvm, npm globals, pip, `.pkg` installers, python.org frameworks, Mac App Store apps, and bundled app binaries. It shows every copy of a command, where it came from, which copy actually runs in your terminal, and a plan of what can be changed before touching anything.

Like a beaver clearing deadwood so water runs in one channel, Beaver clears extra `removable` install units, dead `PATH` entries, and broken links so each command resolves to one active copy. It is built as a complement to [Mole](https://github.com/tw93/Mole): Mole cleans disk space (caches, logs, app leftovers) and does not manage packages; Beaver manages tools and does no disk cleanup.

Beaver is a single binary written in Go using only the standard library.

<!-- GIF: terminal session running beaver doctor, beaver why node, and beaver fix --plan -->

## Quick start

Install via Homebrew (tap pending release):

```sh
brew install feng6611/tap/beaver
```

Or install from source with Go 1.27+ (repository pending release):

```sh
go install github.com/Feng6611/beaver/cmd/beaver@latest
```

Or clone and build locally (repository pending release; outputs `bin/beaver`):

```sh
git clone https://github.com/Feng6611/beaver.git
cd beaver
make build
```

Run `beaver doctor` first for a read-only overview of duplicate tools and `PATH` issues:

```
$ beaver doctor
doctor                                                                    35 findings · 1957 scanned

  Multiple units
    pymupdf        3 units   ● pip-script unknown       ✓ 1 removable
    gemini         2 units   ● npm 0.39.1               ✓ 1 removable
    node +3        4 units   ● nvm 22.22.1              ! 3 review
    python3        3 units   ● brew 3.13.1              ! 1 review  ◆ 2
    · 22 more tools  (--all to expand)

  PATH
    · ~/.local/bin  fixed (new shell)
    · 4 missing system paths  (--verbose to list)

  Next:  beaver fix --plan  ·  beaver why <cmd>
```

Inspect a single command with `beaver why <cmd>` to see every copy, its level, and what depends on it:

```
$ beaver why node
why node                                                                        14 copies · 10 units

  ● ~/.nvm/versions/node/v22.22.1/bin/node            22.22.1       nvm         active       running
    ↳ takes with it: @anthropic-ai/claude-code, @openai/codex, typescript +9
    ↳ version file ~/.nvm/alias/default
    ↳ used by launchd ~/Library/LaunchAgents/com.example.agent.plist
  ○ ~/.nvm/versions/node/v20.9.0/bin/node             20.9.0        nvm         review
    ↳ takes with it: @google/gemini-cli, @raycast/api, pnpm +10
  ○ ~/.nvm/versions/node/v22.12.0/bin/node            22.12.0       nvm         review
    ↳ takes with it: corepack, npm
  ○ /usr/local/bin/node                               20.5.1        pkg         review
    ↳ takes with it: @modelcontextprotocol/server-github, context7-mcp-server, corepack +5
  · 10 off-PATH  (--all to expand)

  PATH sources
    /usr/local/bin  /etc/paths:1

  Not checked: app internals, virtualenvs, crontab, project scripts.
  Next:  beaver fix --plan node
```

Preview changes before applying anything:

```
$ beaver fix --plan
fix --plan                                                                 dry run — nothing changed

  ✓ Removable (no refs found)
    1  /opt/homebrew/bin/brew uninstall --formula pymupdf  reversible
       ↳ pymupdf 1.25.1_2 · /opt/homebrew/Cellar/pymupdf/1.25.1_2/bin/pymupdf
    2  ~/.nvm/versions/node/v20.9.0/bin/npm --prefix ~/.nvm/versions/node/v20.9.0 uninstall --global @google/gemini-cli  reversible
       ↳ gemini 0.10.0 · ~/.nvm/versions/node/v20.9.0/bin/gemini

  ! Needs manual decision
    node 20.9.0 (nvm) ~/.nvm/versions/node/v20.9.0  takes with it: @google/gemini-cli, @openai/codex, @raycast/api +10
    node 20.5.1 (pkg) /usr/local  takes with it: @modelcontextprotocol/server-github, context7-mcp-server, corepack +5
    python3 3.10.4 (manual) /Library/Framewo…rk/Versions/3.10  referenced by ~/Library/Application Support/Code/User/settings.json

  ◆ 38 kept untouched  (--verbose to list)
```

## What Beaver finds and how it decides

Beaver never executes the binaries it scans. It reads metadata from disk and reports only what it observes:

- **Recognized sources**: Homebrew formulae and casks, nvm Node versions, npm global packages (per Node prefix), `.pkg` installers (via `pkgutil` receipts, such as the nodejs.org installer), python.org Python frameworks, Mac App Store apps, pip-installed scripts, copies bundled inside `.app` bundles, and system binaries (`/usr/bin`, `/bin`, Command Line Tools). Anything else is labeled `manual` or `unknown`.
- **Metadata over guessing**: Versions and ownership come from `INSTALL_RECEIPT.json`, `package.json`, `Info.plist`, `pkgutil`, and directory names. Running processes come from `ps`.
- **PATH resolution**: Active status follows your current `PATH` from left to right. Running `beaver why <cmd> --trace-shell` spawns a clean `zsh` login shell (10 s timeout) to pinpoint the exact `file:line` in `.zshrc`, other startup files, or `/etc/paths` that added each entry.
- **Reference checks**: Before marking a unit `removable`, Beaver checks `~/Library/LaunchAgents`, MCP and agent configs (`~/.claude.json`, Claude Desktop config, `~/.cursor/mcp.json`, `~/.codex/config.toml`), VS Code and Cursor `settings.json`, shell startup files, shebangs in `~/bin` and `~/.local/bin`, project version files (`.nvmrc`, `.python-version`, `.tool-versions`), and Homebrew reverse dependencies from local receipts.
- **Explicit blind spots**: Beaver always prints what it did not check: app internals, virtualenvs, crontab, and project scripts. When no references are found, Beaver reports that nothing in the checked scope pointed to that unit; it never labels a tool "unused".

### Terms, levels, and symbols

Beaver uses consistent terms across its output:

- **copy**: One executable file on disk.
- **unit**: One install unit (an nvm Node version, a brew formula, a brew cask, an npm global package under one Node prefix, a `.pkg`, a python.org framework version, or a Mac App Store app).
- **active** (`●`): The copy your terminal runs.
- **shadowed** (`○`): On `PATH`, but behind the active copy.
- **off-PATH** (`·`): Installed on disk, not on `PATH`.
- **takes with it**: Other packages that disappear if you remove a unit (for example, global npm packages under an nvm Node version).

Each copy is assigned a level:

- **active** (`●`): Currently resolves first on `PATH`.
- **in-use**: Currently running or referenced in the checked locations.
- **review** (`!`): Needs your decision because it takes other packages with it, or is a `.pkg` or python.org framework.
- **removable** (`✓`): Managed by Homebrew, npm, or nvm, with no references found in the checked scope.
- **protected** (`◆`): System binaries.
- **app-bundled** (`◆`): Copies inside `.app` bundles.
- **untouched** (`◆`): Manual, unknown, or pip scripts that Beaver leaves alone.

## Safety and undo

- **Plan first**: `fix --plan`, `clean --plan`, and `upgrade --plan` are read-only previews. Before applying changes, Beaver prints the full list of commands and target files and asks for confirmation.
- **Re-scan before acting**: Right before executing each action, Beaver re-scans that unit. If its state changed since the plan was built, the action is skipped.
- **Allowlisted package manager commands**: Uninstalls and upgrades run through the original package manager and are checked against a strict allowlist: `brew uninstall|upgrade|install --formula|--cask <name>`, `npm --prefix <scanned prefix> uninstall|install --global <pkg>`, and `mas upgrade <id>`.
- **Hard boundaries**: Beaver never uses `sudo`, never edits `/etc`, never permanently deletes files (it moves broken symlinks in `clean`, and shared data directories such as `~/.claude` when confirmed separately in `remove <cmd> --all --force`, to `~/.Trash`), never trusts a Homebrew tap for you, and never uninstalls `.pkg` installs, python.org frameworks, system binaries, or app-bundled copies (it prints manual instructions instead).
- **Protected shell startup edits**: Before commenting out a duplicate or missing `PATH` line, Beaver backs up the entire startup file, marks the line with `# beaver: disabled <date> <reason> :: <original line>`, and launches a fresh shell to verify that every valid `PATH` directory remains present and every active command still resolves to the same file. If verification fails, the backup is restored automatically.
- **Guardrails for `review` units**: Units that take other packages with them or have references require naming the unit explicitly, passing `--force`, and typing the unit ID in an interactive terminal. Without a TTY, only low-risk actions run, and only with `--yes`.
- **Execution log and `undo`**: Every action is written to `~/Library/Application Support/beaver/history.jsonl` before it runs. `beaver undo` reverses the latest (or a specified) reversible record: Homebrew reinstalls the package (version may differ), npm reinstalls the original version, Trash moves are restored if the original path is free, and shell startup files are restored from backup. Upgrades cannot be undone.

## Commands

```
beaver list [--all] [--json]                      every tool grouped by command; default shows only tools with several units + counts by source
beaver why <cmd> [--all] [--json] [--trace-shell] all copies of one command: source, version, level, references, what it takes with it
beaver doctor [--verbose] [--json]                tools with several units + PATH problems (duplicates, missing dirs, entries that are files)
beaver fix --plan [<cmd>] [--verbose] [--json]    read-only preview: what can be done, what needs your decision, what is kept
beaver fix [--yes]                                apply the "can do" group: PATH fixes + removable units, confirmed per group
beaver remove <cmd> [--unit <id> | --all] [--force] [--yes]   uninstall extra units of one command through their package manager
beaver clean --plan [--json]                      read-only preview of leftovers
beaver clean [--yes]                              apply the clean plan
beaver outdated [--all] [--json] [--refresh]      list available updates (Homebrew, each nvm/pkg npm prefix, mas if installed)
beaver upgrade --plan | --apply [--only <name>...] [--yes]   non-interactive upgrade, for scripts and agents
beaver update                                     interactive: check, pick by number, confirm, run
beaver history [--json]                           execution history
beaver undo [<id>] [--yes]                        undo the latest (or a given) reversible record
beaver completion zsh|bash|fish                   print a shell completion script
beaver <command> --help                           help for one command
beaver --version | --help
```

### Clean

`beaver clean` targets leftovers that no longer work, and every change is reversible:

- **Broken symlinks in `PATH` directories**: Links whose target no longer exists and that no package manager records are moved to `~/.Trash`. If Homebrew owns them, Beaver leaves them alone and suggests `brew cleanup`.
- **Missing `PATH` directories in shell startup files**: Commented out using the same backup and verification rule as `fix`.
- **Missing directories in `/etc/paths` or `/etc/paths.d`**: Reported only, because editing them requires `sudo`.

### Upgrades

- **Original package managers**: Updates run through `brew upgrade` or `npm --prefix <prefix> install --global`.
- **Patch and minor by default**: Major updates are listed in `outdated`, skipped by default in `upgrade`, and require `--only <name>` plus terminal confirmation.
- **Excluded items**: Beaver lists but never upgrades nvm Node versions themselves, self-updating apps (Sparkle or casks with `auto_updates`), items from untrusted Homebrew taps, or Mac App Store apps (use the App Store).
- **Caching**: Update checks are cached for 15 minutes (Homebrew and `mas`) and 6 hours (npm). Pass `--refresh` to bypass the cache.

### Scripting and JSON output

- **Exit codes**: `0` ok, `1` error, `2` usage, `10` findings, `11` partial scan.
- **Colors**: Enabled only in a TTY when `NO_COLOR` is unset; symbols carry the full meaning without color.
- **JSON envelope**: `--json` wraps output as `{"schema": 1, "scan_status": "complete|partial", ...}`. Fields are only added, never changed. (See [Docs/JSON.md](Docs/JSON.md) once published.)

## FAQ

**How is Beaver different from Mole?**
They handle separate layers: Mole cleans disk space (caches, logs, and app leftovers) and does not manage packages, while Beaver inventories and manages CLI tools without touching caches or logs.

**Will Beaver delete my `.pkg` or python.org installs?**
No, Beaver refuses to uninstall `.pkg` installers, python.org frameworks, system binaries, or app-bundled tools. It flags them and explains the manual steps instead.

**Can Beaver run in scripts or agent workflows?**
Yes, `--plan` commands and `--json` output work non-interactively, while `beaver fix --yes` without a TTY runs only low-risk uninstalls because `PATH` edits in shell startup files are medium risk and require a terminal. Units in the `review` group and major upgrades via `beaver upgrade` also require an interactive terminal.

**Why does `beaver list` not show every single binary on my Mac?**
By default `beaver list` filters to commands with multiple install units so you see conflicts first. Pass `--all` to list every scanned tool.

## About

I am [chenfeng](https://github.com/Feng6611), an indie developer building small, permission-light Mac utilities like [Command Reopen](https://commandreopen.com) and Obsidian plugins. I built Beaver because tracking down shadowed `node` and `python3` binaries across package managers kept costing me time.

## Privacy

Beaver collects no telemetry and makes no network requests on its own. Only the underlying package managers (`brew outdated`, `npm outdated`, `mas outdated`, and upgrade commands) go online when you check or install updates.

Read-only commands (`list`, `why`, `doctor`, `outdated`, and all `--plan` commands) write nothing outside `~/Library/Caches/beaver/`. Write commands only touch:

- `~/Library/Caches/beaver/`
- `~/Library/Application Support/beaver/` (history and startup backups)
- Shell startup files (only under the backup and verification rules above)
- `~/.Trash` (broken symlinks moved by `clean`, and shared data directories moved by `remove <cmd> --all --force` after separate confirmation)
- Files managed by the package manager you authorized

## License

MIT (pending owner confirmation).
=====COPY-launch.md=====
## 1. Tagline
Find every CLI tool on your Mac, see which copy runs, and preview removals, cleanups, upgrades, and PATH fixes before anything changes.

## 2. GitHub Repository Description
Find every CLI tool on your Mac across Homebrew, nvm, npm, pip, and .pkg installers, see which copy actually runs, and remove extras, clean leftovers, upgrade packages, and fix PATH.

Character count: 182 / 350

## 3. GitHub Topics
`macos`, `cli`, `go`, `homebrew`, `nvm`, `npm`, `path`, `developer-tools`, `command-line-tool`, `path-management`, `devtools`, `zsh`

## 4. Homebrew Formula `desc`
`Find CLI tools across sources, and manage Homebrew, nvm, npm, and PATH`

Character count: 70 / 80

## 5. Simplified Chinese One-Sentence Introduction
找出 macOS 上来自 Homebrew、nvm、npm、pip 等来源的命令行工具，看清哪一份实际生效，并在可预览的前提下完成升级，以及可撤销的删除、清理与 PATH 修复。

## 6. Style Decisions Note (for the owner)
- **Pain first, 30-second scan**: Opened with the exact symptoms (`which node` mismatch, stale versions after upgrades, pre-migration inventory) and placed install + verbatim output right below so developers immediately see what Beaver prints and how it works.
- **Trust before features**: Dedicated an explicit section to metadata-only scanning, unchecked blind spots, command allowlists, shell startup verification, and `undo`—backed by concrete file paths (`history.jsonl`, `INSTALL_RECEIPT.json`, `~/.Trash`) instead of vague safety claims.
- **Consistent CLI vocabulary**: Kept your exact terms (`copy`, `unit`, `active`, `shadowed`, `off-PATH`, `takes with it`), levels, and symbols (`●`, `○`, `·`, `◆`, `!`, `✓`, `↳`) aligned between the prose and the verbatim terminal samples.
- **Fair positioning with Mole**: Framed Mole as complementary in one sentence without implying any gap on Mole's part, and kept the waterway/deadwood naming story to a single light sentence.
- **Placeholder install paths**: Kept the Homebrew tap, `go install`, `git clone`, and `Docs/JSON.md` links clearly marked as pending release so you only need to verify them before publishing.
