# Dependency Graph

> Living document. Shows which component calls which.

Last updated: 0000052-session-tui

```mermaid
flowchart LR
    cli --> projects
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
    cli --> hub
    hub --> terminal
    hub --> registry
    hub --> lifecycle
    cli --> install
    install --> hub
    install --> lifecycle
    install --> terminal
```

The `registry`, `projects`, and `terminal` components call no other component and no network service. The `resume` component calls `registry` and `terminal`. The `sessions` component calls `registry` and `terminal`. It also reads the processes on a tty with `ps` and sends `SIGTERM`. The `cli` component calls `projects` from `ccl project`, and from `ccl open`, `ccl resume`, and `ccl restore` to read the Remote Control setting. It calls `resume` from `ccl resume`, and `sessions` from `ccl open`. `ccl list` calls `registry` to reconcile, and `ccl list` and `ccl close` build the real `terminal` adapter. The `hub` component calls `registry` and `terminal`. It also calls `lifecycle` for the job lock and the job phase, and it runs `/bin/launchctl` to load its launch agent. The `cli` component calls `hub` from `ccl hub start`, `ccl hub ensure`, and `ccl hub agent`, and passes it the process list from `resume` and the status file path from `lifecycle`. The registry reads window and process state through interfaces that its callers inject. The `terminal` component calls `/usr/bin/osascript` on the local machine. The `lifecycle` component calls `sessions` to close, `resume` to reopen, and `registry` to reconcile. The `cli` component calls `lifecycle` from `ccl snapshot`, `ccl restore`, `ccl update`, `ccl restart`, and `ccl job-run`. The `lifecycle` component also runs `/bin/launchctl`, `brew`, and `claude` as processes. The `install` component calls `hub` for the hub folder and the agent, `lifecycle` for the process runner, and `terminal` for the window probe. It runs `/usr/bin/codesign` and `/bin/launchctl`, and `claude` in the hub folder. The `cli` component calls `install` from `ccl install`, `ccl uninstall`, `ccl probe`, and the three Automation checks of `ccl doctor`. The doctor also runs `brew`, `claude`, `pmset`, and `defaults` for its read-only checks.

The `tui` component calls no other component. It defines a `Backend` interface that the `cli` component implements over `projects`, `registry`, `sessions`, `resume`, and `lifecycle`. The `cli` component calls `tui` from `ccl tui` and from `ccl` with no arguments on a terminal.
