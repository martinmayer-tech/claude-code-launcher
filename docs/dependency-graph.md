# Dependency Graph

> Living document. Shows which component calls which.

Last updated: 0000014-resume-session

```mermaid
flowchart LR
    cli
    registry
    terminal
    resume
    cli --> resume
    resume --> terminal
    resume --> registry
```

The `registry` and `terminal` components call no other component and no network service. The `resume` component calls both, and `cli` calls `resume` from `ccl resume`. Later commands in `cli` will call `registry`. The registry reads window and process state through interfaces that its callers inject. The `terminal` component calls `/usr/bin/osascript` on the local machine.
