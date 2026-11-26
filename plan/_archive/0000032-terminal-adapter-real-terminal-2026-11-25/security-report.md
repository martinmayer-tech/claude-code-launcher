---
title: "Security report - 0000032-terminal-adapter-real-terminal"
summary: "Advisory review of the terminal and install changes."
---
# Security Report - Terminal adapter works on real Terminal

**Skill:** [validate-and-accept](../skills/ravintio-validate-and-accept/SKILL.md)
**Feature:** 0000032-terminal-adapter-real-terminal
**Version:** 0.12.1

> It is advisory. The review makes no code changes.

## Summary

**Overall Risk Assessment:** low
**Components Reviewed:** terminal, install
**Review Scope:** code review

## Findings

| ID | Severity | Category | Component | Description | Recommendation | Status |
|----|----------|----------|-----------|-------------|----------------|--------|
| S-001 | low | injection | terminal | `close.applescript` runs `ps -t {tty} -o pid= \| xargs kill -HUP` through `do shell script`. The tty comes from Terminal and passes through `quoted form of`. No caller value enters it. | Keep the text fixed. The existing source test covers the embedded files. | mitigated |
| S-002 | low | config | terminal | `kill -HUP` ends every process on the window's tty, so a close ends a running session. | ADR-0000020 records it. | accepted |
| S-003 | low | data-exposure | terminal | `Open` keeps the launcher after a parse failure. The file holds mode 0700 inside a private folder and holds only quoted paths. | None. | accepted |
| S-004 | low | injection | terminal | `list.applescript` joins window titles into lines. A title with a tab or newline can add a field. The Go parser takes three fields and skips malformed lines. | None. This risk predates the change. | accepted |

## Dependency Audit

| Package | Current Version | Known CVEs | Severity | Action Required |
|---------|----------------|------------|----------|----------------|
| None added | none | none | low | none |

## Threat Model

| Threat | Attack Vector | Affected Component | Likelihood | Impact | Existing Mitigation | Gap |
|--------|--------------|-------------------|------------|--------|--------------------|----|
| Caller text runs as code | A session name reaches a script | terminal | low | high | Scripts are fixed files and values arrive through argv or the launcher with single quotes. | none |

## Recommendations

1. Run `govulncheck ./...` in CI. The tool is not on this machine.
