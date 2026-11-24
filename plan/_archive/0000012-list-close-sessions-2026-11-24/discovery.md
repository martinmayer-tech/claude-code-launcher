---
title: "Discovery - 0000012-list-close-sessions"
summary: "Raw discovery-pass findings: what the orchestrator knew before coaching began."
---
# Discovery - 0000012-list-close-sessions

> Raw findings only. Decisions belong in `design.md`.

## Header (all modes)

| Field | Value |
|-------|-------|
| Adoption mode detected | `standard-iterative` |
| Detection signal | `plan/_archive/` holds six runs, and `src/` holds their source. |
| Git pre-flight | Branch `feat/0000012-list-close-sessions`, cut by the driver from `initiative/0000001-initial-build`. An initiative step skips the main sync question. |
| Skills inbox | empty |
| Track | full |

## Mode Findings

### Standard Iterative

- Current version (`docs/about.md` and `product.yml`): `0.6.0`. The step's minor bump applies at merge. The merge queue sets the version.
- Prior features (`plan/_archive/`): steps 1 to 5 and 7 of this initiative, all merged.
- Constraining ADRs:
  - ADR-0000001: Go with the standard library only.
  - ADR-0000002: each command registers from its own `init` function in package `cli`.
  - ADR-0000003: the registry owns `sessions.json`.
  - ADR-0000006: a private launcher script.
- Components: `cli`, `repos`, `terminal`, `resume`, and `sessions` carry manifests. `registry` carries one too, but `product.yml` does not list it.
- Repo instructions (`ravintio-overrides/instructions/`): standing agent permissions, and a rule to grep the tests before a file move.
- Interfaces this step consumes:
  - `registry.Registry` offers `List`, `Add`, `Update`, `Remove`, and `Reconcile`. `Reconcile` needs a `WindowLister` and a `ProcessLister`.
  - `registry.Entry` holds `Name`, `RepoPath`, `SessionID`, `WindowID`, `TTY`, `Status`, and `Hub`.
  - `terminal.Terminal.Close` closes a window by `terminal.Window` and removes its launcher. `terminal.Fake` serves tests and lists windows through `Windows()`.
  - `terminal.AppleScript` has no window lister. `registry.WindowLister` has no real implementation yet.
  - `src/resume/process.go` holds `isClaude`, `mentionsSession`, and a `Processes` interface over `ps`.
  - `src/cli/open.go` shows how a command wires the real adapters through a swappable variable.
- Backlog entry 0000013 gives the scope. The chart gives one decision row for this step (`Two steps conflict on the same file`) and no schema change.
- The initiative queue holds one item, for step 5. No item names step 6.
- No migration is pending.
- Window gap: nothing lists real Terminal windows, so `Reconcile` has no real `WindowLister`. `ccl list` needs one, and so does the close check.
- Process gap: the registry's `ps` lister matches the word `claude` anywhere in a command line. The close check needs the stricter match on the session id.
