# Security Report - Update and restart as a launchd job

**Skill:** [validate-and-accept](../../ravintio-zero/skills/ravintio-validate-and-accept/SKILL.md)
**Feature:** 0000018-update-restart
**Version:** 0.10.0

> It is advisory. The review makes no code changes.

## Summary

**Overall Risk Assessment:** low
**Components Reviewed:** lifecycle, cli
**Review Scope:** code review, dependency audit

## Findings

| ID | Severity | Category | Component | Description | Recommendation | Status |
|----|----------|----------|-----------|-------------|----------------|--------|
| S-001 | low | data-exposure | lifecycle | `scrub` in `src/lifecycle/status.go` drops each line that holds `http`. A Remote Control URL without a scheme would pass. Remote Control URLs carry `https`, and `detail` holds only brew output on a failure. | Accept. A test pins the `https` case. | accepted |
| S-002 | low | integrity | lifecycle | Two `ccl update` calls that run together both pass the open-job check, because no `job.json` exists yet. The second job loses the lock race, writes a failed `update.json`, and the first job overwrites it at the end. | Accept. The final file always describes the job that held the lock. | accepted |
| S-003 | low | integrity | lifecycle | A job that dies leaves `update.json` in the state `running`. | Accept. The file names the job id and the start time. | accepted |
| S-004 | informational | injection | lifecycle | `renderPlist` in `src/lifecycle/launchd.go` escapes every string with `xml.EscapeText`. The id comes from `crypto/rand`. A test pins the escape of `&`, `<`, and `>`. | None. | mitigated |
| S-005 | informational | injection | lifecycle | `ExecRunner` in `src/lifecycle/brew.go` runs fixed argument arrays and no shell. The cask name matches only two exact strings. | None. | mitigated |
| S-006 | informational | path-traversal | lifecycle | `Bootout` and `ccl job-run` accept only an id that matches `^[0-9a-f]{16}$`. Every path and label derives from it. | None. | mitigated |
| S-007 | informational | integrity | lifecycle | The upgrade timeout sends `SIGKILL` to the process group of brew through `cmd.Cancel`. A test with a real grandchild pins it. | None. | mitigated |
| S-008 | informational | data-exposure | lifecycle | `update.json`, the plist, and the log sit in `~/Library/Application Support/ccl` with mode `0600` in folders of mode `0700`. The log holds step lines and no process output. | None. | mitigated |

## Dependency Audit

| Package | Current Version | Known CVEs | Severity | Action Required |
|---------|----------------|------------|----------|----------------|
| Go standard library | go 1.27 | none | low | accept-risk |

`go.mod` holds no `require` line. `govulncheck` is absent locally and runs in CI.

## Threat Model

| Threat | Attack Vector | Affected Component | Likelihood | Impact | Existing Mitigation | Gap |
|--------|--------------|-------------------|------------|--------|--------------------|----|
| Another local process starts a job with a chosen id | Runs `ccl job-run` | cli | low | low | The id check, and the job acts only on the registry of the same user | none |
| A hostile string reaches the plist | A repo path or home folder with XML characters | lifecycle | low | medium | `xml.EscapeText` on every string | none |
| A Remote Control URL reaches a file | Brew output in `detail` | lifecycle | medium | high | `scrub` and the 4 KiB cap | A URL with no scheme |

## Recommendations

1. Run the real `ccl update` once on a machine with a GUI session, and record the result.
2. Run `govulncheck` in CI, as the gates already do.

## Risk register cross-check

- R-001 (timeout leaves a brew child): mitigated by the process group stop.
- R-003 (a URL reaches a file): mitigated by `scrub`.
- R-007 (a hostile string in the plist): mitigated by the escape.
- R-002, R-004, R-005, and R-006: accepted or open by design, with the mitigations the register names.
