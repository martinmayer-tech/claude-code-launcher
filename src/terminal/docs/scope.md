# Scope: terminal

## In scope

- The `Terminal` interface, the AppleScript adapter, the launcher writer, and the fake.
- Four fixed AppleScript files.
- `List` and `Send` on the adapter and the fake.
- The timeout, the error mapping, and the contract suite.

## Out of scope

- Any `ccl` command and any session state.
- Terminal emulators other than Terminal.app.

## Deferred

- The real-window contract run needs an Automation grant. The human runs `CCL_E2E=1 go test ./src/terminal/` and records the result.
