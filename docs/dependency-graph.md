# Dependency Graph

> Living document. Shows which component calls which.

Last updated: 0000004-terminal-adapter

```mermaid
flowchart LR
    cli
    terminal
```

The `cli` and `terminal` components call no other component and no network service. The `terminal` component calls `/usr/bin/osascript` on the local machine.
