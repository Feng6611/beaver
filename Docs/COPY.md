# beaver 文案规范

> 由 Gemini 撰写（2026-12-11）。所有用户可见文字以此为准；文字修改交给 Gemini，主 agent 只核对占位符与术语一致性。

## A. `beaver` CLI 文风指南

1. **人称与语态：客观陈述，不用第一人称，少用祈使**
   - 事实与状态用第三人称/无主句（`first on PATH`、`no owner found`），不出现 `I`、`we`、`you`（除非在交互/错误提示中明确指代用户的手动操作，如 `choose manually`）。
   - 否定规则：出现 `"We found 3 copies"` 或 `"You should remove..."` 直接否决。

2. **句式与词性：标签用名词短语，结论用短句**
   - 列表行、状态标签、分组标题一律用**名词短语**或**过去分词短语**（`active`、`app-bundled`、`not a directory`、`inherited`），不加句号。
   - 提示语、警告、范围说明用**完整短句**（主谓宾清晰），句末加句号。
   - 否定规则：表格/行内标签出现完整句子（如 `"This copy is currently running."`）或末尾带句号直接否决。

3. **时态：当前状态用一般现在时，动作后果用条件/情态**
   - 扫描事实与当前解析结果用一般现在时（`runs`、`owns`、`shadows`）。
   - 卸载影响用客观动词原形或现在时（`removes`、`breaks`），不用将来时夸张推测（不用 `will destroy`）。

4. **长度上限：行内 ≤ 3 词，摘要 ≤ 8 词，单行提示 ≤ 90 字符**
   - 等级、状态、来源、路径原因标签：1–3 个词（例如 `in-use`、`takes with it`、`not a directory`）。
   - 分组标题与摘要：≤ 5 个词（例如 `Safe to remove`、`Needs your decision`）。
   - 底部说明、警告、帮助行：单行不超过 90 字符，不折行说车轱辘话。

5. **表达不确定性：划清“已查范围”与“未查范围”，绝不把“没找到”写成“不存在”**
   - 禁止使用 `safe`（无条件安全）、`unused`、`no references` 等绝对词；必须限定范围或表达保守性，如 `no refs in checked scope`、`unverified`、`not checked`。
   - 经典兜底句式直接点明边界：`No refs found (app internals, venvs, crontab not checked).`
   - 否定规则：任何出现 `"unused"`、`"safe to delete"`（无限定）或 `"no references exist"` 的文案直接否决。

6. **表达风险而不制造焦虑：说清事实与连带，不用情绪词**
   - 禁止 `danger`、`warning!`（非 `--trace-shell` 等真正执行外部代码的场景）、`critical`、`broken`、`will break your system` 等恐吓词汇。
   - 用具体影响替代形容词：写 `takes with it: pnpm, mcp-remote` 或 `used by VS Code settings.json`，让开发者自己判断；受保护项写 `protected` / `kept untouched`，不写 `DO NOT TOUCH`。

7. **命令提示格式：`Next:` 引导，命令原样可复制，不加多余标点**
   - 统一前缀 `Next:`，后接双空格，再接可直接复制执行的命令；多条命令之间用 `  ·  ` 分隔，命令本身不加引号、不加 `$` 提示符、末尾不加句号。
   - 否定规则：出现 `Run \`beaver why node\` to inspect.` 这类嵌在句子里的命令提示直接否决。

8. **术语一致性：全工具锁定同一套工程词汇**
   - 固定用词：`copy`（可执行副本）、`unit`（安装单元）、`active`（当前 PATH 生效）、`shadowed`（被遮蔽）、`off-PATH`（不在 PATH 上）、`takes with it`（连带移除）、`dry run`（仅生成计划不执行）。
   - 否定规则：混用 `binary`/`instance`/`duplicate` 指代 `copy`，或混用 `package`/`install` 指代 `unit` 时直接否决。

---

## B. `Docs/UX.md` 中 `{key}` 文案表

> 注：数量类 key 同时给出单数/复数（或单复同形）的 `%d` 格式串；`LevelNames` 等已有映射沿用既有键名。

| `{key}` | 建议常量名 | 文案 | 说明 |
|---|---|---|---|
| `{level_active}` | `LevelNames["active"]` | `active` | 固定短标签，终端 PATH 首位生效 |
| `{level_in_use}` | `LevelNames["in-use"]` | `in-use` | 固定短标签，正在运行或被引用 |
| `{level_review}` | `LevelNames["review"]` | `review` | 固定短标签，需人工决定 |
| `{level_removable}` | `LevelNames["removable"]` | `removable` | 固定短标签，已托管且所查范围内无引用 |
| `{level_protected}` | `LevelNames["protected"]` | `protected` | 固定短标签，系统保护路径 |
| `{level_app_bundled}` | `LevelNames["app-bundled"]` | `app-bundled` | 固定短标签，应用内置 |
| `{level_untouched}` | `LevelNames["untouched"]` | `untouched` | 固定短标签，plan 中明确跳过不动的项 |
| `{why_title}` | `WhyTitle` | `why` | 简洁命令标题前缀，与 `beaver why <cmd>` 呼应 |
| `{summary_copies:4}` | `SummaryCopiesSingular` / `SummaryCopiesPlural` | `%d copy` / `%d copies` | 副本总数 |
| `{summary_units:4}` | `SummaryUnitsSingular` / `SummaryUnitsPlural` | `%d unit` / `%d units` | 安装单元总数 |
| `{running}` | `RunningBadge` | `running` | 仅在进程运行中时显示，名词/状态短标签 |
| `{ref_launch_agent}` | `RefLaunchAgent` | `launchd` | 证据行前缀，简短指明来自 LaunchAgent |
| `{ref_version_file}` | `RefVersionFile` | `version file` | 证据行前缀，指明 `.nvmrc` / `.tool-versions` 等 |
| `{ch_pkg}` | `ChannelPkg` | `pkg` | 渠道短名，与 `nvm`、`brew` 等宽对齐 |
| `{takes_with_it}` | `TakesWithItLabel` | `takes with it` | 连带移除前缀（冒号由模板拼接） |
| `{other_contexts_count:3}` | `OtherContextsCount` | `%d off-PATH` | 折叠的 app 内置与未链接副本数，单复同形 |
| `{hint_all}` | `HintAll` | `--all to expand` | 通用展开提示，同时适用于 `why` 括号内与 `list` 末尾 |
| `{path_section}` | `PathSectionTitle` | `PATH sources` | `why` 底部 PATH 来源区块标题 |
| `{path_origin_inherited}` | `PathOriginInherited` | `inherited` | PATH 来源无法静态归因时的中性状态词 |
| `{not_checked_line}` | `NotCheckedLine` | `Not checked: app internals, virtualenvs, crontab, project scripts.` | 诚实划定未查边界，不制造焦虑 |
| `{next_step}` | `NextStepPrefix` | `Next:` | 统一命令提示前缀 |
| `{doctor_title}` | `DoctorTitle` | `doctor` | `beaver doctor` 标题 |
| `{summary_issues:N}` | `SummaryIssuesSingular` / `SummaryIssuesPlural` | `%d issue` / `%d issues` | 问题总数 |
| `{summary_scanned:T}` | `SummaryScanned` | `%d scanned` | 已扫描工具数，单复同形更紧凑 |
| `{section_duplicates}` | `SectionDuplicates` | `Multiple units` | 比 `Duplicates` 更准确，呼应 `unit` 术语 |
| `{n_units:3}` | `SummaryUnitsSingular` / `SummaryUnitsPlural` | `%d unit` / `%d units` | 复用 `{summary_units}` 的格式串 |
| `{can_tidy:2}` | `CanTidyCount` | `%d removable` | `✓` 后需要说明可清理数量，单复同形 |
| `{needs_decision:3}` | `NeedsDecisionCount` | `%d review` | `!` 后需要说明待决定数量，单复同形 |
| `{section_path}` | `SectionPath` | `PATH` | PATH 诊断区块标题 |
| `{path_not_a_dir}` | `PathNotADir` | `not a directory` | PATH 条目非目录（常见误把文件路径写进 PATH） |
| `{path_duplicate}` | `PathDuplicate` | `duplicate` | 后接 `×3`，只需 1 词标明重复 |
| `{path_inherited}` | `PathInherited` | `inherited` | 与 `{path_origin_inherited}` 一致 |
| `{section_updates_blocked}` | `SectionUpdatesBlocked` | `Updates blocked` | Homebrew tap 等更新受阻区块标题 |
| `{tap_untrusted}` | `TapUntrusted` | `untrusted tap` | 说明更新被拦的原因 |
| `{doctor_all_clear}` | `DoctorAllClear` | `No issues found.` | 全部无问题时的单行结束语 |
| `{list_title}` | `ListTitle` | `list` | `beaver list` 标题 |
| `{summary_tools:T}` | `SummaryToolsSingular` / `SummaryToolsPlural` | `%d tool` / `%d tools` | 工具总数 |
| `{summary_sources}` | `SummarySources` | `by source` | 右上角摘要第二段标签，与 `{summary_tools}` 搭配 |
| `{section_multi}` | `SectionMulti` | `Multiple units` | 与 `doctor` 保持同一术语 |
| `{section_sources}` | `SectionSources` | `Sources` | 来源统计区块标题 |
| `{ch_manual}` | `ChannelManual` | `manual` | 无包管理归属的手工/散装可执行文件 |
| `{ch_system}` | `ChannelSystem` | `system` | 系统自带路径 |
| `{plan_title}` | `PlanTitle` | `fix --plan` | `beaver fix --plan` 标题 |
| `{plan_note_no_execution}` | `PlanNoteNoExecution` | `dry run — nothing changed` | 明确告知只出计划不执行，降低心理负担 |
| `{group_can_do}` | `GroupCanDo` | `Safe to remove` | 第一组：可直接复制执行的移除命令 |
| `{reversible}` | `ReversibleBadge` | `reversible` | 标注可通过包管理器重装恢复，增强信任 |
| `{group_decide}` | `GroupDecide` | `Needs your decision` | 第二组：有连带或引用的单元 |
| `{reason_takes_with_it}` | `ReasonTakesWithIt` | `takes with it` | 复用连带原因短语 |
| `{reason_referenced}` | `ReasonReferenced` | `referenced by` | 后面直接跟具体引用来源（如 `VS Code settings.json`） |
| `{group_kept_count:N}` | `GroupKeptCount` | `%d kept untouched` | 第三组受保护单元计数，单复同形 |
| `{hint_verbose}` | `HintVerbose` | `--verbose to list` | 提示展开受保护单元明细 |
| `{error_prefix}` | `ErrorPrefix` | `Error:` | 通用错误行前缀 |
| `{partial_badge}` | `PartialBadge` | `partial` | 扫描不完整时标题右侧徽标 |

---
