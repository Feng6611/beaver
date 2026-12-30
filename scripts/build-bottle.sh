#!/bin/bash
# Build the Homebrew bottle for a published release. The binary is universal, so
# one "all" bottle serves every macOS version and both architectures.
set -euo pipefail

if [[ $# -ne 3 ]]; then
  echo "Usage: $0 <version-without-v> <sha256> <out-path>" >&2
  exit 1
fi

root=$(cd "$(dirname "$0")/.." && pwd)
formula=feng6611/tap/beaver
export HOMEBREW_NO_AUTO_UPDATE=1
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

brew tap-new --no-git feng6611/tap >/dev/null
"$root/scripts/render-formula.sh" "$1" "$2" "$(brew --repository feng6611/tap)/Formula/beaver.rb"
brew install --build-bottle "$formula"
brew test "$formula"
(cd "$work" && brew bottle --no-rebuild "$formula" | tee bottle.txt)
# An "all" bottle is only valid if no file depends on the build machine's paths.
grep -q 'cellar: :any_skip_relocation' "$work/bottle.txt"
mv "$work"/beaver--"$1".*.bottle.tar.gz "$3"
