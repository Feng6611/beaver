#!/bin/bash
set -euo pipefail

if [[ $# -lt 1 || $# -gt 2 || ! $1 =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
  echo "Usage: $0 X.Y.Z [tap-checkout]" >&2
  exit 1
fi

version=$1
root=$(cd "$(dirname "$0")/.." && pwd)
formula="$root/packaging/homebrew/beaver.rb"
url="https://github.com/Feng6611/beaver/releases/download/v${version}/beaver_darwin_universal.tar.gz"
archive=$(mktemp)
checksum=$(mktemp)
bottle=$(mktemp)
trap 'rm -f "$archive" "$checksum" "$bottle"' EXIT
curl --max-time 120 --retry 3 -fsSL "$url" -o "$archive"
curl --max-time 120 --retry 3 -fsSL "${url}.sha256" -o "$checksum"
expected=$(awk 'NR == 1 {print $1}' "$checksum")
sha=$(shasum -a 256 "$archive" | awk '{print $1}')
if [[ ! $expected =~ ^[[:xdigit:]]{64}$ || $sha != "$expected" ]]; then
  echo "Release asset SHA-256 mismatch" >&2
  exit 1
fi
"$root/scripts/render-formula.sh" "$version" "$sha" "$formula"
if [[ $# -eq 2 ]]; then
  if ! curl --max-time 120 --retry 3 -fsSL "${url%/*}/beaver-${version}.all.bottle.tar.gz" -o "$bottle"; then
    echo "v${version} has no Homebrew bottle; run the Homebrew workflow for this tag first" >&2
    exit 1
  fi
  mkdir -p "$2/Formula"
  "$root/scripts/render-formula.sh" "$version" "$sha" "$2/Formula/beaver.rb" \
    "$(shasum -a 256 "$bottle" | awk '{print $1}')"
fi
printf 'SHA-256: %s\n' "$sha"
