# Verification report - 0000014-resume-session

The agent ran `go test -race -count=1 -v ./src/resume ./src/cli`. It built `ccl` with `go build` and ran the binary against real transcripts and bad inputs. The agent opened no Terminal window and ran no real `claude --resume`. The unattended session has no Automation grant and must not touch the human's live sessions.

| Criterion | Method | Outcome | Observation |
|-----------|--------|---------|-------------|
| REQ-001 AC-1 | Ran `TestReq001NormalTranscript` and `TestReq001TitleOrder` | verified | Folder, id, entrypoint, and the custom title come back. The title order is custom, AI, then prompt. |
| REQ-001 AC-2 | Ran `TestReq001HostileTranscriptsNeverPanic` with 8 hostile files | verified | No panic. Each file returns the fields it holds, and an unknown record never sets the folder. |
| REQ-001 AC-3 | Ran `TestReq001LargeTranscriptReadsOnlyHeadAndTail` with a 5 MiB fixture | verified | The counting reader served at most 128 KiB, and the tail title came back. |
| REQ-002 AC-1 | Ran `TestReq002MatchesByRecordFolder` | verified | The transcript in a misleading folder matches by its record folder. The decoy does not match. |
| REQ-002 AC-2 | Ran `TestReq002SkipRules` | verified | A `-p` run, an empty file, a file with no folder, a text file, and a `.jsonl` folder are all skipped. |
| REQ-002 AC-3 | Ran `TestReq002NewestFirstAndEmptyCases` and `TestReq002ResumeEmptyList` | verified | Newest first. An empty repo prints a message and exits 0. |
| REQ-003 AC-1 | Ran `TestReq003LauncherArgv` and `TestReq003ResumeOpensWindow` | verified | The terminal receives `claude --resume abc-123 --name api --remote-control api`. The launcher script holds the same quoted line. |
| REQ-003 AC-2 | Ran `TestReq003WritesRegistryEntry` | verified | One entry with the id, window id, tty, repo path, and status `running`. |
| REQ-003 AC-3 | Ran `TestReq003FindSession` and `TestReq003ResumeBadIDsExitTwo` | verified | An ambiguous prefix names both ids. A bad id and an unknown id exit 2. No window opened. |
| REQ-004 AC-1 | Ran `TestReq004OpenByProcess` and `TestReq004OpenSessionExitsOne` | verified | A `claude --resume abc-123` process makes the command exit 1 with no window. A `ccl` line that holds the id does not count. |
| REQ-004 AC-2 | Ran `TestReq004OpenByRegistryTTY` | verified | The error names entry `web`. |
| REQ-004 AC-3 | Ran `TestReq004ClosedSessionResumes` | verified | The entry updates in place and the resume succeeds. |
| REQ-005 AC-1 | Ran `TestReq005EarlyExitThenFallback` with a fake clock | verified | The second launch holds `--settings {"remoteControlAtStartup":true}`. The first window closed. |
| REQ-005 AC-2 | Ran `TestReq005TwoEarlyExitsFail` and `TestReq005ResumeFailureExitsOne` | verified | `ErrResumeFailed`, exit 1, both windows closed, no registry entry. |
| REQ-005 AC-3 | Ran `TestReq005HealthyFirstAttemptOpensOneWindow` | verified | One window and 10 clock ticks. |
| Brief: list real sessions | Ran `ccl resume` on the main repo folder | verified | 3 interactive sessions came back with id, time, and title. |
| Brief: skip `-p` sessions | Ran `ccl resume` on this step's worktree | verified | The worktree transcript holds `entrypoint` `sdk-cli`, so the list is empty. |
| Brief: bad calls | Ran `ccl resume /nonexistent`, a bad id, and an unknown id | verified | Each prints a usage error and exits 2. An empty folder prints a message and exits 0. |
| Chart: a real `claude --resume` shows Remote Control | Needs a claude.ai login and an Automation grant | not-verifiable | The human runs `ccl resume {repo} {id}` and records the result. |
| Brief: CI job passes on macOS | Needs a GitHub Actions run | not-verifiable | The first CI run on the PR checks it. |

Local gate results:

- `gofumpt -l .` printed nothing.
- `golangci-lint run ./...` reported 0 issues.
- `govulncheck ./...` found no vulnerability.
- `go test -race ./...` passed with 92.7% statement coverage in total and 93.4% in `src/resume`.
- `scripts/coverage-gate.sh 80` and `scripts/file-gates.sh .` passed.
- `go.mod` holds no `require` line.
