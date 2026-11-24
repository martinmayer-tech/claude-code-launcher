---
title: "ADR 0000017: Probe the Automation grant from three contexts"
summary: "A hidden ccl probe command runs from a Terminal window, the hub's Bash tool, and a launchd job, and each writes its result to a file."
status: "proposed"
component: "install"
version: "0.12.0"
---
# ADR-0000017 - Probe the Automation grant from three contexts

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000024-install-doctor-guide
**Component:** install
**File:** `docs/adr/0000017-probe-the-automation-grant-from-three-contexts.md`
**Date:** 2026-11-24

## Context

macOS asks for the Automation grant once for each program that controls Terminal. `ccl` runs in a Terminal window, in the hub's Bash tool, and in launchd jobs. A grant in one place does not prove the others. The initiative decision for step 12 says not to wait for a recorded test result. `ccl install` triggers each prompt, and `ccl doctor` probes each context.

## Decision

The hidden command `ccl probe terminal --out {file}` lists the Terminal windows and writes `{"status","detail","fix"}` to the file with mode `0600`. Three probes run it from three contexts:

- A Terminal window that the terminal adapter opens.
- The hub's Bash tool, through `claude -p` in the hub folder with `--allowedTools` limited to the probe command.
- A one-off launchd job with `RunAtLoad`.

The window probe and the launchd probe wait up to 30 seconds for the file. The hub probe waits up to 120 seconds, because a model runs the command. Each then reports `fail` with a fix that names the context. The files live in `{ccl dir}/probe/` and each probe deletes its own.

## Alternatives Considered

| Alternative | Pros | Cons | Why Rejected |
|-------------|------|------|-------------|
| Probe from the current process only | One call | It proves one context | The grant differs by context. |
| Wait for a recorded human test | No extra code | The step stalls | The chart decision rules it out. |
| Read the TCC database | No prompt | It needs Full Disk Access and varies by macOS version | It adds a worse permission. |

## Affected Components

| Component | Impact |
|-----------|--------|
| install | Owns the probes and the probe folder. |
| cli | Registers `ccl probe` and the three doctor checks. |
| terminal | Unchanged. The probes use `Open`, `Close`, and `List`. |

## Consequences

**Positive:**
- A missing grant shows at install and in the doctor, with a fix.
- The human sees each prompt once, at install.

**Negative:**
- Install and the doctor take up to three minutes when every probe times out.
- The hub probe runs `claude -p`, which needs a logged-in Claude Code.

**Risks:**
- A prompt that waits for the human times out the probe. The next run finds the grant.

## Related ADRs

- ADR-0000005 - related-to
- ADR-0000013 - related-to
- ADR-0000014 - related-to

## Supersedes

- none

## Superseded By

- none
