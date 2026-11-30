# Verification report - 0000078-tui-project-actions

The agent built `ccl` with `go build ./src/cli/cmd/ccl`. It ran the binary with a temporary `HOME` that trusted two new folders, so no real registry changed. It drove the TUI in a pseudo terminal of 100 by 30 cells. It sent keys and SGR mouse sequences, and it read the project store with `ccl project list` after each step.

| Criterion | Method | Outcome | Evidence |
|-----------|--------|---------|----------|
| AC-1 of REQ-001: session counts | `TestReq001LeftPaneShowsSessionCounts` and the real TUI | verified | The test finds `alpha 2` and `beta 0`. The real run drew the left pane, but its diff output hides the spaces, so the run did not read the count. |
| AC-2 of REQ-001: detail pane | `TestReq001RightPaneShowsTheSelectedProject` and the real TUI | verified | The real run drew `Projects`, `Details`, `folder`, and `remote-control`. |
| AC-3 of REQ-001: stacked panes | `TestReq001PanesStackBelow80Columns` and the `stacked` image | verified | The 79-column screen puts `Details` below `Projects`. |
| REQ-002: add flow | `TestReq002*` and the real TUI | verified | In the real run, `a`, a folder path, `enter`, and `enter` added `second`. `ccl project list` then listed it. |
| REQ-003: remove | `TestReq003*` and the real TUI | verified | In the real run, `d` then `n` kept `second`. `d` then `y` removed it. |
| REQ-004: rename and Remote Control | `TestReq004*` and the real TUI | verified | In the real run, `t` turned `remote-control` on, and `e` renamed `demo2` to `renamed`. |
| REQ-004: `enter`, `o`, and `r` | `TestReq004EnterOAndRKeepTheirActions` | not-verifiable | The keys open a real Terminal window and need the Terminal grant. The fake-backend test covers them. |
| REQ-005: rename command | `TestReq005*` and the real binary | verified | `ccl project rename demo docs` printed `Renamed project demo to docs.` and exited 0. An unknown name exited 1, a bad name exited 2, and `--json` printed `{"name":"demo2","renamed":"docs"}`. |
| REQ-006: filter | `TestReq006*` and the real TUI | verified | In the real run, `/` and `sec` left `second` on screen, and `esc` brought `renamed` back. The run did not read the `filter:` line, and the tests cover it. |
| REQ-007: help and footer | `TestReq007*` and the real TUI | verified | In the real run, `?` listed `snapshot`, `restore`, `update`, `filter`, `rename`, and `remove`. The footer held `a add` and `e rename`. |
| REQ-008: mouse | `TestReq008*` and the real TUI | verified | In the real run, a click on the second project row and `t` turned Remote Control on for `second`. A wheel up and `t` turned it off for `renamed`. |
