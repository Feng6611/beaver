#!/bin/bash
# Without a bottle hash the formula has no bottle block: that form is only for
# building the bottle. The tap must always get a bottle, because Homebrew treats
# formulae without one as source builds and then requires a current Xcode.
set -euo pipefail

if [[ $# -lt 3 || $# -gt 4 || ! $1 =~ ^[0-9A-Za-z][0-9A-Za-z.+-]*$ || ! $2 =~ ^[[:xdigit:]]{64}$ ||
      ( $# -eq 4 && ! $4 =~ ^[[:xdigit:]]{64}$ ) ]]; then
  echo "Usage: $0 <version-without-v> <sha256> <out-path> [bottle-sha256]" >&2
  exit 1
fi

root=$(cd "$(dirname "$0")/.." && pwd)
ruby - "$root/packaging/homebrew/beaver.rb" "$1" "$2" "$3" "${4:-}" <<'RUBY'
template, version, sha, output, bottle_sha = ARGV
formula = File.read(template)
release = "https://github.com/Feng6611/beaver/releases/download/v#{version}"
{ "url" => "#{release}/beaver_darwin_universal.tar.gz", "version" => version, "sha256" => sha }.each do |key, value|
  count = formula.gsub!(/^  #{key} "[^"]*"$/, "  #{key} \"#{value}\"")
  abort "Missing #{key} in formula template" unless count
end
unless bottle_sha.empty?
  bottle = <<~BOTTLE.gsub(/^(?=.)/, "  ")

    bottle do
      root_url "#{release}"
      sha256 cellar: :any_skip_relocation, all: "#{bottle_sha}"
    end
  BOTTLE
  abort "Missing license in formula template" unless formula.sub!(/^  license .*\n/) { |line| line + bottle }
end
File.write(output, formula)
RUBY
