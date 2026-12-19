# Dependency Graph

> Living document. Shows which component calls which.

Last updated: 0000131-restart-mark-survives-a-failed-check

```mermaid
flowchart LR
    cli --> projects
    cli --> git["git program"]
    cli --> tui
    projects
    registry
    terminal
    resume
    cli --> resume
    resume --> terminal
    resume --> registry
    cli --> sessions
    cli --> registry
    cli --> terminal
    sessions --> terminal
    sessions --> registry
    cli --> lifecycle
    lifecycle --> sessions
    lifecycle --> resume
    lifecycle --> registry
    cli --> install
    install --> lifecycle
    install --> terminal
    install --> registry
```

The `registry`, `projects`, and `terminal` components call no other component and no network service. The `resume` component calls `registry` and `terminal`. The `sessions` component calls `registry` and `terminal`. It also reads the processes on a tty with `ps` and sends `SIGTERM`. The `cli` component calls `projects` from `ccl project`, and from `ccl open`, `ccl resume`, and `ccl restore` to read the Remote Control setting. It calls `resume` from `ccl resume`, and `sessions` from `ccl open`. `ccl list` calls `registry` to reconcile, and `ccl list` and `ccl close` build the real `terminal` adapter. The registry reads window and process state through interfaces that its callers inject. The `terminal` component calls `/usr/bin/osascript` on the local machine. The `lifecycle` component calls `sessions` to close, `resume` to reopen, and `registry` to reconcile. The `cli` component calls `lifecycle` from `ccl snapshot`, `ccl restore`, `ccl update`, `ccl restart`, and `ccl job-run`. The `lifecycle` component also runs `/bin/launchctl`, `brew`, and `claude` as processes. The `install` component calls `lifecycle` for the process runner, `terminal` for the window probe, and `registry` to drop the old hub session entry. It runs `/usr/bin/codesign` and `/bin/launchctl`. The `cli` component calls `install` from `ccl install`, `ccl uninstall`, `ccl probe`, and the two Automation checks of `ccl doctor`. The `cli` component runs `git` to read the branch of each project. The doctor also runs `brew`, `claude`, `pmset`, and `defaults` for its read-only checks.

The `tui` component calls no other component. It defines a `Backend` interface that the `cli` component implements over `projects`, `registry`, `sessions`, `resume`, and `lifecycle`. The `cli` component calls `tui` from `ccl tui` and from `ccl` with no arguments on a terminal.
