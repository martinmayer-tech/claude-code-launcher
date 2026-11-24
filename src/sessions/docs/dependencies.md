# Dependencies: sessions

## Runtime

None. The component uses the Go standard library only (ADR-0000001). At run time the launcher calls `claude`.

## Build and CI tools

The component adds no tool.

## Other components

| Component | Use |
|-----------|-----|
| terminal | `Terminal.Open`, `Terminal.Close`, and `NewUUID` |
| registry | `List` and `Add` on `sessions.json` |
| cli | The `ccl open` command file calls this component |
