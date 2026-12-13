# 发布

1. 更新 `CHANGELOG.md`，写入版本号和日期，并提交变更。
2. 创建并推送 `vX.Y.Z` 标签。CI 会构建并发布 universal tarball 和校验文件，然后更新 Homebrew tap。

首次配置：创建一个 fine-grained GitHub token，仅授权仓库 `Feng6611/homebrew-tap`，权限设为 Contents: Read and write；将其保存为 `Feng6611/beaver` 仓库的 secret `HOMEBREW_TAP_TOKEN`。如果 secret 为空，发布仍会完成，但 CI 会警告并跳过 tap 更新。

手动备用：运行 `scripts/bump-formula.sh X.Y.Z ../homebrew-tap`，它会下载并校验发布资源、更新本地模板和 tap 公式；然后在 tap 仓库提交并推送公式。
