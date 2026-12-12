# 产品化设计（v0.2 → 首个公开版）

名字已定 **Beaver**（命令 `beaver`）。定位：先找出 Mac 上有哪些命令行工具（每个几份、从哪来、哪份在用），再做管理：删除、清理、升级、修复。磁盘缓存与日志归 Mole，不做。

本文是主 agent 的设计；实现交 Codex，所有用户可见文字交 Gemini（`internal/report/messages.go` 里先放 `TODO_` 占位）。

## 1. 现状盘点

已完成：list / why / doctor / fix / remove / outdated / upgrade / update / history / undo，统一执行出口与写白名单、执行前重扫、可撤销，真机验收通过。

缺口：

| 类别 | 缺口 | 处理 |
|---|---|---|
| 命名 | 二进制、模块路径、数据目录、rc 标记、文案都叫 muster | §2 改名 |
| 功能 | 用户定义的“清理”没有独立入口：PATH 目录里的断链、rc 里指向已不存在目录的 PATH 行 | §3 `clean` |
| 可用性 | 子命令 `--help` 只打全局用法；无 shell 补全 | §4 |
| 发布 | 无 README、LICENSE、CHANGELOG；无 CI；无 release 构建；无 Homebrew formula；版本号写死 | §5 |
| 文档 | JSON 输出无公开 schema 说明 | §4 |

## 2. 改名（muster → beaver）

- 二进制 `beaver`，目录 `cmd/beaver`，模块 `github.com/Feng6611/beaver`。
- 数据目录 `~/Library/Application Support/beaver/`。启动时若旧目录 `.../muster/` 存在且新目录不存在，原子改名迁移；两者都在则只读新目录。
- rc 标记新写 `# beaver: disabled ...`；**读取与 undo 同时认旧前缀 `# muster: disabled`**（本机 `.zshrc` 已有旧标记）。
- `Docs/` 与 `AGENTS.md` 里的产品名同步改；`Design/Brand/` 历史文件不改。
- 文案里只是产品名替换，不改其他措辞。

## 3. `beaver clean`

只处理“工具留下、已经失效”的东西，全部可撤销：

| 对象 | 判定 | 动作 |
|---|---|---|
| PATH 目录中的断链 | 软链目标不存在，且链接不属于任何包管理器的记录（brew/npm 管的交给它们自己的 cleanup，只提示命令） | 移到 `~/.Trash`（trash-path） |
| rc 中的 PATH 行 | 加入的目录不存在 | rc-disable-line（同 fix 的规则与新 shell 验证） |
| 系统 PATH 来源（/etc/paths、/etc/paths.d） | 目录不存在 | 只报告，不改（需要 sudo） |

- `beaver clean --plan [--json]` 与 `beaver clean [--yes]`，确认与风险分级同 fix。
- `/usr/local/bin`、`/opt/homebrew/bin` 下的断链若是 brew 的，Next 提示 `brew cleanup`，不自己删。
- doctor 的发现与 clean 计划共用同一判定（与 fix 和 doctor 共用单元判定一样）。

## 4. 可用性

- `beaver <cmd> --help` / `-h`：只打该命令的用法与一句说明。
- `beaver completion zsh|bash|fish`：输出补全脚本（子命令、flag；`why`/`remove` 的参数补全可取 `list --json` 的命令名，但不得在补全时扫描超过 1 秒，否则只补子命令）。
- 版本号由 `-ldflags "-X .../report.Version=..."` 注入，默认 `dev`。
- `Docs/JSON.md`：各命令 `--json` 的顶层字段与 `schema` 版本号，承诺只增不改。

## 5. 发布

- `LICENSE`：MIT（与 Mole 一致；待用户确认）。
- `CHANGELOG.md`：从 0.1.0 起。
- `.github/workflows/ci.yml`：macos-latest，`make vet test`。
- `.github/workflows/release.yml`：tag 触发，构建 darwin arm64 + amd64，`lipo` 合成 universal，打 tar.gz 与 sha256，挂 GitHub Release。签名与公证暂不做（brew formula 从源码构建，不受 Gatekeeper 影响）。
- `packaging/homebrew/beaver.rb`：从源码构建的 formula 模板（`depends_on "go" => :build`），安装补全。发布到 tap 由用户决定。
- 不建远程仓库、不推送、不发布：这些都要用户确认后再做。
- README 由 Gemini 写（含安装、30 秒上手、命令表、安全承诺、和 Mole 的分工、隐私：除调用各包管理器自身外不联网、无遥测）。

## 6. 验收

- `make vet test build` 通过；golden 更新。
- 用本机旧 `# muster:` 标记做一次 `beaver undo` 的单测（假 HOME）。
- `beaver clean --plan` 在 testdata 假 HOME 上覆盖三类对象；真机只跑 `--plan`。
- 新增的用户可见字符串全部是 `TODO_` 占位，由主 agent 交 Gemini 后合并。
