# Security Report - List and close sessions

**Skill:** [validate-and-accept](../../ravintio-zero/skills/ravintio-validate-and-accept/SKILL.md)
**Feature:** 0000012-list-close-sessions
**Version:** 0.7.0

> It is advisory. The review makes no code changes.

## Summary

**Overall Risk Assessment:** low
**Components Reviewed:** sessions, terminal, cli
**Review Scope:** code review, dependency audit

## Findings

| ID | Severity | Category | Component | Description | Recommendation | Status |
|----|----------|----------|-----------|-------------|----------------|--------|
| S-001 | informational | injection | terminal | `send.applescript` and `list.applescript` are fixed files. `AppleScript.Send` in `src/terminal/osascript.go` passes the window id and the text through argv, and `validateLine` in `src/terminal/terminal.go` rejects control characters, NUL, and text over 255 characters. | None. | mitigated |
| S-002 | informational | injection | sessions | `Closer.stop` in `src/sessions/close.go` types only the fixed string `/exit`. No registry value reaches the typed text. | None. | mitigated |
| S-003 | low | integrity | sessions | The tty check reads `ps` before the close acts. A process could change between the read and the signal. `stop` reads the pids again right before `SIGTERM`, which narrows the gap. | Accept. The window is under one poll interval and the match covers the session id. | accepted |
| S-004 | low | integrity | sessions | `OSSignaler.Term` in `src/sessions/process.go` sends `SIGTERM` to a pid. It refuses a pid of 1 or less, so it never reaches every process. Only pids that `ps` reported on the entry's tty and that name the session id reach it. | None. | mitigated |
| S-005 | informational | path-traversal | terminal | `AppleScript.Close` builds a launcher path from the window title. `titleUUID` in `src/terminal/terminal.go` accepts only a version 4 uuid, so a title with a path removes nothing. | None. | mitigated |
| S-006 | informational | data-exposure | cli | `ccl list` prints repo paths and session ids to stdout. They belong to the local user. | None. | accepted |

## Dependency Audit

| Package | Current Version | Known CVEs | Severity | Action Required |
|---------|----------------|------------|----------|----------------|
| Go standard library | go 1.27 | none | low | accept-risk |

The module holds no third-party dependency. This machine has no `govulncheck`, and CI runs it.

## Threat Model

| Threat | Attack Vector | Affected Component | Likelihood | Impact | Existing Mitigation | Gap |
|--------|--------------|-------------------|------------|--------|--------------------|----|
| A close types `/exit` into another program | A reused or replaced tab | sessions | low | high | The tty check refuses unless a `claude` process names the session id. | none |
| A signal reaches an unrelated process | A stale or forged pid | sessions | low | high | Only pids from `ps` on the entry's tty that name the session id. A pid of 1 or less is refused. | none |
| A hostile name reaches AppleScript | A registry name with quotes | terminal | low | high | Fixed AppleScript files and argv. | none |

## Recommendations

1. None before release.

Risk register cross-check: tests and code mitigate R-001, R-003, R-005, and R-006. The register accepts R-004. The 15 second wait mitigates R-002. The human run covers A-001 and A-002.
