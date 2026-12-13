You wrote the README for the macOS CLI **Beaver** (current README below). Since then the command set was consolidated and the repository is about to go public at https://github.com/Feng6611/beaver. Revise the README. You own all wording; keep your earlier structure and style (Docs/COPY.md rules: no unqualified "safe", fixed terms copy/unit/active/shadowed/off-PATH/takes with it).

Required factual changes:
1. Commands are now exactly: bare `beaver` (overview; findings + Next; exit 10 when there are findings), `list`, `why`, `fix` (broken links → Trash, PATH declarations in rc files, redundant units; `--only links|path|units`; `--plan`; `--yes` in non-TTY only does low-risk items and skips PATH changes, exit 11), `remove`, `upgrade` (`--plan` lists available upgrades; TTY interactive selection; non-TTY `--yes` patch/minor only, majors only in a TTY), `undo` (`--list` shows history; 8-char short IDs; `last`), and `completion zsh|bash|fish`. `doctor` still works as a hidden alias of bare `beaver` but should not be documented as a main command. `clean`, `outdated`, `update`, `history` no longer exist (they print a pointer and exit 2) — remove them everywhere, including the safety/privacy sections and the GIF comment.
2. Replace all output samples with the real current output below (home directory already replaced by ~; trim long lists sensibly and keep the private-project LaunchAgent redaction rule: if any line reveals a private project name, replace it with com.example.agent.plist).
3. About section: delete the sentence "I built Beaver because tracking down shadowed node and python3 binaries … kept costing me time." Keep the rest.
4. License: "MIT" (remove "pending owner confirmation"); a LICENSE file exists.
5. Install: `go install github.com/Feng6611/beaver/cmd/beaver@latest` and `git clone https://github.com/Feng6611/beaver.git` + `make build` work once public — remove their "pending release" notes. Homebrew tap is still pending — keep that note.
6. Add a logo at the very top: `<p align="center"><img src="assets/logo.png" width="128" alt="Beaver"></p>` before the title.
7. Mention shell completion briefly (e.g. `beaver completion zsh > "${fpath[1]}/_beaver"`) and that `--json` schemas are documented in Docs/JSON.md.

Return ONLY the full new README.md in one markdown code block (use ~~~ fences outside so inner ``` blocks survive), then a short list of changes.

## Docs/COMMANDS.md (source of truth)
# 命令与交互定稿（v1）

2026-12-12 主 agent 与 Gemini 两轮讨论后共同决定（讨论原文：`Design/Commands/gemini-1.md`、`gemini-2.md`）。用户要求：命令少、好理解；每条命令专项设计、充分测试。本文取代 PHASE2.md 与 PRODUCT.md 中关于命令集合的部分；风险模型、白名单、history 与 undo 机制不变。

## 1. 命令集合：6 条 + 无参数概览

| 命令 | 职责 | 吸收 |
|---|---|---|
| `beaver` | 健康概览：问题 + Next | doctor（保留为隐藏别名） |
| `beaver list` | 盘点：有哪些工具、来自哪些来源 | |
| `beaver why <cmd>` | 单个命令：几份、哪份 active、为何、删了连带什么 | |
| `beaver fix [<cmd>]` | 按规则推荐整理：断链、PATH 行、多余单元 | clean、remove 的默认行为 |
| `beaver remove <cmd>` | 用户自己选删哪个单元 | |
| `beaver upgrade [<name>...]` | 查看并升级 | outdated、update |
| `beaver undo [<id>]` | 查看历史并撤销 | history |

次级：`beaver completion zsh|bash|fish`，只在帮助页脚出现。

**被移除的名字**：`clean`、`outdated`、`update`、`history` 不做别名。输入时打印一行引导并 exit 2：
- `clean` → `beaver fix --only links,path`
- `outdated` → `beaver upgrade --plan`
- `update` → `beaver upgrade`
- `history` → `beaver undo --list`

## 2. 全局约定

- **风险模型沿用现实现**：
  - low：规则判定 removable 的多余单元卸载（可 undo 重装）、孤立断链移入废纸篓、patch/minor 升级。
  - medium：rc 文件 PATH 行注释（新 shell 验证 + 失败自动回滚）。
  - high：active 单元、带引用或连带的单元、manual/pkg 来源、major 升级。
- **非 TTY**：没有 `--plan` 也没有 `--yes` 的写命令 → exit 2，不读 stdin。`--yes` 只放行 low；medium 及以上跳过并说明原因。
- **TTY**：先展示完整计划（命令原样），再确认。medium 默认 N；high 需按现规则点名、`--force`、输入单元名。
- **退出码**：
  - 0：成功，或无事可做，或 `--plan` 成功。
  - 1：运行错误，或未找到。
  - 2：用法错误，或非 TTY 缺少 `--plan`/`--yes`。
  - 10：仅无参数概览使用，表示有发现。
  - 11：部分完成，包括因策略跳过的项。
- 所有写命令执行前重新扫描；`--json` 输出不混入提示，提示走 stderr。
- 所有用户可见文字进 `internal/report/messages.go`；新文字用 `TODO_` 占位，交 Gemini。

## 3. 专项设计卡片

### `beaver`（无参数；隐藏别名 `doctor`）
- **场景**：想知道“环境有什么问题、下一步敲什么”。
- **行为**：只读全量扫描，不运行被扫描程序、不联网。flag：`--verbose`、`--json`。
- **输出**：
  1. 顶行：发现数与扫描数。
  2. 分组：多副本（removable / review）、PATH（失效行、断链按失效 .app 或目录分组、缺失系统路径折叠成一行）。
  3. Next。
  - 0 发现时，额外一行提示用 `beaver list` 浏览全部工具。
- **退出码**：0 无发现；10 有发现；11 部分来源失败；1 致命错误。

### `beaver list`
- **场景**：盘点装了什么、从哪来。
- **flag**：`--source <name>`、`--all`、`--json`。
- **输出**：
  1. 顶行：工具数与来源数。
  2. 来源分布。
  3. 工具列表：active 来源、版本、路径。多副本只加轻量标记（如 `3 copies`）。
  - 不输出 PATH 诊断。
- **退出码**：有发现也返回 0；11 部分来源失败；2 无效 `--source`。

### `beaver why <cmd>`
- **场景**：版本不对，或删之前想看清楚。
- **flag**：`--all`、`--trace-shell`、`--json`。
- **输出**：
  1. 顶行：active 的那份与总份数。
  2. 按 PATH 顺序列出各单元：● active / ○ shadowed、单元 ID、判定、连带命令（takes with it）。
  3. PATH 溯源。
- **退出码**：0 找到；1 未找到；2 缺参数。

### `beaver fix [<cmd>]`
- **场景**：按规则一次整理。
- **三组，顺序固定**：
  1. 断链：Clean，移入废纸篓。
  2. PATH 行：rc。
  3. 多余单元：removable。
- review、active、带连带的单元不进 fix，只提示改用 `beaver remove <cmd>`。
- **flag**：`--only links|path|units`（可逗号组合）、`--plan`、`--yes`、`--verbose`、`--json`。
- **`<cmd>`**：只处理与该命令直接相关的单元与断链，不碰无关项和全局 PATH 行。
- **TTY**：展示分组计划，逐组确认；medium 组单独确认。
- **非 TTY**：`--yes` 做断链和多余单元，跳过 PATH 行，返回 11。
- **结束**：输出成功、跳过、回滚数，以及 `beaver undo <短ID>` 提示。
- **退出码**：0 全部成功或无事可做；11 部分完成或有跳过；1 失败，含自动回滚；2 用法错误。

### `beaver remove <cmd>`
- **场景**：用户主动指定删哪一份，可以是 active 的那份。
- **TTY**：
  - 无 `--unit` 时进入单元选择，列出状态、风险、连带。
  - shadowed、无连带、包管理器可逆的单元为 low。
  - active、有引用或连带、manual/pkg 来源的单元为 high：需 `--force`，并在 TTY 输入单元名确认。
- **非 TTY**：必须 `--unit <id>` 或 `--all`；`--yes` 只做 low，high 一律拒绝。
- **flag**：`--unit`、`--all`、`--force`、`--plan`、`--yes`、`--json`。
- **退出码**：0 成功；1 未找到或失败；2 用法错误，或非 TTY 遇到 high；11 `--all` 部分失败。

### `beaver upgrade [<name>...]`
- **场景**：看有什么能升级，再升级。
- **`--plan`**：只读清单（原 outdated），支持 `--all`、`--refresh`、`--json`。
- **TTY 默认**：
  - 检查后进入编号勾选。patch/minor 默认勾，major 列出不勾，自更新 app 和未信任 tap 照旧。
  - mas 跳过并说明。
  - `<name>...` 过滤进入勾选的范围。
- **非 TTY**：
  - 无 `--plan`/`--yes` 时 exit 2。
  - `--yes` 只升 patch/minor。
  - **major 在非 TTY 一律不做**，点名也不做。
  - 有任何项因策略跳过时返回 11。
- **退出码**：0；11 部分失败或有跳过；1 全部失败；2 用法错误。

### `beaver undo [<id>]`
- **`--list`**：只读历史，替代 history，支持 `--json`。ID 显示 8 位短前缀。
- **TTY 无参数**：列出最近操作，默认不选；`q` 或空回车退出。选中后展示撤销计划，再确认。
- **`<id>`**：
  - 接受完整 ID、8 位以上短前缀或 `last`。
  - 前缀歧义时报错，不猜。
  - 已 undone 的记录拒绝。
- **非 TTY**：必须带 `<id>` 和 `--yes`，按现风险规则执行。
- **退出码**：0；1 不存在、已撤销、失败；2 用法错误。空历史时提示后返回 0。

## 4. `beaver --help` 结构

1. 一句定位 + 用法，注明无参数即健康概览。
2. 命令分三组，各两条：
   - 检查：`list`、`why`
   - 整理：`fix`、`remove`
   - 升级与回滚：`upgrade`、`undo`
3. 全局 flag：`--json`、`--help`、`--version`。
4. 退出码，一行一个。
5. 页脚：`completion` 与 2–3 个起步示例。

每条子命令都有独立的 `--help`：用法、一句职责、flag 列表、一个示例。

## 5. 测试清单（行为测试，全部用 testdata 假 HOME/PATH）

**概览与 list**
- 退出码矩阵：0 / 10 / 11；`list` 有发现仍返回 0。
- active 严格取假 PATH 的第一个命中。
- 不执行被扫描的二进制：桩脚本有副作用时，验证副作用没有发生。
- `--json` 合法，提示只在 stderr。
- 0 发现时出现 list 引导行。
- `doctor` 别名的输出与无参数完全一致。

**why**
- 输出顺序与 PATH 一致。
- 连带归属正确。
- 未找到返回 1。
- `--trace-shell` 忽略已注释的行，命中有效行号。

**fix**
- 执行前重扫：计划生成后环境变化，按新状态处理或中止。
- rc 修改：
  - 只注释、不删。
  - 新 shell 验证失败时字节级回滚，返回 1。
- 断链：
  - 移入假 Trash。
  - 目标在执行前恢复存在时拒绝。
  - 有效软链不动。
- 非 TTY：
  - 无 flag 返回 2。
  - `--yes` 执行 low、跳过 PATH 行，返回 11。
- `--only` 各组合。
- `fix <cmd>` 不碰无关项。
- review、active 单元从不进入 fix 计划。

**remove**
- 非 TTY：low + `--yes` 成功；high 拒绝，返回 2。
- TTY：high 缺 `--force` 拒绝；单元名输错拒绝。
- 不存在的 `--unit` 返回 1。
- `--all` 部分失败返回 11，history 只记成功的部分。

**upgrade**
- 桩数据含 patch、minor、major、mas。
  - mas 不执行。
  - 非 TTY `--yes` 不做 major，点名也不做，返回 11。
- 无 flag 的非 TTY 返回 2，不读 stdin。
- 部分失败返回 11。
- `--refresh` 绕过缓存。
- `--plan` 等价于原 outdated 的输出。

**undo**
- 空历史返回 0。
- 无效 ID 返回 1。
- 已 undone 的记录拒绝。
- 短前缀歧义时报错。
- `last` 可用。
- 各类型闭环：
  - rc 恢复并经新 shell 验证。
  - 断链从 Trash 恢复，原位已被占用时拒绝、不覆盖。
  - 卸载后重装原版本，原版本不可得时报错。
- 非 TTY 缺 `<id>` 或 `--yes` 时返回 2。
- `--list --json`。

**被移除的名字**
- `clean`、`outdated`、`update`、`history` 各自打印对应引导，exit 2。

## Real current output
### beaver
Overview                                                                  56 findings · 1957 scanned

  Multiple units
    pymupdf        3 units   ● pip-script unknown       ✓ 1 removable
    gemini         2 units   ● npm 0.39.1               ✓ 1 removable
    node +3        4 units   ● nvm 22.22.1              ! 3 review
    pip3           3 units   ● brew 3.13.1              ! 1 review  ◆ 2
    pip3.10        3 units   ● pip-script unknown       ! 1 review
    python3        3 units   ● brew 3.13.1              ! 1 review  ◆ 2
    idle3 +2       2 units   ● brew 3.13.1              ! 1 review  ◆ 1
    python3.10 +4  2 units   ● brew 3.10.16             ! 1 review
    · 18 more tools  (--all to expand)

  PATH
    ! /Applications/Docker.app  links: 12
    ! /Applications/Nowledge Mem.app  links: 2
    ! /Applications/Ollama.app  links: 1
    ! /Applications/Paseo.app  links: 1
    ! /Applications/Trae.app  links: 1
    ! /Applications/Windsurf.app  links: 1
    ! ~/.hermes/hermes-agent/venv/bin  links: 1
    ! ~/.nvm/versions/node/v20.9.0/lib/node_modules/@openai/codex/bin  links: 1
    ! ~/.nvm/versions/node/v22.22.1/lib/node_modules/@googleworkspace/cli  links: 1
    · ~/.local/bin  fixed (new shell)
    · /usr/bin/python  fixed (new shell)
    · 1 missing system paths  (--verbose to list)

  Next:  beaver fix --plan  ·  beaver why <cmd>

### beaver why node
why node                                                                        14 copies · 10 units

  ● ~…e  22.22.1       nvm         active       running  unit: nvm-node:~/.nvm/versions/node/v22.22.1
    ↳ takes with it: @anthropic-ai/claude-code, @fission-ai/openspec, @getpaseo/cli +9
    ↳ version file ~/.nvm/alias/default
    ↳ used by launchd ~/Library/LaunchAgents/com.example.agent.plist
  ○ /usr/loc…bin/node  20.5.1        pkg         review       unit: pkg:org.nodejs.node.pkg
    ↳ takes with it: @modelcontextprotocol/server-github, context7-mcp-server, corepack +5
  ○ ~…e  20.9.0        nvm         review       unit: nvm-node:~/.nvm/versions/node/v20.9.0
    ↳ takes with it: @google/gemini-cli, @openai/codex, @raycast/api +10
  ○ ~…e  22.12.0       nvm         review       unit: nvm-node:~/.nvm/versions/node/v22.12.0
    ↳ takes with it: corepack, npm
  · 10 off-PATH  (--all to expand)

  PATH sources
    /usr/local/bin  /etc/paths:1

  Not checked: app internals, virtualenvs, crontab, project scripts.
  Next:  beaver fix --plan node

### beaver fix --plan
fix --plan                                                                 dry run — nothing changed

  ✓ Broken links
    1  /Applications/Docker.app  links: 12
    2  /Applications/Nowledge Mem.app  links: 2
    3  /Applications/Ollama.app  links: 1
    4  /Applications/Paseo.app  links: 1
    5  /Applications/Trae.app  links: 1
    6  /Applications/Windsurf.app  links: 1
    7  ~/.hermes/hermes-agent/venv/bin  links: 1
    8  ~/.nvm/versions/node/v20.9.0/lib/node_modules/@openai/codex/bin  links: 1
    9  ~/.nvm/versions/node/v22.22.1/lib/node_modules/@googleworkspace/cli  links: 1

  ✓ Redundant units
    10  /opt/homebrew/bin/brew uninstall --formula pymupdf
    11  ~/.nvm/versions/node/v20.9.0/bin/npm --prefix ~/.nvm/versions/node/v20.9.0 uninstall --global @google/gemini-cli

  · Other units need review. Next:  beaver remove <cmd>

### beaver upgrade --plan
Available updates · partial
  ✓ Upgradable
     1  ·    @google/gemini-cli  npm         0.10.0 → 0.73.0
     2  ·    ast-grep            brew        0.41.1 → 0.51.3
     3  ·    exa-mcp-server      npm         3.0.5 → 3.5.2
     4  ·    fd                  brew        10.4.2 → 10.5.2
     5  ·    firecrawl-mcp       npm         3.3.6 → 3.43.1
     6  ·    fzf                 brew        0.70.0 → 0.75.0
     7  ·    gh                  brew        2.88.0 → 2.106.1
     8  ·    git-delta           brew        0.18.2_3 → 0.23.0
     9  ·    gnupg               brew        2.4.7 → 2.5.24_1
    10  ·    go                  brew        1.27.4 → 1.27.5
    11  ·    hugo                brew        0.115.4 → 0.171.2
    12  ·    just                brew        1.46.0 → 1.59.0
    13  ·    libgit2             brew        1.9.2_1 → 1.9.7_3
    14  ·    libidn2             brew        2.3.7 → 2.3.8
    15  ·    librsvg             brew        2.62.1 → 2.63.4_1
    16  ·    lunarbar            brew cask   1.9.0 → 1.10.1
    17  ·    mcp-remote          npm         0.1.29 → 0.18.3
    18  ·    mupdf               brew        1.25.2_2 → 1.28.7

### beaver --help
Beaver inspects and manages command-line tools.
Usage: beaver [--verbose|--json] or beaver <command> [options]

Inspect:
  list     List installed tools
  why      Inspect a tool's copies, units, and PATH
Organize:
  fix      Fix links, PATH, and redundant units
  remove   Remove an installation unit
Upgrade and undo:
  upgrade  Inspect or upgrade tools
  undo     Inspect or undo past actions

Options: --json, --help, --version
Exit codes:
  0   success
  1   error
  2   usage
  10  findings
  11  partial

Other: completion zsh|bash|fish
Examples: beaver; beaver why node; beaver fix --plan
### beaver list --help
Usage: beaver list [--source NAME] [--all] [--json]
List installed tools.
Flags: --source NAME, --all, --json
Example: beaver list --all
### beaver why --help
Usage: beaver why <cmd> [--all] [--trace-shell] [--json]
Inspect a tool's copies, units, and PATH.
Flags: --all, --trace-shell, --json
Example: beaver why node
### beaver fix --help
Usage: beaver fix [<cmd>] [--only links|path|units] [options]
Fix broken links, PATH declarations, and redundant units.
Flags: --only, --plan, --yes, --verbose, --json
Example: beaver fix --plan
### beaver remove --help
Usage: beaver remove <cmd> [--unit ID|--all] [--force] [--plan] [--yes] [--json]
Remove an installation unit.
Flags: --unit, --all, --force, --plan, --yes, --json
Example: beaver remove node --plan
### beaver upgrade --help
Usage: beaver upgrade [<name>...] [--plan] [options]
Inspect or upgrade tools.
Flags: --plan, --all, --refresh, --yes, --json
Example: beaver upgrade --plan
### beaver undo --help
Usage: beaver undo [<id>|last] [--list] [--yes] [--json]
Inspect or undo actions.
Flags: --list, --yes, --json
Example: beaver undo --list

## Current README.md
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
