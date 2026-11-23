# Dependency Graph

> Living document. Shows which component calls which.

Last updated: 0000006-session-registry

```mermaid
flowchart LR
    cli
    registry
```

The `cli` and `registry` components call no other component and no network service. Later commands in `cli` will call `registry`. The registry reads window and process state through interfaces that its callers inject.
