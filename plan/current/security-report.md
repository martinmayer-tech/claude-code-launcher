# Security Report - A script renders the TUI images

**Feature:** 0000092-script-renders-the-tui-images
**Version:** 0.26.1

## Summary

**Overall Risk Assessment:** low
**Components Reviewed:** tui
**Review Scope:** code review and dependency audit

## Findings

| ID | Severity | Category | Component | Description | Recommendation | Status |
|----|----------|----------|-----------|-------------|----------------|--------|
| S-001 | low | config | tui | `scripts/render-tui-images.sh` runs the first `freeze` on `PATH`, so a planted binary on `PATH` would run | Keep `PATH` under the developer's control, as for any dev tool | accepted |
| S-002 | low | data-exposure | tui | The script follows a symlinked `.ansi` file in the capture folder, so the image can show the target's text | Render only folders that the developer created | accepted |
| S-003 | informational | injection | tui | The script passes each file path as one quoted argument and prefixes `./` to a folder that starts with a hyphen | None | mitigated |

The script holds no credential and opens no network connection. It writes only `{name}.png` files in the output folder, and removes only the file of that name first.

## Dependency Audit

| Package | Current Version | Known CVEs | Severity | Action Required |
|---------|----------------|------------|----------|----------------|
| Go modules of `ccl` | unchanged | none found by `govulncheck` | low | none |
| `freeze` | v0.2.2 | not scanned | low | accept-risk: a dev tool that `ccl` does not link |

## Risk register

- R-001 (box glyphs): open. The help text notes the gap.
- R-002 (CI has no `freeze`): open. A stand-in covers CI.
- R-003 (over 30 seconds): mitigated. The script renders in parallel, and a timed local test checks the full set.

## Recommendations

1. Rerun the local render test after a `freeze` upgrade.
