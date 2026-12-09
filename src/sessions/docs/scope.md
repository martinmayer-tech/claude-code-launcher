# Scope: sessions

## In scope

- The folder check, the name rule, the numbered suffix, and the open call.
- The registry record with status `running`.
- The `ccl open` command file in `src/cli/`.
- The tty check, the close timeline, and `CloseAll`.
- The `ccl list` and `ccl close` command files in `src/cli/`.
- The removal of exited entries, all of them or those older than a limit.

## Out of scope

- A prefix or short name in `ccl close`. It takes a registry name only.
- Snapshot and restore. Step 8 owns them.
- A short name in `ccl resume`. Backlog entry 0000027 holds it.
- A watch of the window after it opens.

## Deferred

- The real-window run needs a claude.ai login and an Automation grant. The human runs it and records the result.
- The command always reports that the session awaits folder trust, because Claude Code keeps no readable trust state.
