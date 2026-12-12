你是一位资深 CLI 产品设计师。我们（Claude 和你）要一起为开源 macOS CLI **Beaver**（命令 `beaver`）定下最终的命令结构和交互设计，由我们俩共同决策，用户已授权。请认真独立思考，可以否定我的草案。

## 产品
用户定义："首先是找到有哪些命令行工具，然后做管理（删除、清理、升级、以及修复）。" 与 tw93/Mole 互补（Mole 的 `mo clean` 清磁盘缓存；Beaver 管工具）。
- 找到：合并 brew formula/cask、nvm、npm 全局包、pip 脚本、python.org Framework、pkg、MAS 等来源；每个命令名有几份副本、各属于哪个安装单元、哪份 active、哪些 shadowed、删掉一个单元会连带什么。
- 管理：按安装单元卸载多余副本；注释掉 rc 文件里重复/失效的 PATH 行（新 shell 验证、失败自动回滚）；把孤立断链移到废纸篓；按来源升级（patch/minor 默认选、major 不默认、mas 因可能 sudo 不做）；全部记 history、可 undo。
- 安全原则：只依据事实+固定规则；执行前重新扫描；风险分级 low/medium/high，medium 以上必须 TTY 确认；不用 sudo。

## 用户对这次讨论的两条要求
1. 减少命令数量，避免不好理解。
2. 每个功能都是专项设计的、好理解的，并且做过充分测试。

## 当前命令（12 条，显然太多且有重叠）
```
beaver list [--all] [--json]                 # 总表
beaver why <cmd> [--json] [--trace-shell]    # 单个命令的副本和原因
beaver doctor [--json]                       # 问题汇总 + Next
beaver fix --plan [<cmd>] [--json]           # 推荐动作计划（多余单元 + rc PATH 行）
beaver fix [--yes]                           # 执行推荐计划
beaver remove <cmd> [--unit <id> | --all] [--force] [--yes]   # 删某命令的单元（默认只删多余的）
beaver clean --plan | [--yes]                # 孤立断链 + 失效 PATH 行（新加）
beaver outdated [--all] [--json] [--refresh] # 列可升级
beaver upgrade --plan | --apply [--only <name>...] [--yes]   # 非交互升级
beaver update                                # 交互式升级（编号勾选）
beaver history [--json]
beaver undo [<id>] [--yes]
beaver completion zsh|bash|fish
```
真机输出样例见下方（家目录已替换为 ~）。

## Claude 的草案（供你批评）
- `beaver`（无参数）：概览 = 现在的 doctor（发现的问题 + 下一步命令），取代 doctor。
- `beaver list`：总表。
- `beaver why <cmd>`：单个命令详情。
- `beaver fix [<cmd>]`：推荐的整理动作（多余单元、PATH 行、断链都在里面，吸收 clean 和 remove 的默认行为）；TTY 下展示分组计划并逐组确认，`--plan` 只看，`--yes` 非交互只做 low 风险。
- `beaver remove <cmd>`：用户主动指定删哪一份（含 active 的那份），交互选择单元；与 fix 的区别是“我自己选” vs “按推荐”。
- `beaver upgrade [<name>...]`：吸收 outdated 与 update；TTY 下交互勾选，`--plan` 只列，`--yes` 非交互按默认策略。
- `beaver undo [<id>]`：无参数时列出最近操作供选择（吸收 history）；`--json` 给脚本。
- `completion` 保留但不在主帮助里突出。
→ 6 条主命令 + 无参数概览。

## 请你回答
1. 独立给出你认为最好的命令集合（名字、每条一句话职责、主要 flag），并说明与我的草案差异及理由。特别判断：无参数行为应是什么；doctor 要不要保留名字；remove 与 fix 是否应合并；upgrade 的交互默认是否合理；history 并进 undo 是否好理解；clean 并入 fix 后用户还能否找到“清理”。
2. 为每条命令写“专项设计”卡片：用户场景、默认行为（TTY / 非 TTY）、输出结构（结论在前）、确认方式、退出码、与其他命令的边界。
3. 每条命令必须覆盖的测试清单（行为测试，不是文案测试），包括边界与失败场景。
4. 你认为我们俩还需要对齐的分歧点。

用中文回答，结构清晰，不要写代码。
### beaver list
```
list                                                                          1957 tools · by source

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

  Sources
    app-bundle 5 · brew cask 1 · brew 1216 · manual 117 · npm 44 · nvm 3 · pip-script 57 · pkg 1 · system 1189
  --all to expand
```
### beaver why node
```
Usage:
  beaver list [--all] [--json]
  beaver why <cmd> [--json] [--trace-shell]
  beaver doctor [--json]
  beaver fix --plan [<cmd>] [--json]
  beaver fix [--yes]
  beaver remove <cmd> [--unit <id> | --all] [--force] [--yes]
  beaver outdated [--all] [--json] [--refresh]
  beaver upgrade --plan | --apply [--only <name>...] [--yes]
  beaver update
  beaver history [--json]
  beaver undo [<id>] [--yes]
  beaver --version | --help
Exit codes: 0 ok, 1 error, 2 usage, 10 findings, 11 partial.
```
### beaver doctor
```
doctor                                                                    56 findings · 1957 scanned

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
    ! ~/.local/bin/hermes  Broken link  ~/.hermes/hermes-agent/venv/bin/hermes
    ! ~/.local/bin/paseo  Broken link  /Applications/Paseo.app/Contents/Resources/bin/paseo
    ! ~/.codeium/windsurf/bin/windsurf  Broken link  /Applications/Windsurf.app/Contents/Resources/app/bin/windsurf
    ! ~/.nvm/versions/node/v22.22.1/bin/gws  Broken link  ~/.nvm/versions/node/v22.22.1/lib/node_modules/@googleworkspace/cli/run.js
    ! /usr/local/bin/browse-now  Broken link  /Applications/Nowledge Mem.app/Contents/Resources/_up_/python-standalone/browse-now-wrapper
    ! /usr/local/bin/com.docker.cli  Broken link  /Applications/Docker.app/Contents/Resources/bin/com.docker.cli
    ! /usr/local/bin/docker  Broken link  /Applications/Docker.app/Contents/Resources/bin/docker
    ! /usr/local/bin/docker-compose  Broken link  /Applications/Docker.app/Contents/Resources/bin/docker-compose
    ! /usr/local/bin/docker-compose-v1  Broken link  /Applications/Docker.app/Contents/Resources/bin/docker-compose-v1/docker-compose
    ! /usr/local/bin/docker-credential-desktop  Broken link  /Applications/Docker.app/Contents/Resources/bin/docker-credential-desktop
    ! /usr/local/bin/dock…credential-ecr-login  Broken link  /Applications/Docker.app/Contents/Resources/bin/docker-credential-ecr-login
    ! /usr/local/bin/dock…edential-osxkeychain  Broken link  /Applications/Docker.app/Contents/Resources/bin/docker-credential-osxkeychain
    ! /usr/local/bin/docker-index  Broken link  /Applications/Docker.app/Contents/Resources/bin/docker-index
    ! /usr/local/bin/hub-tool  Broken link  /Applications/Docker.app/Contents/Resources/bin/hub-tool
    ! /usr/local/bin/kubectl  Broken link  /Applications/Docker.app/Contents/Resources/bin/kubectl
    ! /usr/local/bin/kubectl.docker  Broken link  /Applications/Docker.app/Contents/Resources/bin/kubectl
    ! /usr/local/bin/nmem  Broken link  /Applications/Nowledge Mem.app/Contents/Resources/_up_/python-standalone/nmem-wrapper
    ! /usr/local/bin/ollama  Broken link  /Applications/Ollama.app/Contents/Resources/ollama
    ! /usr/local/bin/trae  Broken link  /Applications/Trae.app/Contents/Resources/app/bin/marscode
    ! /usr/local/bin/vpnkit  Broken link  /Applications/Docker.app/Contents/Resources/bin/com.docker.vpnkit
    ! ~/.nvm/versions/nod…/bin/.codex-ZTiYg0dQ  Broken link  ~/.nvm/versions/node/v20.9.0/lib/node_modules/@openai/codex/bin/codex.js
    · ~/.local/bin  fixed (new shell)
    · /usr/bin/python  fixed (new shell)
    · 1 missing system paths  (--verbose to list)

  Next:  beaver fix --plan  ·  beaver why <cmd>
```
### beaver fix --plan
```
Usage:
  beaver list [--all] [--json]
  beaver why <cmd> [--json] [--trace-shell]
  beaver doctor [--json]
  beaver fix --plan [<cmd>] [--json]
  beaver fix [--yes]
  beaver remove <cmd> [--unit <id> | --all] [--force] [--yes]
  beaver outdated [--all] [--json] [--refresh]
  beaver upgrade --plan | --apply [--only <name>...] [--yes]
  beaver update
  beaver history [--json]
  beaver undo [<id>] [--yes]
  beaver --version | --help
Exit codes: 0 ok, 1 error, 2 usage, 10 findings, 11 partial.
```
### beaver outdated
```
Available updates
  ✓ Upgradable
     1  ·    @anthropic-ai/claude-code  npm                 2.1.295 → 2.1.346
     2  ·    @getpaseo/cli              npm                 0.18.0 → 0.21.1
     3  ·    @google/gemini-cli         npm (node 20.9.0)   0.10.0 → 0.73.0
     4  ·    @google/gemini-cli         npm (node 22.22.1)  0.39.1 → 0.73.0
     5  ·    @larksuite/cli             npm                 1.0.96 → 1.0.101
     6  ·    @openai/codex              npm                 0.170.0 → 0.177.3
     7  ·    @zed-industries/codex-acp  npm                 0.10.0 → 0.16.0
     8  ·    ast-grep                   brew                0.41.1 → 0.51.3
     9  ·    bb-browser                 npm                 0.10.1 → 0.14.2
    10  ·    exa-mcp-server             npm                 3.0.5 → 3.5.1
    11  ·    fd                         brew                10.4.2 → 10.5.2
    12  ·    firecrawl-mcp              npm                 3.3.6 → 3.43.1
    13  ·    fzf                        brew                0.70.0 → 0.75.0
    14  ·    gh                         brew                2.88.0 → 2.106.1
    15  ·    git-delta                  brew                0.18.2_3 → 0.23.0
    16  ·    gnupg                      brew                2.4.7 → 2.5.24_1
    17  ·    go                         brew                1.27.4 → 1.27.5
    18  ·    hugo                       brew                0.115.4 → 0.171.2
    19  ·    just                       brew                1.46.0 → 1.59.0
    20  ·    libgit2                    brew                1.9.2_1 → 1.9.7_3
    21  ·    libidn2                    brew                2.3.7 → 2.3.8
    22  ·    librsvg                    brew                2.62.1 → 2.63.4_1
    23  ·    lunarbar                   brew cask           1.9.0 → 1.10.1
    24  ·    mcp-remote                 npm                 0.1.29 → 0.18.3
    25  ·    mupdf                      brew                1.25.2_2 → 1.28.7
    26  ·    obsidian-file              npm                 3.0.3 → 3.1.0
    27  ·    pandoc                     brew                3.6.1 → 3.14
    28  ·    pango                      brew                1.57.1 → 1.59.0
    29  ·    pipx                       brew                1.7.1_1 → 1.19.3
    30  ·    python@3.10                brew                3.10.16 → 3.10.22_1
    31  ·    python@3.11                brew                3.11.11 → 3.11.18
    32  ·    python@3.12                brew                3.12.8 → 3.12.16
    33  ·    rust                       brew                1.84.0 → 1.100.1
    34  ·    terser                     npm                 5.39.0 → 5.51.4
    35  ·    tesseract                  brew                5.5.0 → 5.5.5
    36  ·    uv                         brew                0.10.9 → 0.13.13
    37  ·    v2ray                      brew                5.28.0 → 5.53.0
    38  ·    watchexec                  brew                2.5.0 → 2.8.0
    39  ·    wget                       brew                1.25.0 → 1.25.0_2
    40  ·    yq                         brew                4.52.4 → 4.54.3
  ! Major updates
    41  ·    @fission-ai/openspec       npm                 1.2.0 → 2.4.0
    42  ·    @raycast/api               npm                 1.87.5 → 2.16.2
```
### beaver upgrade --plan
```
Usage:
  beaver list [--all] [--json]
  beaver why <cmd> [--json] [--trace-shell]
  beaver doctor [--json]
  beaver fix --plan [<cmd>] [--json]
  beaver fix [--yes]
  beaver remove <cmd> [--unit <id> | --all] [--force] [--yes]
  beaver outdated [--all] [--json] [--refresh]
  beaver upgrade --plan | --apply [--only <name>...] [--yes]
  beaver update
  beaver history [--json]
  beaver undo [<id>] [--yes]
  beaver --version | --help
Exit codes: 0 ok, 1 error, 2 usage, 10 findings, 11 partial.
```
### beaver history
```
Execution history
  a0870039cec26b83bf8d4a7716a9033f  2026-12-11T10:39:36.247577Z  done  rc-disable-line
    ↳ ~/.zshrc
  33b727a0cfcdefb72f36be8650949ad2  2026-12-11T10:39:26.762815Z  done  rc-disable-line
    ↳ ~/.zshrc
  62bef95258de5bdfdeaf8616e4043e36  2026-12-11T10:39:17.536315Z  done  rc-disable-line
    ↳ ~/.zshrc
  5d01fdeadc035787409cf7c622cc7eda  2026-12-11T10:39:07.954247Z  done  rc-disable-line
    ↳ ~/.zshrc
  5a71d1fc559d1878f4720c37f020f0c7  2026-12-11T10:38:47.029878Z  done  /opt/homebrew/bin/brew uninstall --cask claude-code
    ↳ brew-cask:claude-code · 2.1.274
  e30dcd8d8a18eb77934f93fa2885dc12  2026-12-11T02:36:07.622865Z  done  /opt/homebrew/bin/brew upgrade --formula bat
    ↳ brew-formula:/opt/homebrew/Cellar/bat · 0.26.1
  fd2efb0e6738bed374884b3ba0fad8d2  2026-12-11T02:34:39.9481Z  done  rc-disable-line
    ↳ ~/.zshrc
  0d18a038c6a4c29bc38d27ffca4f9899  2026-12-11T02:34:00.493392Z  done  rc-disable-line
    ↳ ~/.zshrc
  3cc726a49bc5786e1340e4f896b30e9e  2026-12-11T02:32:49.258817Z  done  restore-rc
    ↳ ~/.zshrc
  9989b5f4a54c02ba7127fd8aa2bcf7ed  2026-12-11T02:31:33.766631Z  undone  rc-disable-line
    ↳ ~/.zshrc
  1f6c56eb547a9bb6fadc724cf5318e12  2026-12-11T02:30:10.85032Z  done  ~/.nvm/versions/node/v20.9.0/bin/npm --prefix ~/.nvm/versions/node/v20.9.0 uninstall --global @anthropic-ai/claude-code
    ↳ npm-global:~/.nvm/versions/node/v20.9.0/lib/node_modules/@anthropic-ai/claude-code · 2.0.27
  d6be4986522cc9b8a33f54fe6bf0dfe4  2026-12-11T02:27:58.187951Z  done  ~/.nvm/versions/node/v20.9.0/bin/npm --prefix ~/.nvm/versions/node/v20.9.0 install --global @anthropic-ai/claude-code@2.0.27
    ↳ npm-global:~/.nvm/versions/node/v20.9.0/lib/node_modules/@anthropic-ai/claude-code · 2.0.27
  05fe3288189d5fca2f71fd391566f057  2026-12-11T02:27:04.404935Z  undone  ~/.nvm/versions/node/v20.9.0/bin/npm --prefix ~/.nvm/versions/node/v20.9.0 uninstall --global @anthropic-ai/claude-code
    ↳ npm-global:~/.nvm/versions/node/v20.9.0/lib/node_modules/@anthropic-ai/claude-code · 2.0.27
```
