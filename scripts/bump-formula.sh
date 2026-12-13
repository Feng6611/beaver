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
trap 'rm -f "$archive" "$checksum"' EXIT
curl -fsSL "$url" -o "$archive"
curl -fsSL "${url}.sha256" -o "$checksum"
expected=$(awk 'NR == 1 {print $1}' "$checksum")
sha=$(shasum -a 256 "$archive" | awk '{print $1}')
if [[ ! $expected =~ ^[[:xdigit:]]{64}$ || $sha != "$expected" ]]; then
  echo "Release asset SHA-256 mismatch" >&2
  exit 1
fi
sed -i '' -E "s|^  url \".*\"|  url \"${url}\"|; s|^  version \".*\"|  version \"${version}\"|; s|^  sha256 \".*\"|  sha256 \"${sha}\"|" "$formula"
if [[ $# -eq 2 ]]; then
  mkdir -p "$2/Formula"
  cp "$formula" "$2/Formula/beaver.rb"
fi
printf 'SHA-256: %s\n' "$sha"
