# frozen_string_literal: true

class Beaver < Formula
  desc "Find CLI tools across sources, and manage Homebrew, nvm, npm, and PATH"
  homepage "https://github.com/Feng6611/beaver"
  url "https://github.com/Feng6611/beaver/releases/download/v0.2.1/beaver_darwin_universal.tar.gz"
  version "0.2.1"
  sha256 "fc0382e4d86491229935ea0120a2755dea84d6004731c95b5fb47f24a6c3b7e7"
  license "MIT"

  depends_on :macos

  def install
    bin.install "beaver"
    generate_completions_from_executable(bin/"beaver", "completion")
  end

  test do
    assert_equal "beaver v#{version}\n", shell_output("#{bin}/beaver --version")
    assert_match "#compdef beaver", shell_output("#{bin}/beaver completion zsh")
  end
end
