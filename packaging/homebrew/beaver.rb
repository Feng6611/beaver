# frozen_string_literal: true

class Beaver < Formula
  desc "Find CLI tools across sources, and manage Homebrew, nvm, npm, and PATH"
  homepage "https://github.com/Feng6611/beaver"
  url "https://github.com/Feng6611/beaver/archive/refs/tags/v0.2.0.tar.gz"
  sha256 "749540fd9ac95a89730ff62651c4856a46ea93025ae67af14464fb045a93a18a"
  license "MIT"

  depends_on "go" => :build

  def install
    system "go", "build", *std_go_args(ldflags: "-s -w -X github.com/Feng6611/beaver/internal/report.Version=v#{version}"), "./cmd/beaver"
    generate_completions_from_executable(bin/"beaver", "completion")
  end

  test do
    assert_equal "beaver v#{version}\n", shell_output("#{bin}/beaver --version")
    assert_match "#compdef beaver", shell_output("#{bin}/beaver completion zsh")
  end
end
