#!/usr/bin/env bash
set -euo pipefail

aseprite="${ASEPRITE:-aseprite}"
if ! command -v "$aseprite" >/dev/null 2>&1; then
  echo "aseprite not found: set ASEPRITE to its path or put it on PATH" >&2
  exit 1
fi

art="$(cd "$(dirname "$0")" && pwd)"
rv="$(dirname "$art")"
root="$(cd "$rv/../.." && pwd)"
assets="$rv/assets"

# Start clean so a removed or failing generator can't leave stale sheets behind.
mkdir -p "$assets"
rm -f "$assets"/*.aseprite "$assets"/*.png "$assets"/*.json

for gen in "$art"/gen/*.lua; do
  name="$(basename "$gen" .lua)"
  [ "$name" = lib ] && continue
  "$aseprite" -b --script-param gen="$art/gen" --script-param assets="$assets" --script "$gen"
  echo "generated $name"
done

"$root/scripts/export-aseprite.sh" "$assets"

cd "$root"
go test -count=1 -run TestAssets ./examples/rv
