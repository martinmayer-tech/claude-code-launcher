# Dependencies: install

## Runtime

None. The component uses the Go standard library only (ADR-0000001). At run time it calls `/usr/bin/codesign`, `/bin/launchctl`, and `claude`.

## Build and CI tools

The component adds no tool.

## Other components

| Component | Use |
|-----------|-----|
| lifecycle | `Runner`, `Cmd`, and `ExecRunner`. The `JobOpen` call arrives as a function from the `cli` wiring. |
| registry | `Registry.RemoveByRepoPath`, through the optional `Installer.Registry` field. `install` never writes `sessions.json` itself. |
| terminal | `Terminal`, `Lister`, `OpenRequest`, `ErrPermission`, and `Fake` in tests |
| cli | The `install`, `uninstall`, `probe`, and doctor code call this component |

## Files

| File | Owner | Use |
|------|-------|-----|
| `~/.local/bin/ccl` | install | `Install` writes it and `Uninstall` removes it. |
| `probe/{id}.json` in the ccl folder | install | A probe writes it and reads it. Each probe deletes its file. |
| The old hub plist, hub folder, health file, and supervisor log | none | `Install` and `Uninstall` delete them. |
