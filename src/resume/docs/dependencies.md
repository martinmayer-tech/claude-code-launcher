# Dependencies: resume

## Runtime

None. The component uses the Go standard library only (ADR-0000001). At run time it calls `ps` and `claude`, through the terminal launcher.

## Build and CI tools

The component adds no tool.

## Other components

| Component | Use |
|-----------|-----|
| terminal | `Terminal.Open` and `Terminal.Close` |
| registry | `List`, `Add`, and `Update` on `sessions.json` |
| cli | The `ccl resume` command file calls this component |
