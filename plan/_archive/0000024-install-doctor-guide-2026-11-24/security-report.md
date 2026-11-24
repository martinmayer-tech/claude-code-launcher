# Security Report - Install, doctor, and user guide

**Skill:** [validate-and-accept](../../ravintio-zero/skills/ravintio-validate-and-accept/SKILL.md)
**Feature:** 0000024-install-doctor-guide
**Version:** 0.12.0

> It is advisory. The review makes no code changes.

## Summary

**Overall Risk Assessment:** low
**Components Reviewed:** install, cli, lifecycle
**Review Scope:** code review, dependency audit

## Findings

| ID | Severity | Category | Component | Description | Recommendation | Status |
|----|----------|----------|-----------|-------------|----------------|--------|
| S-001 | low | injection | install | `identity` in `src/install/install.go` matches `CCL_SIGN_ID` against `^[A-Za-z0-9][A-Za-z0-9 ._()@:-]{0,127}$` before any write. The runner passes the value as one `codesign` argument and starts no shell. A leading dash cannot occur. | None. | mitigated |
| S-002 | low | data-loss | install | `Uninstall` in `src/install/uninstall.go` deletes the whole data folder, including `sessions.json`. `checkDataDir` refuses any folder that is not named `ccl` inside the home. `--keep-data` keeps the folder. | The guide names the flag. | accepted |
| S-003 | low | path-traversal | install | `CheckOut` in `src/install/probe.go` accepts a `.json` file directly inside the probe folder and nothing else. `ccl probe terminal --out` cannot write elsewhere. | None. | mitigated |
| S-004 | low | file-permissions | install | `WriteResult` writes probe files with mode `0600` in a `0700` folder through a temp file and a rename. `copyBinary` writes the binary with mode `0755`, which an executable needs. | None. | mitigated |
| S-005 | low | injection | install | `HubBashProbe` in `src/install/contexts.go` runs `claude -p` with `--allowedTools` limited to `Bash({exe} probe terminal:*)`. A model runs the command, so a changed prompt could add arguments. `CheckOut` still limits where the command writes. | None. | accepted |
| S-006 | informational | injection | install | `probePlist` escapes every value as XML. The label holds 16 random hex digits. | None. | mitigated |
| S-007 | informational | data-exposure | install | A probe file holds `status`, `detail`, and `fix`. `ReadResult` stops at 4 KiB, and `clip` cuts the detail at 200 characters. No token and no URL enters the file. | None. | mitigated |
| S-008 | informational | denial-of-service | install | Each probe times out after 30 seconds, or 120 seconds for the hub probe. A timed-out probe still deletes its file, closes its window, and unloads its job. | None. | mitigated |
| S-009 | informational | access-control | install | `Install` replaces `~/.local/bin/ccl` through a rename. A process that runs as the same user can already do this. | None. | accepted |
| S-010 | informational | injection | cli | The doctor passes fixed program names and fixed arguments to `lifecycle.Runner`. No user text reaches an argument. | None. | mitigated |

## Dependency Audit

| Package | Current Version | Known CVEs | Severity | Action Required |
|---------|----------------|------------|----------|----------------|
| Go standard library | go 1.27 | none | low | accept-risk |

The module holds no third-party dependency, and `go.mod` holds no `require` line. `govulncheck` runs in CI. This machine has no copy, so the local run skipped it.

## Threat Model

| Threat | Attack Vector | Affected Component | Likelihood | Impact | Existing Mitigation | Gap |
|--------|--------------|-------------------|------------|--------|--------------------|----|
| A crafted signing identity runs a command | `CCL_SIGN_ID` with shell text | install | low | high | The pattern check and the argument array. | none |
| Uninstall deletes a folder the human did not mean | A wrong `DataDir` | install | low | high | `checkDataDir` limits it to a `ccl` folder inside the home. | none |
| A planted probe file gives a false `ok` | A write to the probe folder by another process | install | low | low | The folder has mode `0700` and each file has a random name. | A process that runs as the user can already do this. |

## Recommendations

1. None before release. The human runs `ccl doctor` on the MacBook and records the three probe results.

Risk register cross-check: tests and code mitigate R-001, R-003, R-004, and R-008. The register accepts R-002, R-005, and R-006. R-007 stays open, because the `install` check only warns.
