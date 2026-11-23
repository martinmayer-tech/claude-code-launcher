# Dependency Graph

> Living document. Shows which component calls which.

Last updated: 0000004-terminal-adapter

```mermaid
flowchart LR
    cli
    registry
    terminal
```

The `cli`, `registry`, and `terminal` components call no other component and no network service. Later commands in `cli` will call `registry`. The registry reads window and process state through interfaces that its callers inject. The `terminal` component calls `/usr/bin/osascript` on the local machine.
