# Mole 设计范本（供“软件来源管理” CLI 参考）

基于 tw93/Mole 1.76.0（`mole:154`）源码，路径均相对仓库根，行号以浅克隆提交 `3a14ef3` 为准。

## 1. 概览

Mole 是 Shell 为主体、Go 为辅的 macOS 清理优化 CLI：`mole` 只做路由（`mole:1-5`、`AGENTS.md` Repository Map 一节），清理、卸载、优化等写操作全在 Bash（`bin/`、`lib/`），只有 `analyze` 与 `status` 两个重 I/O、需要 TUI 或 JSON 的命令用 Go 实现（`cmd/`）。它最值得学的不是技术栈，而是三条纪律：删除只走一个带校验的出口；预览与真实执行走同一条判定路径；所有行为面向 agent 也写成“可核对的契约”（SKILL.md、llms.txt、`--json`）。它的产品边界同样值得抄：明确不做包管理、不做第三方 App 升级（`AGENTS.md:53`）。

## 2. 技术栈与结构

- **分工**：Bash 约 2.5 万行（`bin/clean.sh` 2438 行、`lib/core/file_ops.sh` 4609 行），Go 负责 `cmd/analyze`（TUI+JSON+缓存）、`cmd/status`（指标采集）和共享的 `internal/units/bytes.go`。
- **目录**：`bin/`（每命令一个脚本，`bin/analyze.sh` 仅 15 行薄壳）、`lib/{core,clean,manage,optimize,ui,uninstall,check}`、`cmd/`、`internal/`、`scripts/`（审计与检查脚本）、`tests/`（82 个 `.bats`）、`plugins/mole`、`skills/mole`、`docs/`。
- **入口分发**：`mo` 只是 `exec mole`（`mo:7`）；`mole` 先拒绝 root（`mole:10-13`），再解析自身软链找 `lib/`（`mole:33-66`）；`mole_dispatch_early` 对 `analyze/status` 在非 TTY 或带 `--json/--watch/--help` 时直接 `exec` Go 二进制，跳过 Shell 初始化（`mole:113-131`）；其余在 `case` 里路由到 `bin/*.sh`（`mole:387-416`）。命令清单是单一数据源，供 help 与补全共用（`lib/core/commands.sh:4-20`）。
- **Go 依赖**：Go 1.26，bubbletea/lipgloss（TUI）、gopsutil（指标）、purego、xxhash、x/sys（`go.mod:1-12`）。
- **构建发布**：Makefile 用 `CGO_ENABLED=0` 交叉编译 darwin amd64/arm64，`-ldflags "-s -w"`（`Makefile:20-22,60-70`），注释说明纯 Go 是为避免 SDK 抬高 Mach-O 最低系统版本。版本号只写在 `mole:154`，`install.sh`、`package.nix` 都用文本匹配读它（`package.nix:13-17`）。`release.yml` 校验 tag 与源码版本一致、跑工作流门禁、生成 SHA256SUMS 并做 build-provenance attestation、自动向 homebrew-core 提 PR（`release.yml:29-34,87-99,111-125,143-164`）。`install.sh` 用 `gh attestation verify` 与 sha256 双重校验（`install.sh:914-954`）。还提供 nix flake（`flake.nix`、`package.nix`）。
- **自更新**：`lib/manage/update.sh` 区分 Homebrew 与手动安装通道，Homebrew 路径只提示 `brew upgrade`，不接管 brew 的文件（`update.sh:745-785` 的注释记录了事故 #1488）。
- **测试**：`scripts/test.sh` 统一跑 bats 与 `go test ./...`，强制 `MOLE_TEST_NO_AUTH=1` 禁止真实 sudo（`scripts/test.sh:35-37`）；拒绝在 `/private/tmp` 下运行（`scripts/test.sh:15-22`）。CI 有 Check（shfmt、goimports、shellcheck、golangci-lint）、Validation（macOS 分片测试）、CodeQL、Nix、Secrets（`.github/workflows/`），以及 `.githooks/pre-commit` 本地镜像。
- **机械化守门**：`scripts/audit_destructive_sinks.py` 要求每处裸 `rm`/`find -delete` 带 `# SAFE:` 理由（`audit_destructive_sinks.py:10-13`）；另有函数重复、超时状态码、bats 断言空转、事故台账审计脚本（`scripts/` 目录）。

## 3. 安全范式

1. **删除唯一出口**：`validate_path_for_deletion` 拒绝空路径、相对路径、`..` 组件、控制字符，解析符号链接目标并检查是否指向关键路径（`file_ops.sh:1359-1420`）；`safe_remove`（`:1714`）、`safe_sudo_remove`（`:2252`）、`mole_delete`（`:2644`，支持 trash/permanent 模式）、`safe_find_delete`（`:3728`）。保护规则未加载时直接拒绝而不是放行（`file_ops.sh:1392-1397`）。
2. **dry-run 与真实执行同路径**：`MOLE_DRY_RUN=1` 只在删除汇点（`file_ops.sh:1801`）与统计汇点分叉；校验、白名单、保护判定都在分叉之前。注释明确“预览与真实私有清理必须一致”（`file_ops.sh:2292-2293`）与“预览资格必须等同真实清理”（`bin/clean.sh:296`）。预览把候选路径写入 `~/.config/mole/clean-list.txt`（`skills/mole/references/macos.md:52`），去重后汇总（`bin/clean.sh:343`）。
3. **保护名单两层**：硬保护 `should_protect_path`（路径归一化、小写化以防 APFS 大小写绕过，`app_protection.sh:443-470`）+ 应用保护数据表（`app_protection_data.sh:19`，“只列系统组件而不用 `com.apple.*` 通配”）；用户白名单 `~/.config/mole/whitelist`，默认模式见 `base.sh:222`，`is_path_whitelisted` 在 sudo 路径也生效（`file_ops.sh:2286`）。安全模式总是合并进已有白名单（`base.sh:249-251`）。
4. **sudo 边界**：主入口拒绝 root（`mole:10-13`）；sudo 只在需要时申请；`safe_sudo_remove` 拒绝删符号链接、遇可变祖先目录降级为普通删除（`file_ops.sh:2252-2310`）；测试模式下 sudo 一律阻断（`lib/core/sudo.sh:17`）。
5. **失败宁可跳过**：占用中的缓存用三态探测，“无法判断”也当作在用（`SECURITY_AUDIT.md:123`）；卸载残留只有“证明无同族安装”才全量删除（`SECURITY_AUDIT.md:125`）。
6. **审计日志**：`~/Library/Logs/mole/operations.log` 为文本行 `[时间] [命令 run=ID] 动作 路径 (详情)`，动作取 REMOVED/SKIPPED/FAILED/REBUILT（`log.sh:438-459`）；会话起止标记带 run_id，dry-run 追加 `-dry-run` 后缀（`log.sh:463-481,425-428`）；5MB 轮转（`log.sh:221-231`）；另有 `deletions.log`。`mo history --json --limit N` 读取这些日志，非法 UTF-8 用 U+FFFD 转义（`bin/history.sh:20-22`、`history.sh:786`）。
7. **超时集中**：`timeouts.sh:60-67` 定义 2/3/5/10/20/30/15 秒七档常量，均可环境变量覆盖，注释写明各档的语义（`timeouts.sh:12-26`）；`run_with_timeout` 优先 gtimeout，再 perl，最后纯 Shell，并探测候选 `timeout` 是否真的返回 124（`timeout.sh:17-51`）；`scripts/audit_timeout_status.py` 禁止散落的 124 比较（`timeout.sh:107-112`）。
8. **外部包管理器只委托、只提示**：brew 只做 `brew cleanup --dry-run` 预览与受限超时的清理；`autoremove` 只输出“review”提示行，因为 brew 看不到 venv、cargo 等的链接（`lib/clean/brew.sh:17-39,42-49`）；清理前后保存并恢复活动链接（`brew.sh:187-307`）。
9. **SECURITY_AUDIT 原则**：保守默认、拒绝比扩大范围更好（`SECURITY_AUDIT.md:83`）；每条修复附“修复前失败、修复后通过”的回归证据（`SECURITY_AUDIT.md:31-38`）；明确承认路径删除不是原子的（`SECURITY_AUDIT.md:38`）。`analyze` 的删除只进废纸篓，调用绝对路径 `/usr/bin/trash`（`cmd/analyze/delete.go:36`）。

## 4. CLI/UX 范式

- **命名**：动词短命令（clean/uninstall/optimize/analyze/status/history），一行一句简短说明（`commands.sh:4-20`，`mo --help` 实测）。
- **参数**：预览统一 `--dry-run, -n`，保护统一 `--whitelist`，调试 `--debug`，机器可读 `--json`（analyze/status/history/`uninstall --list`）；未知参数报“Unknown option for mo X”并指向 `--help`，退出码 1（`bin/history.sh:46-50`）；已删除的旧参数给迁移提示（`bin/clean.sh:2405-2409`）。
- **输出**：分组标题用 `➤`，行首图标 `○ dry-run`、`✓` 成功、`◎` 警告/确认、`⊙` 待审（`base.sh:132-145`）；格式统一为“名称 · 数量, 大小 dry”（`bin/clean.sh:1613-1616`）；**可照抄的命令提示**随处可见，例如 `sudo -v && mo clean --dry-run`（`bin/clean.sh:1772`）、`remove with brew autoremove`（`brew.sh:39`）。支持 `NO_COLOR`（`base.sh:28-39`）；输出前对外部文本做终端转义清理（`log.sh:368`）。
- **错误码**：Shell 层 10–17 号具名错误码（SIP、鉴权失败、只读卷、受保护路径等，`file_ops.sh:14-21`）；超时统一 124（`timeout.sh:112`）。公开的进程退出码很粗：成功 0，错误 1。
- **交互**：无子命令时进入箭头键菜单（`mole:302-371`）；`analyze`/`status` 是 TUI，`status` 在 stdout 非终端时自动输出 JSON（`mo status --help` 实测）。
- **多语言**：根目录 11 份 README 翻译（`README_*.md`）；运行时输出仍为英文。

## 5. 性能范式

- **并发 + 分层信号量**：`scanLimiter` 用四个信号量分别约束入口 worker、折叠目录测量、排队 goroutine 与子目录遍历，注释强调“合并会改变扩展行为”（`cmd/analyze/scanner.go:132-165`）；worker 上限 2–12，原因是 macOS 线程耗尽致命错误（`constants.go:54-62`）。
- **采集**：`status` 用 `collectConcurrently` 并行跑各指标，单任务 panic 被 recover 并合并成错误（`cmd/status/metrics.go:354-376`），支持 fast/process/full 三种采集模式（`cmd/status/collection.go:5-10`）。
- **缓存**：`cacheSchemaVersion`（当前 17）在语义变化时递增并拒绝旧缓存，每次递增附一行原因（`cache.go:25-44`）；概览 TTL、未来时间戳视为过期（`cache.go:149-152`）；准入阈值（≥100 文件或 ≥10MB）与总量上限（5000 条、50MB）防止缓存本身膨胀（`constants.go:27-45`）。
- **预算与超时**：概览行 5 分钟、`du` 30 秒（`scanner.go:47-55`），mdls 5 秒（`constants.go:21`）；Shell 侧还有按区段的墙钟预算，例如容器缓存扫描 120 秒（`timeouts.sh:68-72`）；无法完成时标记 partial 而不是假装完整（`cmd/analyze/json.go:19`、`model.go:22-30`）。
- **反例提醒**：Shell 卸载扫描限制并行到 4（`bin/uninstall.sh:476-481`）。

## 6. 面向 agent 的设计

- **`skills/mole/SKILL.md`**：frontmatter 含触发词（多语言）、依赖二进制与系统限制（`SKILL.md:1-15`）；七条规则——先只读、预览后才删、预览后征得明确同意、终端专属步骤交还用户、不发明 flag、不动 Mole 自己、不碰个人文件（`SKILL.md:37-43`）；专门一节讲沙箱下的失败长什么样（`SKILL.md:45-52`）；命令路由表（`SKILL.md:56` 起）；平台差异放进 `references/macos.md` 与 `windows.md`，其“JSON surfaces”节写明各命令字段（`macos.md:48-58`）。
- **`llms.txt`**：一句话定位、安装步骤（先告知用户再运行；不要自己 pipe 下载脚本到 shell，`llms.txt:11-23`）。
- **分发**：`.claude-plugin/marketplace.json`、`plugins/mole/`、`gemini-extension.json`（仅元数据 5 行）、`npx skills add`。内部 skill 标 `metadata.internal` 避免被安装（`AGENTS.md` Repository Map）。
- **仓库自身给 agent 的规则**：唯一入口 `AGENTS.md`，不放 `CLAUDE.md`；按区域拆 `.claude/rules/*.md` 并用 `paths:` 前置触发；“产品决策过滤器”五问（`AGENTS.md:60-70`）；“新增 flag/环境变量/配置项等同新增设置，需先说明默认值方案为何不行”（`AGENTS.md:57`）；“量级判断必须先发只读探针取真实样本”（`AGENTS.md:72`）。

## 7. 给新工具的建议清单

### 照搬
1. **只读优先的契约写进 AGENTS.md 与 SKILL.md**：参照 `SKILL.md:37-43` 与 `AGENTS.md:36-57`，把“不做什么”写清楚（不做包管理器替代、不升级 App）。
2. **`--json` 作为一等公民**，且带 `scan_status`/partial 语义，不要把“没扫到”当成“没有”（`cmd/analyze/json.go:19`）。
3. **外部命令统一超时常量表**：`timeouts.sh` 的分档思路（快探测 2s、列表 10s）直接适用于 `brew list`、`npm ls -g`、`mas list` 等调用，且单独标明每个来源的超时。
4. **“可照抄命令”提示**：doctor 发现问题时输出完整命令（如 `brew untap x/y`），但 v0.1 只打印不执行（对应 brew autoremove 的做法，`brew.sh:39`）。
5. **文本审计日志格式与 run_id**：为后续 adopt/dedupe 预留（`log.sh:438-481`），v0.1 可以先不写。
6. **缓存带 schema 版本号并写明每次递增原因**（`cache.go:25-44`）；list 的跨来源结果适合缓存，但失败来源要标记。
7. **机械化守门**：用脚本强制规则（“所有子进程必须经 `runner` 且带超时”），而不是靠文档（`audit_destructive_sinks.py`、`audit_timeout_status.py` 思路）。
8. **发布链**：tag 与版本一致校验、SHA256SUMS、build-provenance attestation、Homebrew 自动 PR（`release.yml:29-34,111-164`）。
9. **NO_COLOR、非 TTY 自动降级到 JSON**（`base.sh:28-39`，status 帮助文本）。

### 改造
1. **语言**：新工具 v0.1 只读，需要频繁解析 JSON/plist/符号链接并并发执行子进程，用**纯 Go 单二进制**更合适。Mole 保留 Shell 层是因为历史上就是 Shell 项目且要 bash 3.2 兼容（`.claude/rules/shell.md`、bats 注释提到 bash 3.2）；新项目没有这个包袱。建议单仓 `cmd/<tool>` + `internal/{sources,scan,report}`，参照 Mole 的 `cmd/` 与 `internal/` 布局。
2. **并发模型**：借鉴 `collectConcurrently` 的“每来源一个任务、panic 隔离、错误合并”（`metrics.go:354-376`），再加每个来源独立超时与“该来源不可用”的显式状态（相当于 partial）。
3. **保护名单**：只读阶段不需要删除保护，但 doctor 给出“建议操作”时，仍应有一份“系统自带/不可建议删除”的数据表，数据与逻辑分文件（`app_protection_data.sh:1-5` 的做法）。
4. **退出码**：Mole 对外基本只有 0/1。新工具建议约定 0 正常、1 出错、2 用法错误、另设专用码表示“doctor 发现问题”，便于脚本使用；这是对 Mole 的改进，不是照搬。
5. **多语言**：Mole 只翻译 README、输出保持英文。新工具先保持英文输出，README 与站点再做本地化。
6. **agent 文档**：skill 的规则节照抄，但命令路由表换成 list → why → doctor；沙箱章节要特别写明“只读命令也会因为读取 `~/Library`、`/opt/homebrew` 被沙箱拒绝”。

### 不要
1. **不要建 Shell 层、TUI 菜单与根级交互菜单**：Mole 为此付出 `mole:302-371` 与大量终端输入处理，与 v0.1 无关。
2. **不要做自更新**：Mole 的 `update.sh` 与安装通道判断复杂（`update.sh:745-785`）。新工具先只走 Homebrew 与 GitHub Release，由 brew 负责更新。
3. **不要复制 sudo/Touch ID/删除出口体系**，直到 adopt/update/dedupe 真正出现；到那时再按 `validate_path_for_deletion` → 单一汇点 → dry-run 同路径的顺序引入。
4. **不要依赖 Mole 式的“白名单配置文件”**作为首个功能：v0.1 只读，用 `--ignore` 或配置排除项即可，且遵守 `AGENTS.md:57` 的“新增旋钮需说明理由”。
5. **不要让 `doctor` 直接执行修复**，即便只是 `brew untap`；Mole 对 `brew autoremove` 的只提示做法就是理由（`brew.sh:17-20`）。

### 附：Mole 做法对 v0.1 三命令的映射
- `list`：参考 `mo uninstall --list` 的 JSON 字段（name、bundle_id、source、path，`macos.md:52`），在此基础上增加 `version`、`evidence`、`shadowed_by`。
- `why <cmd>`：`mole:21-66` 里解析符号链接链的逻辑可复用为“每个副本如何解析到真实路径”；`brew.sh:187-307` 对 brew 活动链接的识别可借鉴。
- `doctor`：沿用分组标题 + 图标 + 可照抄命令 + 汇总行的格式（`bin/clean.sh:1613-1616`），并为每条发现标注“确定”或“无法判断”（对应 `SECURITY_AUDIT.md:123` 的三态思路）。
