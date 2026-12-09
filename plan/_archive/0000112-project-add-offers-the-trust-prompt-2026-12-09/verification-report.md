# Verification report - 0000112-project-add-offers-the-trust-prompt

## What ran

- The agent ran `go test -race ./...` with coverage. Every package passed, and coverage was 92.1%.
- The agent ran `go test ./...` in a clean clone of `HEAD` with `clean-clone-test.mjs`.
- The agent built the `ccl` binary and ran it with a temporary `HOME`. The home held an empty `~/.claude.json` and one git folder.

## Criteria

| Criterion | Method | Outcome | Evidence |
|-----------|--------|---------|----------|
| REQ-001 AC-1 | Unit test with a fake terminal and a state file that turns trusted on open | verified | `TestReq001TrustOfferAddsAfterTheWindowMakesTheFolderTrusted` passes. One `claude` window opened in the folder, and the project saved. |
| REQ-001 AC-2 | Unit test with a state file that never turns trusted | verified | `TestReq001TrustOfferFailsWhenTheFolderNeverTurnsTrusted` passes. The error names the folder and no project saved. |
| REQ-001 AC-3 | Unit tests for no, empty, `--json`, and no terminal | verified | `TestReq001TrustOfferOpensNoWindowWithoutYesJSONOrTerminal` passes. No window opened in any case. |
| REQ-001 `--json` and no terminal on the real binary | `ccl project add` and `ccl --json project add` on an untrusted folder | verified | Both exit 1 and name the folder. The text run asked no question. `~/.claude.json` still held `{"projects":{}}`, and no launcher folder appeared. |
| REQ-001 help page | `ccl project add --help` on the real binary | verified | The page says it opens no window unless the folder is untrusted and the human answers yes. |
| REQ-002 AC-1 to AC-3 | Unit tests with the fake backend | verified | `TestReq002*` in `src/tui/trust_test.go` pass |
| REQ-002 backend | Unit tests with a fake terminal | verified | `TestReq002Backend*` in `src/cli/project_trust_test.go` pass |
| Initiative criterion | The two REQ-001 tests that cover a trusted and an untrusted folder | verified | The add succeeds when the state file turns trusted after the window opens. It fails and names the folder when it never does. |
| A yes answer on the real binary | Not run | not-verifiable | It opens a real Terminal window that runs `claude`. The unattended run uses the fake terminal. The human answers yes once on a new folder. |
