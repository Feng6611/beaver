# Brand

Status (2026-12-12): 用户拍板名字 **Beaver**，命令 `beaver`。开源 macOS CLI（Go 单二进制，Homebrew 分发）。
代码层的改名（二进制、模块 `github.com/Feng6611/beaver`、数据目录、rc 标记）按 `Docs/PRODUCT.md` §2 进行；
仓库目录暂时仍叫 `build/beaver`。读取与 undo 继续认旧前缀 `# beaver:`。
商标、域名、Homebrew 名与 GitHub 仓库名都**未核实**，见文末。

## Position

先找到这台 Mac 上有哪些命令行工具（每个几份、从哪来、哪份在用），再管理它们：删除多余副本、清理失效残留、
经原安装器升级、修复 PATH 顺序。磁盘缓存与日志归 Mole，Beaver 不做。

和 tw93/Mole 是一对：**Mole 清磁盘，Beaver 管工具。** 一个在地下打洞清垃圾，一个在水上修坝管水道，栖息地和活儿都不重叠。

核心关系（对内）：因为工具散在七八个来源、同一个名字住着好几份，所以需要一个角色巡查自己的水道，
清走枯枝、修好坝，让水只走一条道。

## Name and story

**Beaver**，来自河狸维护自己水道的习性。

河狸住在自己筑起的坝和巢里，会沿着水道巡查，把冲下来的枯枝拖走，在坝上补漏，让水位和水路保持住。
它不搬去别处，只把自己那一片水道维持好。Beaver 对一台 Mac 做的是同一件事：不装新东西，只把已经装上的工具理顺。

| 故事里 | 产品里 |
|---|---|
| 巡查自己的水道 | `beaver list`：跨 brew、nvm、npm 全局、pip、python.org、pkg 等来源合成一张总表 |
| 水只走一条道 | PATH 顺序：同名命令只有一份生效，`beaver why` 说清是哪份、为什么 |
| 清走枯枝、冲下来的杂物 | `beaver clean`：断链、指向不存在目录的 PATH 行、卸载残留 |
| 补坝上的漏 | `beaver doctor` / `beaver fix`：修 PATH 顺序与重复 |
| 换掉朽掉的木头 | `beaver outdated` / `beaver upgrade`：经原安装器升级 |
| 拆掉多余的旁支坝 | `beaver remove`：按安装单元删除多余副本，先列连带 |

Wording limits:
- 只说河狸"巡查水道、清枯枝、修坝"这类通识习性。**不要**引用"河狸听到流水声就去堵"的实验：只找到二手科普转述，
  没有原始论文，而且它说的是河狸堵声音而不是真漏点，和"只摆事实"的产品是反向隐喻。
- 不说河狸"清点"或"记账"，河狸没有这层习性。"找到"那一半由副标题和第一段讲。
- 不拿英语俚语义做文章，也不玩谐音梗。

How we chose it（写下来，免得没有新事实又重开）:
- 标准（第四轮，出候选前写定）：初中英语读者一眼会念；真实习性同时覆盖"找出"与"整理/剔除"；与 Mole 分工清楚；
  ≤6 字母，brew/系统命令/man/zsh 全空；同功能 CLI 同名为致命冲突。
- 选 Beaver 的理由：撞名最干净（brew、系统命令、man、zsh 全空，无同名 CLI）；"管理"一半最强；
  与 Mole 的地下/水上分工一句话说清；Gemini 评分第一（30）。
- Runner-up: **Collie**（边牧聚拢、分群、往一个方向赶，三层都对上；但 AltanS/collie ★1.7k 已装出同名 `collie`
  可执行文件，面向同一批 AI 编码工具用户，且 `-ie` 读音需验收）。
- Rejected: Corgi（Mac 上有 "Corgi - Terminal Manager"，形象偏萌，讲不出清点）、Sheepdog（8 字母，像品类词）、
  Ferret（只占"找到"，与 Mole 同为钻洞兽，撞 MontFerret/ferret）、Hound、Otter（故事不成立）、Herd/Herder
  （Laravel Herd 近语义）、Ant/Fox/Crow/Raven/Wren/Bee/Goose/Ranger/Beagle/Mutt/Butler（brew 已占）。
  全部记录见 `Design/Brand/2026-12-12-round4/`。
- 弱点：Beaver 讲不出"找到"。补法：副标题和第一段先说"找到"再说"管理"；README 首屏放 `beaver list` 的总表输出；
  图标里让"一条水道"可见，暗示总览。
- 已知风险：英语俚语有不雅义，发布时可能被调侃；对外文案保持平实，不接梗。

## Copy

英文对外文案由另一个 agent 交 Gemini 定稿，这里只写中文意思和占位。

| Layer | English | 中文 |
|---|---|---|
| Name | Beaver | Beaver（不译；中文语境可称"河狸"，但命令和标题只用 Beaver） |
| Subtitle / GitHub description | `TODO_GEMINI`（待 Gemini 定稿；意思：先找出 Mac 上所有命令行工具，再删除、清理、升级、修复） | 找出 Mac 上的每个命令行工具，再把它们理顺 |
| Slogan | `TODO_GEMINI`（待 Gemini 定稿；意思：让每个命令只走一条道） | 让每个命令只走一条道 |
| First paragraph | `TODO_GEMINI`（待 Gemini 定稿；意思：Beaver 把 brew、nvm、npm、pip、pkg 等来源装上的工具合成一张表，说清每个几份、从哪来、哪份在用；再按安装单元删除多余副本、清理失效残留、经原安装器升级、修复 PATH。每一步先出计划，可撤销。） | Beaver 把 brew、nvm、npm、pip、pkg 等来源装上的命令行工具合成一张表，写明每个几份、从哪来、哪份在用。然后按安装单元删除多余副本、清理失效残留、经原安装器升级、修复 PATH。每一步先出计划，都能撤销。 |
| Pairing line | `TODO_GEMINI`（待 Gemini 定稿；意思：Mole 清磁盘，Beaver 管工具） | Mole 清磁盘，Beaver 管工具 |
| Name origin | `TODO_GEMINI`（待 Gemini 定稿；意思同下） | 名字来自河狸。它沿着自己的水道巡查，拖走枯枝，补好坝，让水只走一条道。 |

Voice: 平实、短句、一句一个事实；只有 slogan 可以带一点情绪。不用营销形容词、感叹号、emoji。
英文按 `skills/writing` 单语起草，不从中文翻译；中文也按母语写，不镜像英文句式。

## Icon seed

- 用途：不是 Mac app 图标。用于 GitHub README 顶部 logo、GitHub social preview（1280×640）、未来官网 favicon。
  不需要 AppIcon.icon、Xcode 资产和菜单栏符号。
- 物件：河狸的水道。候选物件三选一：(a) 河狸本体的侧影，衔着一根削尖的木枝；(b) 整齐的木枝坝，只开一个口，
  水从那一个口流出成一条道；(c) 河狸啃出的锥形木桩/啃过的原木横在水上。一眼要说明"把乱的理成一条"。
- 质感家族：手工版画。木刻 / 麻胶版（linocut）最贴"木头"这个故事，也延续 Almond 油画、Opening Riso 的手作路线；
  不要光滑 CGI、玻璃、卡通眼睛。
- 颜色来源：河水与木头。深水青 `#1F4E5A`（地色，水道）、木枝赭金 `#C8893E`（主体）、剥了皮的白桦木 `#E8D9B5`
  （高光，留给小尺寸的亮部）、湿树皮深褐 `#3A2A1E`（描线）。图标定稿后按图标取色修正。
- 与 Mole 的关系：要像一对（都是一只干活的动物、都是工匠），但不借 Mole 的任何图形；Mole 在地下，Beaver 在水面，
  颜色走水青而不是泥土棕。
- 小尺寸（favicon 16/32 px）必须留住：深水青地上一块暖色主体的明暗对比，以及一条横穿画面的水道或木枝轮廓。
- 第一轮候选（2026-12-12，待用户选）：`Design/Brand/icon/2026-12-12-r1/`，审图结论见该目录 `review.md`。选定后本节换成 `## Icon`。

## Not verified

- 商标：USPTO、EUIPO、CNIPA 均未查（发布前由用户或律师确认）。
- 域名：beaver.com / beaver.app 已解析（被占或停放）；.dev、.sh 未查。
- Homebrew：homebrew-core 里 `beaver` formula/cask 2026-12-12 实测为空；自建 tap 名未定。
- GitHub：`Feng6611/beaver` 是否可用未查；npm `beaver` 已被占（2022 占位），如需 npm 发布要用 scoped 名。
- Mac App Store 有 "Beaver - File Manager"（Utilities，0 评分）、"Beaver: PDF Scanner & OCR"；CLI 不上商店，影响小。
- 各语言含义：英语俚语不雅义已知；德、日、中未查到问题，未系统核实。
- 读音：请用户本人念一遍做验收（Census 的教训）。
