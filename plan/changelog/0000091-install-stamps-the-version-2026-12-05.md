# Changelog (0000091-install-stamps-the-version, 05 Dec 2026)

**Feature:** Install stamps the release version
**Version:** set by the merge queue at merge
**PR:** pending

## What changed

- `scripts/install.sh` builds `ccl` with the newest tag as its version, then runs `ccl install`.
- `ccl install` warns when the binary reports `dev`. With `--json`, it adds a `warning` field.
- The user guide installs through the script.

## Why

A plain `go build` gave a binary that reported `ccl dev`, and `ccl install` copied it with no warning.

## Deviations

None from the design.

## Validation results

Every CI gate passed in a clean clone. The real script, run with a temporary `HOME`, installed a binary that printed the newest tag.

## Skipped phases

None
