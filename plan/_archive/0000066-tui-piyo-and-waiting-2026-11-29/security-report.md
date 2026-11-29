# Security report - 0000066-tui-piyo-and-waiting

**Overall risk rating:** low

## Findings

| Finding | Location | Severity | Mitigation |
|---------|----------|----------|-----------|
| The registry reads files that Claude Code writes, and those files hold peer connection data | `src/registry/states.go` `fileStates.States` | Low | The reader decodes only `sessionId` and `status` into a local struct. It keeps nothing else and logs nothing. `TestReq002FileReaderDecodesTwoFields` covers a file with extra keys. Mitigated. |
| A hostile file in `~/.claude/sessions` can set a status for any session id | `src/registry/states.go` | Low | A file can only turn `running` into `waiting`, which changes a face and the status text. The user owns the folder. Not mitigated beyond that. |
| A large or broken file in the folder | `src/registry/states.go` | Low | A file that fails to decode is skipped. Each refresh reads the folder once. Mitigated. |
| `Update` starts a job that closes every session | `src/tui/model.go` `startUpdate`, `src/cli/tui_backend.go` `Update` | Low | A confirmation in the status line comes first. Any other key cancels. `TestReq001UpdateNeedsTwoPresses` and `TestReq001AnotherKeyCancelsTheUpdate` cover both paths. Mitigated. |
| The capture test writes files to a folder from an environment variable | `src/tui/capture_test.go` `TestCaptureFrames` | Low | The test skips unless the developer sets both variables, and it writes fixed file names. Mitigated. |
| Credential handling | whole change | none | The change reads and writes no token. The status text from `update.json` keeps the existing scrub of lines that hold `http`. |

## Risk register cross-check

- R-001 (the session file format changes): mitigated. A failed decode leaves `running`.
- R-002 (a glyph measures differently): mitigated. A width test and the images check each frame.
- R-003 (a snapshot drops a waiting session): mitigated. `Status.Live()` and `TestReq003SnapshotKeepsAWaitingSession` cover it.
- R-004 (the reader exposes data): mitigated, as in the first finding.

## Top actions before production

None.
