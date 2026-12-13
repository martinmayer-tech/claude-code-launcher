#!/usr/bin/env bash
# Fails when total statement coverage is below the threshold.
# Usage: go tool cover -func=cover.out | scripts/coverage-gate.sh [threshold]
set -euo pipefail

if [ -t 0 ]; then
  echo "usage: go test -coverprofile=cover.out ./... && go tool cover -func=cover.out | scripts/coverage-gate.sh [threshold]" >&2
  exit 2
fi

threshold="${1:-80}"
total="$(awk '$1 == "total:" { gsub("%", "", $NF); print $NF }' | tail -n 1)"

if [ -z "$total" ]; then
  echo "coverage-gate: the input has no total line" >&2
  exit 1
fi

if awk -v t="$total" -v th="$threshold" 'BEGIN { exit !(t + 0 >= th + 0) }'; then
  echo "coverage-gate: ${total}% of statements, threshold ${threshold}%"
else
  echo "coverage-gate: ${total}% of statements is below the threshold of ${threshold}%" >&2
  exit 1
fi
