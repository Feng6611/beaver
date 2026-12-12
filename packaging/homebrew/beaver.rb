class Beaver < Formula
  desc "Find CLI tools across sources, and manage Homebrew, nvm, npm, and PATH"
  homepage "https://github.com/Feng6611/beaver"
  # Replace the URL, version, and SHA-256 with the source release values.
  url "https://example.invalid/beaver-v0.0.0.tar.gz"
  version "0.0.0"
  sha256 "0000000000000000000000000000000000000000000000000000000000000000"
  license "MIT"

  depends_on "go" => :build

  def install
    system "go", "build", "-ldflags", "-X github.com/Feng6611/beaver/internal/report.Version=v#{version}",
           "-o", bin/"beaver", "./cmd/beaver"

    (bash_completion/"beaver").write Utils.safe_popen_read(bin/"beaver", "completion", "bash")
    (zsh_completion/"_beaver").write Utils.safe_popen_read(bin/"beaver", "completion", "zsh")
    (fish_completion/"beaver.fish").write Utils.safe_popen_read(bin/"beaver", "completion", "fish")
  end

  test do
    assert_match "beaver v#{version}", shell_output("#{bin}/beaver --version")
  end
end
