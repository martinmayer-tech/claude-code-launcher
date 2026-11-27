# Verification report - 0000054-launcher-cleanup

The agent built `ccl` with `go build ./src/cli/cmd/ccl` and ran it against the real `claude` CLI.

| Criterion | Method | Outcome | Evidence |
|-----------|--------|---------|----------|
| REQ-002 AC-1: real JSON gives `logged in with claude.ai` | CLI run of `ccl doctor` | verified | The `claude-auth` line read `ok   claude-auth: logged in with claude.ai`. Exit 0 for that check. |
| REQ-002 AC-2: other output falls back to the first line | Test `TestReq003ClaudeAuthCheck` with `Logged in as a@b.c` | verified | Test passes in the clean clone. |
| REQ-001 AC-1: ended launcher gone, running one stays | `TestReq001ListRemovesTheLauncherOfAnEndedSession` and `TestReq001PruneKeepsRunningAndRemovesEnded` with the terminal fake and real files | verified | Both pass. The fake writes real launcher files and the test stats them. |
| REQ-001 AC-2: a young launcher stays | `TestReq001PruneKeepsYoungLauncher` | verified | Test passes. |
| REQ-001 AC-3: a failed window list removes nothing | `TestReq001PruneRemovesNothingWhenListFails` | verified | Test passes. |
| REQ-001 on real Terminal.app | `ccl list` with real windows | not-verifiable | The unattended session holds no Automation grant for Terminal, and a real run could open a permission prompt. The human can run `ccl list` and check the launchers folder. |
