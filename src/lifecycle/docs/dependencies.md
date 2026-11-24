# Dependencies: lifecycle

## Runtime

None. The component uses the Go standard library only (ADR-0000001).

## Build and CI tools

The component adds no tool.

## Other components

| Component | Use |
|-----------|-----|
| registry | `Entry` and `Status` types, and `Reconcile` through the `Reconciler` interface |
| sessions | `CloseResult` and the `Close` call through the `Closer` interface |
| resume | `Request`, `Session`, `Result`, `ErrSessionOpen`, and the `Resume` call through the `Reopener` interface |
| cli | The `ccl snapshot` and `ccl restore` command files call this component |

## System programs

None. The liveness check sends signal 0 with the `kill` system call.
