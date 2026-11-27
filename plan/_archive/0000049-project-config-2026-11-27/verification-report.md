# Verification report - 0000049-project-config

The agent built `ccl` with `go build` and ran it against a temporary `HOME` and a temporary repo folder. `ccl project add` for a trusted folder opens a real Terminal window, so the agent did not run that path against the real Terminal.

| Criterion | Method | Outcome | Evidence |
|-----------|--------|---------|----------|
| REQ-001 AC-1: parent trust does not count | CLI run with a `~/.claude.json` that trusts the parent | verified | `ccl project add {folder}` exit 1. The error names the folder. No `projects/` folder appeared. |
| REQ-001 AC-2: missing key fails closed | CLI run with `{"x":1}` | verified | Exit 1. The error names the file and `"projects"`. |
| REQ-001 AC-2: missing file fails closed | CLI run with no file | verified | Exit 1. The error names the file and the key. |
| REQ-001 AC-3: trusted entry passes | Fake `~/.claude.json` in tests | verified (tests) | `TestReq001TrustedEntryPasses`, `TestReq002AddThenListInNewCall` |
| REQ-002 AC-1: add writes the path file | Fake terminal in tests | verified (tests) | `TestReq002AddThenListInNewCall`, `TestReq002AddWritesPathFile` |
| REQ-002 AC-1: real first session opens | Would open a Terminal window | not-verifiable | The run avoids a real window. The fake terminal covers the call. |
| REQ-002 AC-2: taken name fails | Fake data folder in tests | verified (tests) | `TestReq002AddNameFlagAndTakenName` |
| REQ-002 AC-3: failed open keeps the project | Fake opener error in tests | verified (tests) | `TestReq002FailedOpenKeepsProject` |
| REQ-003 AC-1: a new process lists the project | CLI run in a new process over a seeded project folder | verified | `ccl project list` and `--json` printed the name and path, exit 0. |
| REQ-003 AC-2: first run lists nothing | CLI run with no `projects/` folder | verified | Exit 0, `no projects. Run ccl project add {path}.` |
| REQ-004 AC-1: remove keeps the repo | CLI run | verified | The project left the list and the repo folder stayed. |
| REQ-004 AC-2: a name with a separator fails | CLI run with `../x` | verified | Exit 2. |
