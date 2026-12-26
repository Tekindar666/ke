#!/usr/bin/env bash
set -euo pipefail

aseprite="${ASEPRITE:-aseprite}"
if ! command -v "$aseprite" >/dev/null 2>&1; then
  echo "aseprite not found: set ASEPRITE to its path or put it on PATH" >&2
  exit 1
fi

root="$(cd "$(dirname "$0")/.." && pwd)"
if [ "$#" -eq 0 ]; then
  set -- "$root/examples"
fi

find "$@" -name '*.aseprite' -print0 | while IFS= read -r -d '' src; do
  dir="$(dirname "$src")"
  name="$(basename "$src" .aseprite)"
  # Relative paths keep the machine-local directory out of the JSON's meta.image.
  (cd "$dir" && "$aseprite" -b "$name.aseprite" \
    --sheet "$name.png" --sheet-type horizontal \
    --data "$name.json" --format json-array --list-tags)
  echo "exported $src"
done
