# Scope: hub

## In scope

- The hub folder files and the three permission lists.
- `ccl hub start`, the single-hub check, and the resume of the hub session.
- The registry entry named `hub` with the hub flag.
- A read of the update status file.
- `ccl hub ensure`, the backoff, and `hub-health.json`.
- `ccl hub agent install` and `ccl hub agent remove`, and the launch agent plist.

## Out of scope

- Writing the update status file. Step 9 owns it.
- Writing the hub folder at install time. Step 12 owns it.
- A watch of the window between timer runs.
- Calling the agent install from `ccl install`. Step 12 owns it.
- Sleep management. The human's own `caffeinate` keeps the Mac awake.

## Deferred

- The real-window run needs a claude.ai login and an Automation grant. The human runs it and records the result.
- The check that `close --all` prompts needs a real hub session. The human runs it.
- The check that launchd opens a Terminal window from the user agent needs the real Mac. The human runs it.
