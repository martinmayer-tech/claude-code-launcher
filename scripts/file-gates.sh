#!/usr/bin/env bash
# Lints every .plist file with plutil and compiles every .applescript file with osacompile.
# Passes when the tree holds no such file.
# Usage: scripts/file-gates.sh [root]
set -uo pipefail

root="${1:-.}"
status=0
scratch="$(mktemp -d)"
trap 'rm -rf "$scratch"' EXIT

find_files() {
  find "$root" \( -name .git -o -name node_modules -o -name .initiative-worktrees \) -prune \
    -o -type f -name "$1" -print0
}

while IFS= read -r -d '' file; do
  if ! plutil -lint "$file" >/dev/null 2>&1; then
    echo "file-gates: plutil rejects $file" >&2
    status=1
  fi
done < <(find_files '*.plist')

while IFS= read -r -d '' file; do
  if ! osacompile -o "$scratch/out.scpt" "$file" >/dev/null 2>&1; then
    echo "file-gates: osacompile rejects $file" >&2
    status=1
  fi
done < <(find_files '*.applescript')

exit "$status"
