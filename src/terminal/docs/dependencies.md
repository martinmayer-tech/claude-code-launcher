# Dependencies: terminal

## Runtime

None. The component uses the Go standard library only (ADR-0000001). At run time it calls `/usr/bin/osascript` and Terminal.app.

## Build and CI tools

The component adds no tool. The CI job runs `osacompile` on each `.applescript` file, so both scripts must compile.

## Other components

None.
