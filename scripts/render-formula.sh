#!/bin/bash
set -euo pipefail

if [[ $# -ne 3 || ! $1 =~ ^[0-9A-Za-z][0-9A-Za-z.+-]*$ || ! $2 =~ ^[[:xdigit:]]{64}$ ]]; then
  echo "Usage: $0 <version-without-v> <sha256> <out-path>" >&2
  exit 1
fi

root=$(cd "$(dirname "$0")/.." && pwd)
ruby - "$root/packaging/homebrew/beaver.rb" "$1" "$2" "$3" <<'RUBY'
template, version, sha, output = ARGV
formula = File.read(template)
url = "https://github.com/Feng6611/beaver/releases/download/v#{version}/beaver_darwin_universal.tar.gz"
{ "url" => url, "version" => version, "sha256" => sha }.each do |key, value|
  count = formula.gsub!(/^  #{key} "[^"]*"$/, "  #{key} \"#{value}\"")
  abort "Missing #{key} in formula template" unless count
end
File.write(output, formula)
RUBY
