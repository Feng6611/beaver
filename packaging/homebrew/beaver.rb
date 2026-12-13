# frozen_string_literal: true

class Beaver < Formula
  desc "Find CLI tools across sources, and manage Homebrew, nvm, npm, and PATH"
  homepage "https://github.com/Feng6611/beaver"
  url "https://github.com/Feng6611/beaver/archive/refs/tags/v0.2.1.tar.gz"
  sha256 "a5ec7c64c922d17f466d4d72719331ad45f42ed45f21e3471d8721113ab13116"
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
