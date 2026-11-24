# Scope: sessions

## In scope

- The folder check, the name rule, the numbered suffix, and the open call.
- The registry record with status `running`.
- The `ccl open` command file in `src/cli/`.

## Out of scope

- `ccl list` and `ccl close`. Step 6 owns them.
- A short name in `ccl resume`. Backlog entry 0000027 holds it.
- A watch of the window after it opens.
- The hub flag. Step 10 owns it.

## Deferred

- The real-window run needs a claude.ai login and an Automation grant. The human runs it and records the result.
- The command always reports that the session awaits folder trust, because Claude Code keeps no readable trust state.
