下面是我对 **Beaver (`beaver`)** 最终命令结构与交互设计的独立评审与完整方案。结论先行：**我认同把 12 条命令收口到 6 条主命令 + 无参数概览的大方向**，但在 **`beaver` 无参数语义、`doctor` 的去留、`fix` 与 `clean` 的可发现性、`undo` 合并 `history` 的防误触、以及 `non-TTY` 的默认安全边界** 上，我对你的草案有几处关键修正。

---

## 一、最终命令集合与草案差异分析

### 1. 推荐的命令集合（6 条主命令 + 1 个无参数入口 + 1 个次级辅助命令）

| 命令 | 一句话职责 | 主要 Flag |
| :--- | :--- | :--- |
| `beaver`（无参数） | **健康概览**：扫描全部工具与 PATH，输出问题摘要与下一步建议 | `--all`, `--verbose`, `--json` |
| `beaver list` | **资产盘点**：列出已发现的命令行工具及其来源分布 | `--source <name>`, `--all`, `--json` |
| `beaver why <cmd>` | **单命令溯源**：查清某个命令有几份副本、哪份 active、为何被遮蔽、卸载影响范围 | `--trace-shell`, `--json` |
| `beaver fix [<cmd>]` | **推荐整理**：清理孤立断链、注释失效/重复 PATH 行、卸载规则判定可安全移除的多余副本 | `--only links\|path\|units`, `--plan`, `--yes`, `--json` |
| `beaver remove <cmd>` | **主动卸载**：由用户指定卸载某命令的特定安装单元（含 active 或高风险单元） | `--unit <id>`, `--all`, `--force`, `--plan`, `--yes`, `--json` |
| `beaver upgrade [<name>...]` | **检查与升级**：查看可升级工具并按来源升级（默认 patch/minor，major 需显式勾选） | `--plan`, `--refresh`, `--all`, `--yes`, `--json` |
| `beaver undo [<id>]` | **历史与回滚**：查看操作记录并撤销指定（或交互选择的）已执行操作 | `--list`, `--plan`, `--yes`, `--json` |
| `beaver completion <shell>` | **补全脚本**（次级命令，不在主帮助正文突出，放于 Footer）：生成 `zsh\|bash\|fish` 补全 | — |

---

### 2. 对关键设计问题的逐项判断（含对草案的修正）

1. **无参数 `beaver` 应该做什么？**
   - **同意草案**：无参数直接做“健康概览”（等价于现 `doctor` 的核心能力），而不是打印 `--help`。
   - **理由**：CLI 工具诊断类产品（如 `brew` 无参数看帮助常让人无所适从，而用户打开 `beaver` 的第一诉求永远是“我现在环境有没有问题、下一步该敲什么”）。
   - **修正点**：现真机样例里 `beaver list` 和 `beaver doctor` 都以 `Multiple units` 开头，信息高度重叠。合并后必须严格分工：**无参数 `beaver` 只报“问题 + Next”**；`beaver list` 只做“工具与来源盘点”，不再重复打印 `PATH` 诊断或把健康问题当主标题。

2. **`doctor` 要不要保留名字？**
   - **建议：从主帮助（`--help`）中移除，但保留为隐藏别名（hidden alias）**。
   - **理由**：macOS 开发者对 `brew doctor` 有极强肌肉记忆。如果完全删除，老用户或从教程迁移来的用户敲 `beaver doctor` 会直接报错；如果同时在 `--help` 里列 `beaver` 和 `beaver doctor`，又会制造“它俩有什么区别”的认知负担。做成隐藏别名（行为与无参数 `beaver` 完全一致）兼顾了简洁与直觉。

3. **`remove` 与 `fix` 是否应该合并？**
   - **结论：绝对不能合并，但必须重划边界。**
   - **理由**：两者的心智模型完全相反——`fix` 是**系统推荐的纠错/清理**（只动断链、死 PATH、规则明确为 `removable` 的多余副本）；`remove` 是**用户主动的破坏性卸载**（哪怕该副本是 `active`、哪怕它关联了 `python3` / `pip3` 等一堆连带命令，用户就是要删它）。如果合并进 `fix`，`beaver fix node` 会产生歧义：到底是“修好 node 的冲突”，还是“把 node 删了”？
   - **边界收紧**：草案说得对，现 `remove` 默认只删多余副本的行为必须**彻底剥离给 `fix`**，`remove` 只做“指定单元卸载”。

4. **`clean` 并入 `fix` 后，用户还能否找到“清理”？**
   - **这是我最担心草案的一点。** 用户明确说了与 Mole 互补（`mo clean` 清磁盘缓存，Beaver 管工具）且核心动作包含“清理”。如果命令行里完全没有 `clean` 的影子，用户想清理 20 个 Docker/Ollama 断链时，未必第一时间想到 `beaver fix`。
   - **我的方案（三管齐下，但不增加主命令数）**：
     1. 在 `beaver --help` 和无参数 `beaver` 的 `Next:` 提示中，把 `fix` 的文案明确写成：**“Clean broken links, dead PATH entries, and redundant installs”**。
     2. 在 `beaver fix` 的输出分组里，第一组固定命名为 `Clean (broken links -> Trash)`，第二组 `PATH`，第三组 `Redundant units`，并支持 `beaver fix --only links` 单独只做断链清理。
     3. （可选对齐点）将 `beaver clean` 作为隐藏别名映射到 `beaver fix --only links,path`，或者在用户输入 `beaver clean` 时给出明确引导提示 `Use "beaver fix --only links,path" (or "beaver fix")`（我更倾向隐藏别名，零学习成本）。

5. **`upgrade` 的交互默认是否合理？**
   - **TTY 下合理，但 Non-TTY 下的默认行为必须严防误操作。**
   - 现 `outdated` + `upgrade` + `update` 三条命令确实冗余（`update` 和 `upgrade` 极易混淆）。合并为 `beaver upgrade` 后：
     - **TTY 下**：先检查更新并打印列表（patch/minor 默认预选，major 默认不选），随后进入交互勾选确认，**不会不经确认直接执行**，这是安全的。
     - **Non-TTY 下**：草案没写明“不带 `--yes` 也不带 `--plan` 时怎么办”。**绝对不能**在 Non-TTY 下默认执行升级，也不能卡死在 stdin，应该**直接报错退出（exit 2）**，提示使用 `--plan` 查看或 `--yes` 执行。
     - 另外建议把 `beaver outdated` 保留为 `beaver upgrade --plan` 的隐藏别名或明确在 `--help` 中标注 `upgrade --plan` 用于只读检查。

6. **`history` 并进 `undo` 是否好理解？**
   - **可行，但需要用 `--list` 和“短 ID / 序号”消除恐惧感。**
   - 现真机 `beaver history` 的 32 位哈希（`a0870039cec26b83bf8d4a7716a9033f`）对人类极不友好，用户根本没法手敲去 `undo`。把“看历史”和“选一条撤销”合并到 `beaver undo`（无参数交互选择），实操路径缩短了一半。
   - **潜在心智摩擦**：用户只想“看看我昨天用 beaver 干了啥”，敲 `beaver undo` 会担心“会不会直接把上一条撤了”。因此必须保证：
     1. 无参数 `beaver undo` 在 TTY 下**只展示列表并询问要选哪条（默认不选中任何操作，按 `q`/空回车直接退出）**，绝对不自动撤销最后一条。
     2. 提供只读 Flag `--list`（如 `beaver undo --list` / `beaver undo --list --json`），给单纯想审计记录或写脚本的人用。
     3. 展示与传参均支持 **8 位短前缀**（如 `a0870039`）或 `last`（仅显式传 `beaver undo last` 才代表上一条）。

---

## 二、各命令“专项设计”卡片

> **统一退出码约定**（沿用并收紧现有规范）：
> `0` 成功 / 无问题 / 计划生成成功；`1` 运行时错误（权限、命令缺失、回滚失败等）；`2` 用法错误（参数冲突、Non-TTY 缺少 `--yes`/`--plan` 等）；`10` 发现待处理问题（仅用于健康检查）；`11` 部分完成（部分成功、或因风险等级被策略跳过）。

---

### 卡片 1：`beaver`（无参数健康概览，隐藏别名 `doctor`）
- **用户场景**：用户刚装完工具、刚删完 App，或者怀疑环境变量乱了，想一眼知道“我的 CLI 环境有什么毛病，先修哪一步”。
- **默认行为**：
  - **TTY**：执行只读全量扫描（不运行被扫描程序、不联网），折叠次要细节，高优展示问题与下一步命令。
  - **Non-TTY**：行为一致，输出纯文本（无 ANSI 颜色）或 `--json`。
- **输出结构（结论在前）**：
  1. **顶行结论**：`56 findings · 1957 scanned`（若无问题：`All clear · 1957 tools scanned`）。
  2. **分组问题**：
     - `Multiple units`：存在冲突/多余副本的命令（标注 `✓ removable` 与 `! review`）。
     - `PATH`：孤立断链、失效/重复 rc PATH 行、缺失系统路径摘要（默认折叠长列表或限制条数，`--all` / `--verbose` 展开）。
  3. **Next 行动栏**：根据实际发现动态推荐（如 `Next: beaver fix --plan · beaver why <cmd>`；若无问题则无 Next）。
- **确认方式**：纯只读，无需确认。
- **退出码**：`0`（0 findings）；`10`（findings > 0）；`11`（部分来源扫描失败）；`1`（致命扫描失败）。
- **命令边界**：只报“问题与建议”，不替代 `list` 做全量资产清单，也不直接修改任何文件。

---

### 卡片 2：`beaver list`
- **用户场景**：用户想盘点“我这台 Mac 上到底装了哪些命令行工具、都是从哪来的（brew/npm/nvm/pip-script/pkg 等）”。
- **默认行为**：
  - **TTY**：只读扫描，展示按来源（Sources）汇总与代表性工具列表；默认截断长列表（`--all` 展开，可用 `--source <name>` 过滤单一来源）。
  - **Non-TTY**：输出完整或受 `--all` 控制的纯文本/`--json`，无交互。
- **输出结构（结论在前）**：
  1. **顶行结论**：`1957 tools · 9 sources`（若指定 `--source`，则显示该来源数量）。
  2. **Sources 分布条**：`brew 1216 · system 1189 · manual 117 · pip-script 57 · npm 44 · ...`
  3. **工具列表**：按命令名展示 active 来源、版本、路径；若存在多副本仅用轻量标记提示（如 `3 units`），不再展开诊断详情。
- **确认方式**：纯只读，无需确认。
- **退出码**：`0` 成功；`11` 部分来源扫描失败；`1` 错误；`2` 无效 `--source`。
- **命令边界**：纯粹的“资产目录”，**不返回 `10 findings`**，不输出断链和 PATH 诊断（那是无参数 `beaver` 的职责）。

---

### 卡片 3：`beaver why <cmd>`
- **用户场景**：用户发现 `python3` 或 `node` 版本不对，或者想删掉某个工具前，想知道“现在谁在生效、另外几份在哪、为什么那份生效、删掉它会连带影响谁”。
- **默认行为**：
  - **TTY / Non-TTY**：只读解析 `<cmd>` 的所有已发现安装单元与 `$PATH` 顺序；若加 `--trace-shell`，则额外解析 shell rc 文件中对应 `PATH` 行的来源位置（文件与行号）。
- **输出结构（结论在前）**：
  1. **顶行结论**：`<cmd> -> active: <source> <version> (<path>) · <N> units total`（若未找到：`not found in PATH or known sources`）。
  2. **Active & Shadowed 单元表**：按 `$PATH` 优先级从上到下排列，标出 `● active`、`○ shadowed`、所属安装单元 ID、规则判定状态（`removable` / `review`）。
  3. **连带影响（Blast radius）**：每个单元若包含其他命令（如 `node +3` 包含 `npm`、`npx`、`corepack`），明确列出。
  4. **PATH 溯源**（默认简略，`--trace-shell` 展开）：命中哪个 rc 文件的哪一行。
- **确认方式**：纯只读，无需确认。
- **退出码**：`0` 找到至少 1 个单元；`1` 未找到 `<cmd>` 或扫描失败；`2` 缺少 `<cmd>` 参数。
- **命令边界**：只做单命令深度解析，不做批量诊断（那是 `beaver`），不执行删除（那是 `fix` / `remove`）。

---

### 卡片 4：`beaver fix [<cmd>]`
- **用户场景**：用户想安全地“一键整理”环境——把断链移到废纸篓、把 rc 文件里重复/失效的 PATH 注释掉、把规则明确允许的多余副本卸载掉。
- **默认行为**：
  - **执行前强制重新扫描**，按固定规则生成计划并做风险分级（`low` / `medium` / `high`）：
    - 孤立断链移至废纸篓：`low`
    - rc 文件注释失效/重复 PATH 行（带新 shell 验证 + 失败自动回滚）：`low`（若涉及复杂条件块或非标准语法则为 `medium`）
    - 规则判定 `✓ removable` 的多余副本（非 active、无连带命令、有包管理器可逆卸载）：`medium`
    - 任何 `! review` / `active` / 有连带命令的单元：**不进入 `fix` 计划**，仅提示改用 `beaver remove <cmd>`。
  - **TTY**：先打印完整分组计划，再**逐组确认**（或对 `low` 组整体确认、`medium` 组逐条/单独确认，不可跳过 `medium` 的显式确认）。
  - **Non-TTY**：
    - 带 `--plan`：打印计划并退出。
    - 带 `--yes`：**仅执行 `low` 风险项**，跳过所有 `medium` 及以上项并打印跳过原因。
    - 既无 `--plan` 也无 `--yes`：拒绝执行，返回 `2`。
- **输出结构（结论在前）**：
  1. **顶行结论**：`Plan: 21 broken links (low), 2 PATH lines (low), 2 redundant units (medium)`（若无可修项：`Nothing to fix`）。
  2. **分组明细**：`Clean (broken links -> Trash)` / `PATH (rc lines)` / `Redundant units`。
  3. **执行结果摘要**：成功数、跳过数、回滚情况、以及 `undo` 提示（`Run "beaver undo <short-id>" to revert`）。
- **确认方式**：TTY 交互确认（`medium` 以上必须显式 `[y/N]`，默认 `N`）；Non-TTY `--yes` 仅放行 `low`。
- **退出码**：`0` 全部执行成功（或 `--plan` 成功、或无事可做）；`11` 部分执行（含 `--yes` 跳过 `medium` 项，或部分项失败）；`1` 执行失败（含新 shell 验证失败并触发自动回滚）；`2` 参数/Non-TTY 缺少 `--yes`。
- **命令边界**：`fix` **只做规则确定的安全修复**；用户想删 `active` 或 `! review` 的单元，必须去 `beaver remove`。

---

### 卡片 5：`beaver remove <cmd>`
- **用户场景**：用户明确想卸载某个命令的特定安装单元（例如“我想把 Homebrew 装的 `python3` 删掉，只留系统或另一个”，或者“我要卸载 `gemini` 的所有副本”）。
- **默认行为**：
  - **执行前重新扫描 `<cmd>` 的所有单元**，标注每个单元的 `active/shadowed` 状态、连带命令（如删 `node` 会一起删 `npm`）、以及风险等级（`shadowed` 无连带 = `medium`；`active` 或有连带命令或 `pkg`/`manual` = `high`）。
  - **TTY**：展示单元选择列表（若指定了 `--unit <id>` 或 `--all` 则跳过选择直接展示待删预览与连带影响），要求用户显式确认（`high` 风险需输入命令名或明确确认）。
  - **Non-TTY**：
    - 必须指定 `--unit <id>` 或 `--all`，否则报错退出 `2`。
    - 带 `--plan` 仅预览。
    - 带 `--yes` 可执行 `medium` 风险；若目标为 `high` 风险（`active` 单元或存在连带命令），**必须额外传 `--force`** 才允许非交互执行。
- **输出结构（结论在前）**：
  1. **顶行结论**：目标单元、当前状态（`active` / `shadowed`）、风险等级（`medium` / `high`）、连带影响的命令列表。
  2. **执行命令预览**：将要调用的底层卸载命令（如 `brew uninstall ...` / `npm uninstall -g ...`）。
  3. **执行结果**：卸载状态 + `undo` 提示（若底层来源支持记录恢复信息）。
- **确认方式**：TTY 必须确认；Non-TTY 需 `--yes`，`high` 风险需 `--yes --force`。
- **退出码**：`0` 成功；`1` 命令未找到或卸载失败；`2` 参数缺失或高风险缺少 `--force`；`11` `--all` 时部分单元卸载失败。
- **命令边界**：`remove` 永远需要“目标明确（交互选或 `--unit`/`--all`）”，**不自动帮你挑多余副本**（那是 `fix` 的事）。

---

### 卡片 6：`beaver upgrade [<name>...]`
- **用户场景**：用户想看看哪些已安装工具有新版本，并安全地批量或选择性升级（避开 `mas` 等可能需要 sudo 的来源，默认不自动跨大版本）。
- **默认行为**：
  - 联网查询各包管理器（`brew`, `brew cask`, `npm` 全局等）过期列表（支持本地短缓存，`--refresh` 强制刷新）；明确标注被策略排除的来源（如 `mas`）。
  - **TTY（默认）**：打印可用更新分组表（`✓ Upgradable` 为 patch/minor 且默认勾选；`! Major updates` 默认不勾选），进入交互式勾选与确认流程；若指定 `<name>...`，则仅过滤对应包进入确认。
  - **`--plan`（TTY / Non-TTY 均适用）**：只读输出可升级清单（等价于原 `outdated`），支持 `--all` 和 `--json`。
  - **Non-TTY（无 `--plan`）**：必须带 `--yes` 才执行；无 `--yes` 报 exit `2`。带 `--yes` 时**只升级 patch/minor**，不升级 major（除非用户在 `<name>...` 中显式点名该包）。
- **输出结构（结论在前）**：
  1. **顶行结论**：`42 updates available (40 patch/minor, 2 major) · mas skipped`（若无更新：`All tools are up to date`）。
  2. **分组清单**：`✓ Upgradable`（编号、包名、来源、旧版本 → 新版本）与 `! Major updates`。
  3. **执行结果**：成功/失败汇总 + `undo` 提示。
- **确认方式**：TTY 交互勾选 + 确认；Non-TTY 需 `--yes`。
- **退出码**：`0` 成功（或 `--plan` 成功、或无更新）；`11` 部分包升级失败或来源查询部分失败；`1` 全部失败/网络错误；`2` 用法错误或 Non-TTY 缺少 `--yes`/`--plan`。
- **命令边界**：唯一会访问外部包管理器更新源的命令；绝不触发 `sudo`。

---

### 卡片 7：`beaver undo [<id>]`
- **用户场景**：用户刚执行完 `fix`、`remove` 或 `upgrade`，发现某个工具行为异常或误删了配置，想查看最近操作并回滚到执行前状态。
- **默认行为**：
  - **`--list`（TTY / Non-TTY）**：只读列出操作历史（支持 `--json`），不触发任何回滚。
  - **TTY（无 `<id>`）**：展示最近操作记录（编号、8 位短 ID、时间、状态 `done`/`undone`、动作与目标），让用户选择要回滚的条目（默认不选中，按 `q`/空回车安全退出）；选定后展示回滚预览并二次确认。
  - **指定 `<id>`（支持 8 位短前缀或 `last`）**：检查该条记录是否可逆（例如 `undone` 状态不可重复回滚），展示回滚计划与风险；TTY 下确认，Non-TTY 下需 `--yes`（`--plan` 只预览）。
- **输出结构（结论在前）**：
  1. **列表模式**：最近操作倒序表（短 ID、时间、状态、动作摘要、受影响目标）。
  2. **回滚模式**：先报 `Undo plan: <action> -> <restore action> (risk: <level>)`，执行后报恢复结果与新 shell 验证状态（如恢复 rc 文件）。
- **确认方式**：TTY 必须确认；Non-TTY 需指定 `<id>` 且带 `--yes`。
- **退出码**：`0` 成功；`1` 记录不存在、已 `undone`、或回滚失败；`2` Non-TTY 未传 `<id>` 或缺少 `--yes`。
- **命令边界**：只回滚 `beaver` 自身 `history` 中记录的操作，不干预外部手动执行的命令。

---

## 三、每条命令的行为测试清单（Behavior Test Checklist）

> 所有测试均基于 `testdata/` 构造的隔离 `HOME` / `PATH` 与 mock 工具桩（不依赖本机真实状态，不跑真实被扫描程序）。

### 1. `beaver`（无参数） & `beaver list`
- **退出码矩阵**：0 问题返回 `0`；存在断链或多余副本返回 `10`；某个来源扫描器异常（如 mock `brew` 返回错误）但其他来源正常时，返回 `11`（partial）而非直接崩掉；`beaver list` 在存在 findings 时仍返回 `0`。
- **多副本与遮蔽判定**：同一命令同时存在于 `nvm`、`brew`、`pip-script` 时，验证 `active` 严格匹配假 `PATH` 的最前命中项，其余标记 `shadowed`。
- **安全红线**：将某个可疑二进制设为无执行权限或输出恶意副作用脚本，验证扫描过程**从未执行**被扫描的二进制文件。
- **JSON 契约**：`--json` 输出合法 JSON，且错误/警告信息不混入 `stdout`（走 `stderr`）。

### 2. `beaver why <cmd>`
- **正常溯源**：存在 3 份副本时，输出顺序与假 `PATH` 顺序一致；连带命令（如 `node` 单元附带 `npm`）准确归属到对应单元。
- **不存在的命令**：查询不存在的 `<cmd>` 返回退出码 `1`，不崩溃。
- **`--trace-shell` 边界**：rc 文件中存在注释掉的行、多行拼接、`export PATH=...` 与条件判断时，能准确命中有效行号，忽略已注释行。

### 3. `beaver fix [<cmd>]`
- **执行前重扫（防 TOCTOU）**：在 `--plan` 之后、正式执行之前，在假环境里手动删掉一个断链或新增一个冲突，验证 `fix` 执行时会重新扫描并按最新状态处理（不会盲目按旧计划报错）。
- **rc 文件修改与自动回滚**：
  - 正常场景：失效 PATH 行被注释而非硬删除，新 shell 验证通过，写入 `history`。
  - 失败场景：mock 新 shell 验证返回非零（模拟语法破坏或关键 PATH 丢失），验证**自动回滚** rc 文件到修改前字节完全一致的状态，并返回错误码 `1`。
- **断链移至废纸篓**：断链被移入假 Trash 目录（而非 `rm -rf` 永久删除），且不误删目标存在的有效软链。
- **Non-TTY 风险门禁**：Non-TTY 下不带 `--yes` 返回 `2`；带 `--yes` 时执行 `low` 风险（断链、低风险 PATH），**跳过** `medium` 风险（多余单元）并返回 `11`。
- **作用域过滤**：`beaver fix <cmd>` 只处理 `<cmd>` 相关项，不动其他命令或无关断链；`--only links` 只处理断链。

### 4. `beaver remove <cmd>`
- **风险分级门禁（Non-TTY）**：
  - 卸载 `shadowed` 无连带单元（`medium`）：`--unit <id> --yes` 成功。
  - 卸载 `active` 单元或带连带命令的单元（`high`）：仅传 `--unit <id> --yes` **必须被拒绝**（返回 `2`），必须同时传 `--force` 才执行。
- **连带影响与不存在的单元**：传入不存在的 `--unit` 返回 `1`；`--all` 时若其中 1 个单元卸载失败、其余成功，返回 `11` 且 `history` 仅记录实际成功的部分。
- **可撤销性记录**：卸载前记录足够的元数据（如包名、版本、来源前缀）到 `history`，确保后续 `undo` 可用。

### 5. `beaver upgrade [<name>...]`
- **版本策略边界**：mock 输出包含 patch、minor、major 三类更新以及 `mas` 来源。
  - 验证 `mas` 被跳过不执行（且不用 `sudo`）。
  - Non-TTY `--yes` 只升级 patch/minor，**不升级 major**。
  - 指定 `beaver upgrade <major-pkg> --yes` 时允许升级该指定包。
- **Non-TTY 防护**：无 `--plan` 且无 `--yes` 时直接返回 `2`，不卡在 stdin 等待。
- **部分失败与缓存**：多个包升级时 1 个失败、其余成功，返回 `11`；验证 `--refresh` 会绕过缓存重新拉取，未加 `--refresh` 在缓存有效期内不重复调用底层查询。

### 6. `beaver undo [<id>]`
- **空历史 / 无效 ID / 重复回滚**：历史为空时友好提示并正常退出 `0`；传入不存在的 ID 返回 `1`；对状态已为 `undone` 的记录再次 `undo` 必须拒绝并返回 `1`。
- **短前缀歧义**：当两个历史 ID 共享同一短前缀时，报错提示歧义（`1` 或 `2`）而非随机挑一条执行。
- **各类型操作回滚闭环**：
  - `rc-disable-line` 回滚：恢复被注释的 PATH 行，并经过新 shell 验证。
  - 断链移至废纸篓回滚：从假 Trash 恢复软链到原路径（原路径若已被占用则报错不覆盖）。
  - 包卸载/升级回滚：调用对应包管理器恢复原版本，若原版本已不可获取则明确报错（`1`）而不静默成功。
- **Non-TTY 防护**：不传 `<id>` 或不传 `--yes` 时拒绝执行（`2`）；`--list --json` 可正常输出。

---

## 四、我们俩还需要对齐的分歧点

1. **隐藏别名策略（`doctor` / `clean` / `outdated`）**：
   - 我的建议是**主帮助只列 6 条核心命令**，但把 `doctor`（映射到 `beaver`）、`clean`（映射到 `beaver fix --only links,path`）、`outdated`（映射到 `beaver upgrade --plan`）保留为**隐藏别名**或友好纠错提示。如果你更倾向于彻底砍掉别名、保持代码零历史包袱，我们可以把 `clean`/`outdated` 改成仅输出一句引导提示（`Did you mean "beaver fix --only links,path"?`）。
2. **`beaver fix --yes` 在跳过 `medium` 项时的退出码**：
   - 草案只写了 `--yes` 非交互只做 `low` 风险。我建议当计划中存在 `medium` 项被 `--yes` 跳过时，返回 `11`（partial），这样自动化脚本能感知“环境并未完全清理干净，还有需要人工确认的项”；如果更希望“按策略成功执行了所有允许的项就算 `0`”，这点需要对齐。
3. **`beaver list` 是否还保留 `Multiple units` 摘要**：
   - 现真机输出里 `list` 和 `doctor` 的上半部分几乎一模一样。我建议 `list` 彻底专注在“工具与来源盘点”，只保留轻量标记；如果用户就是习惯在 `list` 里顺便看冲突，那 `list` 和无参数 `beaver` 的界限会再次模糊。
4. **`beaver why` 查询不到命令时的退出码**：
   - 按 `which` 习惯应返回 `1`（未找到），还是按“查询本身成功执行，只是结果为 0 条”返回 `0`？建议对齐为 `1`（方便脚本判断某命令是否被 Beaver 发现）。
