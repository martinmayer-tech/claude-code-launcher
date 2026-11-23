# Dependencies: registry

## Runtime

None. The component uses the Go standard library only (ADR-0000001). It uses `syscall.Flock` for the lock.

## Build and CI tools

The component adds no tool. It uses the tools that the `cli` component lists.

## Other components

None. The component reads window and process state through interfaces that its callers inject.

## Used by

Steps 5, 6, 7, 8, 10, and 11 of initiative 0000001 call the registry API.
