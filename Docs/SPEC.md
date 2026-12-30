# beaver 规格（扫描与阶段二执行）

> 暂名 beaver。查清 Mac 上每个工具从哪来、装了几份、哪份在生效、删掉会连带什么。
> 扫描与预览只读。`remove`、`fix`、`undo`、`update`、`upgrade --apply` 按阶段二规则执行。

## 1. 原则（不可违反）

1. **只摆事实 + 固定规则分级**。不推测原因；证明不了就写 `unknown` 并说明查了哪里。
2. **扫描不运行被扫描的程序**。版本、归属与进程状态来自元数据和受限的只读查询。外部命令的只读白名单与写白名单分开。显式 shell 追踪及 PATH 编辑验证使用固定 zsh 探针、干净环境和关闭的 stdin。
3. **“未发现引用”≠“无引用”**。每条引用结论必须附 `checked` 与 `not_checked` 清单。
4. **单一执行出口**。用户动作由规则生成，经 `internal/apply.Apply` 执行。执行前显示完整 argv 或文件目标，逐条重扫、重评估，结果变化即跳过。机器写入范围为应用缓存、应用支持目录中的历史和备份、符合条件的用户 shell 启动文件、`~/.Trash`，以及原安装器管理的对象。
5. **原安装器与权限**。卸载和升级委托原包管理器。每个写命令校验完整 argv，不调用 sudo、不自动授予 tap 信任、不修改 `/etc`，不自动卸载独立 pkg、python.org Framework、系统或应用内置单元。不做磁盘清理。共享数据通过废纸篓移动。
6. **显式批准与历史**。非 TTY 仅允许有 `--yes` 的低风险操作。决定组需 `--force`、显式选择和 TTY 中输入完整单元 ID。执行前同步写入 pending，结束后追加结果。升级不可撤销。

## 2. 技术

- Go（go.mod `module github.com/Feng6611/beaver`，Go 1.27），**只用标准库**，单二进制 `beaver`。
- 目录：`cmd/beaver/`（入口与参数）、`internal/scan/`（各来源适配器）、`internal/model/`（事实模型）、
  `internal/rules/`（分级和动作规则）、`internal/report/`（文本与 JSON 输出）、`internal/run/`（只读命令）、
  `internal/apply/`（执行与历史）、`internal/update/`（更新查询与缓存）。
- 所有文件系统与外部命令访问经接口注入，测试用假 HOME、假 PATH、假命令输出（`testdata/`），不依赖本机状态。
- `Makefile`：`build`、`test`（`go test ./...`）、`vet`。

## 3. 事实模型（JSON 与文本输出共用）

```
Tool        { name, copies[], active_copy_id, notes[] }
Copy        {
  unit_id,                  // 所属安装单元的稳定 id
  id,                       // 稳定 id，如 "claude#2"
  path, real_path,          // real_path 为解析全部软链后的路径
  same_file_as,             // 若 real_path 与另一副本相同，指向其 id（如 /usr/local/bin/python3 → 3.10）
  channel,                  // brew-formula | brew-cask | npm-global | nvm-node | pkg | mas | app-bundled |
                            // system | manual | unknown
  channel_evidence,         // 判定依据原文，如 "INSTALL_RECEIPT.json installed_on_request=true"、
                            // "pkgutil: org.nodejs.node.pkg v20.5.1"、"path under ~/.nvm/versions/node/v20.9.0"
  owner_detail,             // 如 brew formula 名、npm 包名、nvm 版本、pkg id、所属 app
  version, version_source,  // 版本与来源（receipt / package.json / Info.plist / 目录名），拿不到为 null
  on_path, path_index,      // 是否在当前 PATH 上、位置
  resolution,               // active | shadowed | not-on-path
  running, running_pids[],  // 来自 ps，精确匹配可执行路径
  update_by,                // brew | npm | mas | self-updating(Sparkle) | nvm | none | unknown
  references[],             // { kind, location, detail }，见 §4.5
  references_checked[], references_not_checked[],
  takes_with_it[],          // 删掉它会连带的东西：该 node 下的全局包、该 python 的 --user 包目录等
  level, level_reasons[]    // 见 §5
}
```

新增安装单元 `InstallUnit { id, kind, owner_detail, root, copies[], notes[] }`，JSON 顶层增加 `units[]`。
安装单元是一个 nvm node 版本、brew formula、brew cask、某个 node prefix 下的 npm 全局包、pkgid、
python.org Framework 版本或 MAS app。每个副本有且只有一个 `unit_id`。未知/手工/系统副本也按其已知边界保守分组。
`Tool.unit_count` 表示同名命令的不同安装单元数；软链别名不增加这个数。
`Action` 包含 `unit_id`、`copies`、`reasons`、`action`、`command`、`risk`、`reversible`、`requires_tty` 和 `takes_with_it`。
阶段二增加结构化 `argv`、执行前的 `before` 和撤销描述。PATH 或废纸篓动作以精确路径为目标。

`--json` 输出以 `{ "schema": 1, "scan_status": "complete|partial", "skipped_sources": [...], ... }` 包裹。
第三方提供的自由文本（包描述等）一律放进 `untrusted_text` 字段，不混入事实字段。

## 4. 扫描

### 4.1 命令解析（谁在生效）
终端里的解析顺序：alias / function / builtin → shell 的 hash 缓存 → PATH 从左到右第一个可执行文件。
- PATH 层：读取**当前进程的 PATH**（默认不执行 shell 启动文件；显式 `--trace-shell` 仅用于来源与新终端差异比较），
  按顺序列出每个目录中同名可执行文件；第一个为 `active`，其余 `shadowed`。
- alias/function 层：`zsh -ic 'whence -w <cmd>; alias <cmd>'`，命中则在工具上记 `shell_alias`/`shell_function`
  （如 `python` 是 `python3` 的 alias）。
- hash 层：工具看不到用户当前 shell 的 hash 表，只在输出里提示“改动后开新终端或执行 `hash -r`”。
- 记录 PATH 中的重复目录、不存在的目录、指向文件而非目录的条目。静态匹配 `/etc/paths` 与 `/etc/paths.d/*` 时记录文件和行号，doctor 默认折叠其中不存在的目录，`--verbose` 展开。
- 其他上下文：GUI app 与 launchd 不读 shell 配置，用 `launchctl getenv PATH`（可能为空）记录其 PATH；
  `#!/usr/bin/env node` 的脚本在不同上下文会解析到不同 node。输出分两栏：**终端生效** 与 **其他上下文**
  （app 内置副本、被 launchd/MCP/IDE 以绝对路径引用的副本）。

### 4.2 来源适配器（阶段一覆盖）
| 来源 | 判定方法 |
|---|---|
| brew formula | real_path 在 `$(brew --prefix)/Cellar/<name>/<ver>/`；读 `INSTALL_RECEIPT.json`（installed_on_request、依赖） |
| brew cask | real_path 在 `Caskroom/<token>/<ver>/`，或 `/Applications/*.app` 与 `brew list --cask` 匹配 |
| nvm node | `~/.nvm/versions/node/<ver>/`；版本取目录名；`~/.nvm/alias/default` |
| npm 全局包 | real_path 在 `<node-prefix>/lib/node_modules/<pkg>/`；版本读该包 `package.json` |
| pkg 安装包 | `pkgutil --file-info <path>` 提供 pkgid、pkg-version，`--files` 确认成员 |
| Mac App Store | `.app/Contents/_MASReceipt/receipt` 存在 |
| Sparkle | `Info.plist` 有 `SUFeedURL` → update_by=self-updating |
| app 内置 | 路径在某个 `.app` 内或 `~/Library/Application Support/<App>/` 下 |
| 系统 | `/usr/bin`、`/bin`、`/usr/sbin`、`/System`、`/Library/Developer/CommandLineTools` |
| pip 脚本 | 不属于 brew/pkg/运行时单元，首行直接指定绝对 python 解释器路径；channel=pip-script，owner_detail=解释器路径，update_by=pip；不推断包名或版本，不生成卸载 action |
| 其余 | `manual`（有可执行文件但无任何归属证据）或 `unknown` |

### 4.3 运行状态
`ps -axo pid=,comm=` 精确匹配 real_path 或 path。

### 4.4 PATH 条目来源追踪（仅 `why`，可用 `--no-shell-trace` 关闭）
- 运行 干净环境的 `zsh -xlic`（超时 10 秒，stdin=/dev/null），只保留身份/locale，并以系统 PATH 为基线，末尾由只读 builtin 打印最终 PATH，解析 xtrace 中 `PATH=` / `export PATH` / `path+=` 行，
  得到每个 PATH 目录**首次出现**的 `文件:行号`。
- 启动文件中加入的目录记为 `文件:行号`；path_helper 加入的目录优先归属 `/etc/paths` 或对应 `/etc/paths.d` 文件。
- 当前进程 PATH 中有、干净追踪最终 PATH 中没有的目录记为 `inherited`；反向差异记为 `path-not-in-current-session`。
- 当前会话的 active/shadowed 仍按当前进程 PATH 判断，干净追踪只作来源比较。
- 追踪失败或超时 → `unknown`，不推测。

### 4.5 引用扫描（固定清单，`references_checked` 如实列出）
- `~/Library/LaunchAgents/*.plist`（ProgramArguments、EnvironmentVariables）
- MCP/agent 配置：`~/.claude.json`、`~/Library/Application Support/Claude/claude_desktop_config.json`、
  `~/.cursor/mcp.json`、`~/.codex/config.toml`
- 编辑器：`~/Library/Application Support/Code/User/settings.json`（及 Cursor 同路径）
- shell 配置：`~/.zshrc`、`~/.zprofile`、`~/.zshenv`、`~/.bash_profile`
- 脚本首行 shebang：`~/bin`、`~/.local/bin` 下的文件
- 项目版本文件：在 `~` 下深度 ≤4、跳过 `Library`、`node_modules`、`.git` 的 `.nvmrc`、`.python-version`、`.tool-versions`
- 读取本地全部 `Cellar/*/*/INSTALL_RECEIPT.json` 的 `runtime_dependencies`，构建反向依赖图；不调用 `brew uses`
- 匹配规则：以完整路径匹配副本的 path 或 real_path，软链也解析到 real_path。直接引用 nvm 或 Python Framework 版本目录时匹配该版本。pkg 的安装位置不用于推断引用或成员。
- `references_not_checked` 固定写入：app 内部写死的路径、所有虚拟环境、项目脚本、crontab。

### 4.6 连带（takes_with_it）
- nvm 版本 / pkg node：其 `lib/node_modules` 下的全局包列表。
- python：对应 `~/Library/Python/<ver>/` 的包数量；Framework 版本下的 site-packages。

## 5. 分级规则（`internal/rules`，纯函数，表驱动测试）

| level | 规则（按顺序匹配，先中先得） |
|---|---|
| `protected` 系统保留 | channel=system |
| `app-bundled` 不可动 | channel=app-bundled |
| `active` 正在使用 | resolution=active |
| `in-use` 正在运行/被引用 | running=true，或 references 非空 |
| `review` 需要确认 | takes_with_it 非空，或 channel ∈ {pkg}，或 python Framework |
| `removable` 可以移除 | channel ∈ {brew-formula, brew-cask, npm-global, nvm-node} 且未被以上规则命中 |
| `untouched` 不碰 | channel ∈ {manual, unknown, pip-script} |

另有针对 PATH 的发现（不属于某个副本）：`path-duplicate`、`path-missing-dir`、`path-not-a-dir`、
`path-inherited`，各附 `文件:行号` 或 `inherited`。

### 5.1 安装单元计划的安全边界（优先于副本分级）

- 相同命令名由至少两个不同安装单元提供才构成重复；同一 real_path 的 PATH/Cellar 别名是同一次安装。
- fix --plan 按完整扫描结果评估每个安装单元，最多一条 action；指定命令只过滤目标单元，不能缩小安全扫描上下文。
- npm/npx/corepack 及 Python 的 pip、idle、pydoc、2to3、python-config 等运行时组件不单独卸载，仅随所属运行时处理。
- 主程序生效或运行中，以及受保护、app 内置或仍被依赖的单元，归入不动组。引用、运行时附带组件的使用和连带包影响归入决定组；引用来源优先显示。决定组不提供卸载命令。
- 卸载会让任一命令失去 PATH 提供者时，不生成卸载 action。包安装、Framework 或有连带影响的运行时可给 review 说明。
- 缺少可信管理边界或本地依赖覆盖不完整时，不猜测卸载命令。
- doctor 的可移除与待决定计数使用 fix --plan 的单元评估结果。

## 6. 超时
集中在 `internal/run`：`brew` 20s、`npm` 15s、`pkgutil` 5s、`zsh -xlic` 10s、其他 5s；环境变量
`MUSTER_TIMEOUT_<NAME>` 可覆盖。超时的来源记入 `skipped_sources`，`scan_status=partial`。
阶段二 shell 验证固定 10 秒。每个写入安装器进程最多 10 分钟。

## 7. 命令

| 命令 | 行为 |
|---|---|
| `beaver list [--all] [--json]` | 扫描全部副本（含被遮蔽、不在 PATH 上的 nvm 版本、app 内置副本），按工具聚合：每组第一行是终端生效项，其余副本折叠成一行摘要；但**正在运行、被引用、有连带、来源为 inherited** 的副本必须展开。默认只显示有多份副本的工具和全部 app/包的来源统计；`--all` 显示全部工具与完整路径 |
| `beaver why <cmd> [--json] [--no-shell-trace]` | 单个命令的全部副本与事实、PATH 来源、分级 |
| `beaver doctor [--json]` | 所有多副本工具 + PATH 发现，按 level 汇总 |
| `beaver fix --plan [<cmd>] [--json]` | 只读预览完整单元的当前计划。可执行计划含准确命令或启动文件目标 |
| `beaver fix [--yes]` | 分组确认可做的 PATH 修复和多余安装单元卸载 |
| `beaver remove <cmd> [--unit <id> \| --all] [--force] [--yes]` | 默认卸载可做组中的多余单元。单元用 `--unit` 选择。全量模式需 `--force` 并逐个输入 ID，包含合格的 active 单元。共享数据单独确认 |
| `beaver outdated [--json] [--refresh]` | 检查 Homebrew、各 nvm/pkg/Homebrew node 的 npm 前缀和已识别的 mas。找不到可信 npm 的前缀，其下的包逐个列出并说明未检查。缓存有效期为 Homebrew/mas 15 分钟，npm 6 小时 |
| `beaver upgrade --plan \| --apply [--only <name>...] [--yes]` | 预览或执行更新。默认选 patch/minor。major 需点名并在终端确认，也可用完整单元 ID 消除同名歧义 |
| `beaver update` | 在终端检查更新并按编号选择。输入 `a` 恢复默认勾选，回车生成执行清单 |
| `beaver history [--json]` | 列出历史和状态，发现 pending 时在 stderr 提示 |
| `beaver undo [<id>] [--yes]` | 确认后撤销指定记录，省略 ID 时选最近一条可撤销记录。低风险可用 `--yes`，中风险仍需终端确认 |
| `beaver --version` / `--help` | |

退出码：0 无问题；1 运行错误；2 用法错误；10 发现问题（doctor/why 有 review 以上的发现）；
11 扫描不完整（partial）。

文本输出：每个副本一行，列为 标记 路径 渠道 版本 运行中 level；标记 `●` active、`○` shadowed、
`◆` protected/app-bundled、`·` not-on-path。颜色仅在 TTY 且未设置 `NO_COLOR` 时启用。

## 8. 验收

- `go vet ./...`、`go test ./...` 通过；rules 与每个适配器都有基于 testdata 的单元测试。
- 在开发者本机只读运行，输出须与以下事实一致（来自 2026-12-10 实测）：
  - `why python3`：active=/opt/homebrew/bin/python3（brew，3.13.1）；/usr/local/bin/python3 的 same_file_as 指向
    python.org 3.10（3.10.4，review）；/usr/bin/python3 为 protected。
  - `why node`：active=nvm v22.22.1；/usr/local/bin/node 为 pkg（org.nodejs.node.pkg v20.5.1），takes_with_it
    含 pnpm、mcp-remote 等全局包 → review；v20.9.0、v22.12.0 的 PATH 来源为 inherited。
  - `why claude`：active=npm-global 2.1.295（nvm 22）；brew-cask 2.1.274；npm-global 2.0.27（nvm 20）；
    并能报出 Claude 桌面版内置副本（app-bundled，not-on-path，running）。
  - `doctor`：报出 `~/.zshrc` 第 9–12 行 path-not-a-dir（/usr/bin/python），`~/.local/bin` path-duplicate。
  - `com.example.agent.plist` 出现在 nvm v22.22.1 node 的 references 中。
- 整个阶段一期间，扫描前后对 `~` 下除缓存目录外无任何文件改动。

## 9. 阶段二执行细节

- Homebrew 写命令只接受 `uninstall`、`upgrade` 和撤销使用的 `install`，后接
  `--formula` 或 `--cask` 及单一包名。npm 写命令只接受扫描验证的 Node 前缀、
  `uninstall --global <pkg>` 和 `install --global <pkg>@<version>`。
  `mas upgrade <id>` 在写命令白名单内。当前 App Store 升级路径可能请求提权，因此界面仅列出更新并提示使用 App Store。
- PATH 自动编辑只作用于发现的无效目录或重复目录的独立、可验证的 zsh PATH 声明。
  整文件备份成功后注释单行。新 shell 必须保留原有有效目录和 active 命令解析，否则恢复备份。
  撤销时若文件已有改动，只恢复仍可唯一匹配的标记行。
- `remove` 委托安装器处理包内文件。安装单元消失后可单独确认清理只引用其路径的启动行。
  `remove claude --all --force` 可单独确认把 `~/.claude` 移到当前用户废纸篓，前提是本次卸载成功且扫描中的 `claude` 单元已消失。
- 历史文件为 `~/Library/Application Support/beaver/history.jsonl`。记录原始参数、执行前版本和位置、状态、撤销描述及输出尾部。
  Homebrew 撤销重装同名、同来源的包，得到的版本可能不同。npm 撤销安装原版本。带安装脚本的 npm 包不由 beaver 更新，卸载后也不提供自动撤销，只给出 npm 命令。废纸篓撤销要求目标仍为空且源对象可验证。
- 缓存位于 `~/Library/Caches/beaver/outdated.json`。执行升级前重新获取目标来源的数据。网络或格式错误标为 partial。
  nvm 版本、自更新应用、未经信任的 tap 以及未能可靠比较的版本只列出。详情及真机验证边界见 `Docs/IMPLEMENTATION.md` 和 `Docs/PHASE2.md`。

## 10. 当前交互模式（优先于第 7 节的旧交互说明）

- Installed 按命令列出。PATH 表示路径优先级，安装数按独立单元计数。详情可增加应用内置副本。独立 MAS 应用不混入 CLI 列表。
- Used 只聚合 zsh、bash、fish 默认历史文件各自最后 2 MiB 的简单命令名。显示有日期的最近记录、命中次数和各来源后续记录数。没有记录时允许提示运行、引用或未知。文件访问时间、历史数量都不能作为可卸载判据。没有命令历史时，展示安装单元的进程、依赖、配置引用、同包命令名历史、共享命令数或明确的安装请求证据。它们只描述影响范围和安装背景。
- R、U 从命令定位安装单元。多单元先选路径。卸载沿用 force 和输入 ID 的门槛。交互式卸载、升级支持批量勾选，撤销仍为单项。Installed 空格标记当前显示的安装单元，R 或 U 按单元去重并保留用户明确标记的可执行项。未标记时不默认勾选。切换来源、过滤条件或依赖可见性清空标记。批量卸载按整批预测 PATH 变化，逐项复核并执行。PATH 可多选，保留只读发现。
- 最终计划滚动至末尾才可确认。管理器成功后检查已安装元数据，无法验证时单独报告并返回 11。日志保留管理器结果。每个可恢复操作单独给出撤销命令。
- 更新预览使用 beaver upgrade --plan，历史查询使用 beaver undo --list。非交互 --yes 沿用原有规则。
