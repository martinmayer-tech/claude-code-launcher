# Dependency Graph

> Living document. Shows which component calls which.

Last updated: 0000018-update-restart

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
```

The `registry`, `repos`, and `terminal` components call no other component and no network service. The `resume` component calls `registry` and `terminal`. The `sessions` component calls `registry` and `terminal`. It also reads the processes on a tty with `ps` and sends `SIGTERM`. The `cli` component calls `repos` from `ccl repos` and `ccl open`, `resume` from `ccl resume`, and `sessions` from `ccl open`. `ccl list` calls `registry` to reconcile, and `ccl list` and `ccl close` build the real `terminal` adapter. The `hub` component calls `registry` and `terminal`. The `cli` component calls `hub` from `ccl hub start` and passes it the process list from `resume`. The registry reads window and process state through interfaces that its callers inject. The `terminal` component calls `/usr/bin/osascript` on the local machine. The `lifecycle` component calls `sessions` to close, `resume` to reopen, and `registry` to reconcile. The `cli` component calls `lifecycle` from `ccl snapshot`, `ccl restore`, `ccl update`, `ccl restart`, and `ccl job-run`. The `lifecycle` component also runs `/bin/launchctl`, `brew`, and `claude` as processes.
