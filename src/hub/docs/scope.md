# Scope: hub

## In scope

- The hub folder files and the three permission lists.
- `ccl hub start`, the single-hub check, and the resume of the hub session.
- The registry entry named `hub` with the hub flag.
- A read of the update status file.

## Out of scope

- Restart of a failed hub. Step 11 owns it.
- Writing the update status file. Step 9 owns it.
- Writing the hub folder at install time. Step 12 owns it.
- A watch of the window after it opens.

## Deferred

- The real-window run needs a claude.ai login and an Automation grant. The human runs it and records the result.
- The check that `close --all` prompts needs a real hub session. The human runs it.
