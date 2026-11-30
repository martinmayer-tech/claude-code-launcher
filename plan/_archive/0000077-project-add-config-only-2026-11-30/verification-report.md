# Verification report - 0000077-project-add-config-only

The agent built `ccl` with `go build ./src/cli/cmd/ccl`. It ran the binary with a temporary `HOME` that trusted a new git folder, so no real registry changed.

| Criterion | Method | Outcome | Evidence |
|-----------|--------|---------|----------|
| AC-1 of REQ-001: no open call | `TestReq001AddOpensNoWindow` and the real binary | verified | The fake opener saw 0 calls. In the real run, `ccl project add` exited 0, `ccl list` printed `no sessions`, and no window opened. |
| AC-2 of REQ-001: help pages | `TestReq001ProjectAddPageSaysItOpensNoWindow` and `ccl project add --help` | verified | The page says `Saves the project and opens no window.` The `ccl --help` line reads `Adding one opens no window`. |
| AC-3 of REQ-001: contract | A read of `src/projects/docs/interface-contract.md:35` | unverified (docs only) | The row says that add opens no window and starts no session. |
| JSON keys | `TestReq001AddJSONHoldsNameAndPathOnly` and `ccl --json project add` | verified | The output was `{"name":"two","path":"..."}`. |
| AC-1 of REQ-002: success line | `TestReq002AddPrintsTheNextCommand` and the real binary | verified | The output was `Added project demo (...). Run 'ccl open demo' to start a session.` with exit 0. |
