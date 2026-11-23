# Verification report - 0000006-session-registry

The step ships a Go package and no `ccl` command. The agent ran a scratch program outside the repo that imports the package, and the package tests. It started no service.

| Criterion | Method | Outcome | Observation |
|-----------|--------|---------|-------------|
| REQ-001 AC-1 | `TestReq001RoundTrip` | verified | Two entries return with every field equal. |
| REQ-001 AC-2 | Scratch program, then `ls -ld` and `ls -l` on its folder | verified | Folder `drwx------`, `sessions.json` and `sessions.lock` `-rw-------`. |
| REQ-001 AC-3 | Scratch program on a file with `schemaVersion` 2, then `cmp` | verified | The call failed and the file bytes stayed identical. |
| REQ-002 AC-1 | `TestReq002CrashKeepsOldFile` with a fault before the rename | verified | The old bytes stay and the folder holds only the two named files. |
| REQ-002 AC-2 | Scratch program with 20 goroutines, each on its own handle | verified | The file held 20 entries. The package test repeats this under the race detector. |
| REQ-003 AC-1 | `TestReq003FourStatuses` with fake listers | verified | The entries read `running`, `window-lost`, `exited`, and `unknown`. |
| REQ-003 AC-2 | `TestReq003ListerFailureGivesUnknown` | verified | Every entry reads `unknown` and no error returns. |
| REQ-003 AC-3 | Scratch program reconciled with the real `ps` and an empty window list, then read the file | verified | Status `exited` appears in `sessions.json`. |
| REQ-004 AC-1 | `TestReq004AddAndListSorted` | verified | Entries sort by name with timestamps set. |
| REQ-004 AC-2 | `TestReq004DuplicateAndMissingNames` | verified | Each call fails with its error and the bytes stay the same. |
| REQ-004 AC-3 | `TestReq004UpdateAndRemove` | verified | The update shows, name and `createdAt` stay fixed, and the list ends empty. |
| Brief: real Terminal windows | Needs the step 2 adapter | not-verifiable | The tests use fake listers. Step 5 joins the adapter to the registry. |
| Brief: macOS CI job passes | Needs a GitHub Actions run | not-verifiable | The first CI run on the PR checks it. The chart marks it `CI`. |

Local gate results:

- `gofumpt -l .` printed nothing.
- `golangci-lint run ./...` reported 0 issues.
- `govulncheck ./...` found no vulnerability.
- `go test -race ./...` passed with 91.7% coverage in `src/registry` and 93.4% for the module.
- `scripts/coverage-gate.sh 80` and `scripts/file-gates.sh .` passed.
