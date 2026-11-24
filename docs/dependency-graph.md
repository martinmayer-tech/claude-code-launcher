# Dependency Graph

> Living document. Shows which component calls which.

Last updated: 0000010-open-session

```mermaid
flowchart LR
    cli --> repos
    registry
    terminal
    resume
    cli --> resume
    resume --> terminal
    resume --> registry
    cli --> sessions
    sessions --> terminal
    sessions --> registry
```

The `registry`, `repos`, and `terminal` components call no other component and no network service. The `resume` component calls `registry` and `terminal`. The `sessions` component calls `registry` and `terminal`. The `cli` component calls `repos` from `ccl repos` and `ccl open`, `resume` from `ccl resume`, and `sessions` from `ccl open`. Later commands in `cli` will call `registry`. The registry reads window and process state through interfaces that its callers inject. The `terminal` component calls `/usr/bin/osascript` on the local machine.
