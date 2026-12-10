# Verification report - 0000122-project-groups

## What ran

- The agent ran `go test -race ./...` with coverage. Every package passed, and coverage was 91.9%.
- The agent ran `go test ./...` in a clean clone of `HEAD`. OS gap: local macos, CI ubuntu.
- The agent built `ccl` and ran it with a temporary `HOME` that held two trusted folders with no `.git`.

## Coverage of the criteria

| Criterion | Test |
|-----------|------|
| REQ-001 AC-1 | `TestReq001GroupsFollowRenameAndRemove` |
| REQ-001 AC-2 | `TestReq001BadAddNamesEachOneAndWritesNothing` |
| REQ-002 AC-1 | `TestReq002GroupRoundTrip` |
| REQ-002 AC-2 | `TestReq002GroupHelpPages` |
| REQ-003 AC-1 | `TestReq003OpenGroupOpensOneWindowPerProjectInOrder` |
| REQ-003 AC-2 | `TestReq003OpenGroupKeepsGoingAfterAFailure` |
| REQ-003 AC-3 | `TestReq003OpenGroupUsageErrors` |

## Observed behaviour

| Criterion | Method | Outcome | Evidence |
|-----------|--------|---------|----------|
| REQ-001 AC-1 | Real binary | verified | After `project rename a b` the group listed `c, b`. After `project remove b` it listed `c`. |
| REQ-001 AC-2 | Real binary | verified | A taken name with two unknown projects exited 1 and named all three |
| REQ-002 AC-1 and AC-2 | Real binary | verified | Add, list, `--json`, remove, and the `group` help page behaved as written. The folder and files had modes 0700 and 0600. |
| REQ-003 AC-1 | Fake terminal only | not-verifiable | A real run opens Terminal windows that run `claude`. The human runs `ccl open --group {group}` once. |
| REQ-003 AC-2 | Real binary, two folders with no `.git` | verified | Both failures printed with the project name, in group order, and the command exited 1 |
| REQ-003 AC-2, a window after a failure | Fake terminal only | not-verifiable | As for AC-1 |
| REQ-003 AC-3 and bad groups | Real binary | verified | `--name` with `--group` exited 2, an unknown group exited 1, and `../x` exited 2 |

## Fixes from this phase

- The binary called a bad group name an invalid project name. It now says `invalid group name`, and a rebuilt binary showed that.
- A review found that Finder's `.DS_Store` in `groups/` would list as a group. The store now skips it.
