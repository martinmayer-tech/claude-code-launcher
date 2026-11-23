# Security Report - Resume a past session

**Skill:** [validate-and-accept](../../ravintio-zero/skills/ravintio-validate-and-accept/SKILL.md)
**Feature:** 0000014-resume-session
**Version:** 0.4.0

> It is advisory. The review makes no code changes.

## Summary

**Overall Risk Assessment:** low
**Components Reviewed:** resume, cli
**Review Scope:** code review, dependency audit

## Findings

| ID | Severity | Category | Component | Description | Recommendation | Status |
|----|----------|----------|-----------|-------------|----------------|--------|
| S-001 | informational | injection | resume | `src/resume/resume.go` checks the session id against `^[A-Za-z0-9-]{1,64}$` before it reaches an argument. The terminal launcher single-quotes every argument. The name goes through the same quoting. | none | accepted |
| S-002 | low | data exposure | cli | `src/cli/resume.go` prints session titles. A title can hold the start of a private prompt, cut to 80 characters. The command prints no other record text. | The human reads the list on a private screen. | accepted |
| S-003 | informational | path | resume | `src/resume/list.go` only reads files named `*.jsonl` directly inside each project folder. It opens no path that a record names. The repo argument gets `~` expansion and symbolic link resolution. | none | accepted |
| S-004 | low | injection | resume | `src/resume/transcript.go` parses lines from a file that another program wrote. The reader caps each read at 64 KiB per end, skips bad JSON, and never panics. Tests `TestReq001HostileTranscriptsNeverPanic` and the large fixture cover it. | none | accepted |
| S-005 | low | data exposure | resume | `src/resume/process.go` runs `ps -axo command=`. It sees the command lines of all local processes. The command never prints them. | none | accepted |
| S-006 | informational | config | resume | The fallback passes `--settings` with a fixed JSON string. No caller value enters it. | none | accepted |

## Dependency Audit

| Package | Current Version | Known CVEs | Severity | Action Required |
|---------|----------------|------------|----------|----------------|
| Go standard library (go1.27.4) | 1.27.4 | none. `govulncheck ./...` reports no vulnerability. | low | none |

## Threat Model

| Threat | Attack Vector | Affected Component | Likelihood | Impact | Existing Mitigation | Gap |
|--------|--------------|-------------------|------------|--------|--------------------|----|
| A crafted id runs a shell command | An id with `$()` or quotes | resume | low | high | The id pattern and the launcher quoting | none |
| A crafted transcript crashes the list | Malformed or huge JSON lines | resume | low | low | A bounded read and a tolerant parser | none |
| The list leaks a private prompt | A prompt preview in a title | cli | low | medium | An 80 character cut and no other text | The human controls who sees the screen |
| The same session runs twice | Resume of an open session | resume | medium | low | A process scan and a registry tty check | A claude binary under another name looks closed |

## Recommendations

1. No action before release. The real `claude --resume` run stays with the human, as the chart records.

## Risk register cross-check

- R-001: mitigated by the tolerant reader and the hostile-file test.
- R-002: partly mitigated. The retry exists and tests cover it. The human verifies Remote Control on a real run.
- R-003: mitigated by the id pattern and the launcher quoting.
- R-004: mitigated by the 80 character cut.
- R-005: partly mitigated. The scan matches common claude command lines only.
- R-006: mitigated by the 128 KiB read cap.
