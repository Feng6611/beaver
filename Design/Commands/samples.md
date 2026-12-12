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
