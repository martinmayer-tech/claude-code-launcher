# Verification report

The run built `ccl` from the branch and ran it against copies of the real session data. Each copy sat in a throwaway home folder with the real `sessions.json`, the Claude Code session files, and the project store. The installed `ccl` 0.36.5 ran on a second copy for comparison. The run started no server and wrote nothing to the real data folder.

| Criterion | Method | Outcome | Observation |
|-----------|--------|---------|-------------|
| REQ-001 AC-1: real data stays unchanged | Checksum of the real `sessions.json` before and after `go test -race ./...` with the real `HOME` | verified | The SHA-256 checksum stayed the same |
| REQ-001 AC-2: the guard fails closed | `TestReq001GuardRefusesADataFolderOutsideTheTempHome` sets `HOME` outside the root and calls the guard | verified | The guard returned an error that named the data folder |
| REQ-002 AC-1: the row returns | `ccl list --json` on a copy, with the branch binary and with 0.36.5 | verified | `claude-code-launcher-4` read `running` with the branch binary and `exited` with 0.36.5 |
| REQ-002 AC-2: a reused tty | `TestReq002AnExitedEntryNeverTakesAnID` | verified | The entry kept its id and read `exited` |
| REQ-002 AC-3: two rows hold the id | `TestReq002OnlyTheLatestExitedRowReturns` and `TestReq002AReturnedRowKeepsTheOtherRowExited`, in both name orders | verified | Only the later row read `running`, also after a second reconcile |
| REQ-002 on real data with a moved row | A copy with `claude-code-launcher-4` moved to `ttys999` | verified | The branch binary returned `claude-code-launcher-3`, which still held the id on `ttys004` |
| REQ-003 AC-1: an exited row hides nothing | A copy with both rows for the id moved to `ttys999`, then `ccl list` | verified | The branch binary listed `external-35602` in `/Users/martinmayer/d/claude-code-launcher`. 0.36.5 listed no external row |
| REQ-003 AC-2: a live row still hides its id | The first copy, then `ccl list` | verified | The branch binary listed no external row for the session that `claude-code-launcher-4` holds |
| Design AC-5: the real row after install | none | not-verifiable | The install runs after the human merges the PR. The copy run shows the same result |
