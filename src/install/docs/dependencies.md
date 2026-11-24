# Dependencies: install

## Runtime

None. The component uses the Go standard library only (ADR-0000001). At run time it calls `/usr/bin/codesign`, `/bin/launchctl`, and `claude`.

## Build and CI tools

The component adds no tool.

## Other components

| Component | Use |
|-----------|-----|
| hub | `hub.Install` and `hub.Agent`. `hub` never imports `install`. |
| lifecycle | `Runner`, `Cmd`, and `ExecRunner`. The `JobOpen` call arrives as a function from the `cli` wiring. |
| terminal | `Terminal`, `Lister`, `OpenRequest`, `ErrPermission`, and `Fake` in tests |
| cli | The `install`, `uninstall`, `probe`, and doctor code call this component |

## Files

| File | Owner | Use |
|------|-------|-----|
| `~/.local/bin/ccl` | install | `Install` writes it and `Uninstall` removes it. The hub agent runs it. |
| `probe/{id}.json` in the ccl folder | install | A probe writes it and reads it. Each probe deletes its file. |
| The hub folder and the agent plist | hub | `install` calls the `hub` API. |
