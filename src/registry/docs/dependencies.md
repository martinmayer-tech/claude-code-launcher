# Dependencies: registry

## Runtime

None. The component uses the Go standard library only (ADR-0000001). It uses `syscall.Flock` for the lock.

## Build and CI tools

The component adds no tool. It uses the tools that the `cli` component lists.

## Other components

None. The component reads window, process, and Claude Code session state through interfaces. Its callers inject them, and the defaults read `ps` and the files in `~/.claude/sessions`.

## Used by

Steps 5, 6, 7, 8, 10, and 11 of initiative 0000001 call the registry API.

## System programs

`sysctl` reads the boot time, with fixed arguments and a 5-second timeout.
