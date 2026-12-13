# frozen_string_literal: true

class Beaver < Formula
  desc "Find CLI tools across sources, and manage Homebrew, nvm, npm, and PATH"
  homepage "https://github.com/Feng6611/beaver"
  url "https://github.com/Feng6611/beaver/archive/refs/tags/v0.2.0.tar.gz"
  sha256 "0000000000000000000000000000000000000000000000000000000000000000"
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
