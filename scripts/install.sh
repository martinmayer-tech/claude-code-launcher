#!/usr/bin/env bash
# Builds ccl with the newest tag as its version, then runs ccl install.
# Usage: scripts/install.sh [ccl install flags]
set -euo pipefail

cd "$(dirname "${BASH_SOURCE[0]}")/.."

if ! tag="$(git describe --tags --abbrev=0 2>/dev/null)"; then
  echo "install: found no tag. Run git fetch --tags, then run this script again." >&2
  exit 1
fi
if [[ ! "$tag" =~ ^v?[0-9]+\.[0-9]+\.[0-9]+([.+-][0-9A-Za-z.+-]*)?$ ]]; then
  echo "install: the newest tag is not a version: $tag" >&2
  exit 1
fi

build="$(mktemp -d)"
trap 'rm -rf "$build"' EXIT

version_var="github.com/martinmayer-tech/claude-code-launcher/src/cli.Version"
go build -ldflags "-X $version_var=${tag#v}" -o "$build/ccl" ./src/cli/cmd/ccl
"$build/ccl" install "$@"
