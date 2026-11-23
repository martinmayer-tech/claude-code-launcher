# Security Report - Terminal adapter

**Skill:** [validate-and-accept](../../ravintio-zero/skills/ravintio-validate-and-accept/SKILL.md)
**Feature:** 0000004-terminal-adapter
**Version:** 0.2.0

> It is advisory. The review makes no code changes.

## Summary

**Overall Risk Assessment:** low
**Components Reviewed:** terminal
**Review Scope:** code review, dependency audit

## Findings

| ID | Severity | Category | Component | Description | Recommendation | Status |
|----|----------|----------|-----------|-------------|----------------|--------|
| S-001 | informational | injection | terminal | `src/terminal/launcher.go` wraps every value in single quotes and rewrites each inner quote. Tests `TestReq002HostileValuesStayOneArgument` and `TestReq002ShellQuote` run the launcher with quotes, `$()`, backticks, and `;`. No value ran code. | none | accepted |
| S-002 | informational | injection | terminal | `src/terminal/osascript.go` runs two embedded files through `exec.Command` with no shell. The values reach the scripts only through `argv`. Test `TestReq003ScriptSourceHoldsNoUserText` shows no caller text in the files. | none | accepted |
| S-003 | informational | path | terminal | The launcher folder must have mode `0700`. `ensurePrivateDir` refuses a folder that group or others can reach, so another local user cannot swap a launcher or script. | The caller picks a folder under the user's home. | accepted |
| S-004 | low | input | terminal | The window id passed to `close.applescript` is checked as a plain number before the call. A name with a control character is refused before any file is written. | none | accepted |
| S-005 | low | config | terminal | The launcher file name holds a random UUID. A launcher file stays on disk if the caller never closes the window. It holds a folder path and arguments, and no secret. | A caller that tracks windows can remove launchers that no window uses. | accepted |

## Dependency Audit

| Package | Current Version | Known CVEs | Severity | Action Required |
|---------|----------------|------------|----------|----------------|
| Go standard library (go1.27.4) | 1.27.4 | none. `govulncheck ./...` reports no vulnerability. | low | none |

## Threat Model

| Threat | Attack Vector | Affected Component | Likelihood | Impact | Existing Mitigation | Gap |
|--------|--------------|-------------------|------------|--------|--------------------|----|
| A repo name runs a shell command | Name or path with `$()`, backticks, or quotes | terminal | low | high | Single quotes in the launcher, and a title that goes through `argv` | none |
| A repo name alters AppleScript | Name in the title argument | terminal | low | high | Fixed script files that read `argv` | none |
| A local user swaps a launcher | A shared launcher folder | terminal | low | medium | Mode `0700` folder check and mode `0700` files | none |
| A call blocks the caller | Terminal does not answer | terminal | low | medium | A 15 second timeout on each call | none |

## Recommendations

1. No action before release. The real-Terminal contract run stays with the human, as the chart records.

## Risk register cross-check

- R-001: mitigated by the quoting and the hostile-value test.
- R-002: mitigated by the fixed scripts and the source comparison test.
- R-003: partly mitigated. The contract suite runs on the fake and on an emulated Terminal. The real run is human-verified.
- R-004: mitigated by the `ErrPermission` mapping.
- R-005: mitigated by the timeout.
