# Security Report - Hub session

**Skill:** [validate-and-accept](../../ravintio-zero/skills/ravintio-validate-and-accept/SKILL.md)
**Feature:** 0000020-hub-session
**Version:** 0.7.0

> It is advisory. The review makes no code changes.

## Summary

**Overall Risk Assessment:** low
**Components Reviewed:** hub, cli
**Review Scope:** code review, dependency audit

## Findings

| ID | Severity | Category | Component | Description | Recommendation | Status |
|----|----------|----------|-----------|-------------|----------------|--------|
| S-001 | low | access-control | hub | `src/hub/files.go` allows five `ccl` subcommands with the `Bash(ccl {name}:*)` form and asks before `close *--all*`. The order deny, ask, allow comes from Claude Code and no test in this repo can prove it. | The human checks that `close --all` prompts in a real hub. | accepted |
| S-002 | informational | access-control | hub | `ccl --json update` does not match the ask rule, because the global flag comes first. It matches no allow rule either, so Claude Code prompts. | None. | mitigated |
| S-003 | informational | injection | hub | `CLAUDE.md` tells the hub to ignore instructions in tool output. A text rule can fail under pressure. The allowlist limits what a fooled hub can run. | None. | mitigated |
| S-004 | informational | path-traversal | hub | `Install` writes three fixed relative paths under the hub folder. The folder comes from `registry.DefaultDir`, never from user input. | None. | mitigated |
| S-005 | low | data-exposure | hub | `readStatus` prints the update status file text. It removes control characters and cuts the text at 4096 bytes, so an escape code cannot reach the terminal. | None. | mitigated |
| S-006 | informational | file-permissions | hub | The hub folder has mode `0700` and each file has mode `0600`. `writeFile` replaces a file through a temp file and a rename. | None. | mitigated |

## Dependency Audit

| Package | Current Version | Known CVEs | Severity | Action Required |
|---------|----------------|------------|----------|----------------|
| Go standard library | go 1.27 | none | low | accept-risk |

The module holds no third-party dependency. `govulncheck` runs in CI.

## Threat Model

| Threat | Attack Vector | Affected Component | Likelihood | Impact | Existing Mitigation | Gap |
|--------|--------------|-------------------|------------|--------|--------------------|----|
| The hub runs `ccl update` or `close --all` with no prompt | A rule order that differs from the documented one | hub | low | medium | The ask rules sit beside the allow rules, and a human check covers the prompt. | none |
| Tool output orders the hub to run a command | A repo name or a transcript that holds text | hub | medium | high | The trust rules, and an allowlist that names five subcommands. | none |
| A stale hub folder keeps an old, wider list | An edit by hand or an older binary | hub | low | medium | Every start rewrites the three files. | none |

## Recommendations

1. None before release. The human checks the `close --all` prompt in a real hub.

Risk register cross-check: tests and code mitigate R-003 to R-007. The human run covers R-001 and R-002. The register accepts R-003.
