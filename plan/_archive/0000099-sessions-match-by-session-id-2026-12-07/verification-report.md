---
title: "Verification report - 0000099-sessions-match-by-session-id"
summary: "What the agent ran and observed for each acceptance criterion."
---
# Verification report

The agent built `ccl` from this branch into a scratch folder and ran it with `HOME` set to a scratch folder. The registry held two entries: `hub`, with its repo path set to the old hub folder, and `api`.

| Criterion | Method | Outcome | Evidence |
|-----------|--------|---------|----------|
| REQ-001 AC-1 | `TestReq001ReusedTTYMatchesBySessionID` | verified | The entry with id `b` reads `running`. The stale entry reads `exited`. |
| REQ-001 AC-2 | The same test, entry `noid` | verified | It reads `running`. |
| REQ-001 AC-3 | `TestReq001NamesSessionForms`, id `abc` against `abcd` | verified | No match. |
| REQ-002 AC-1 | `TestReq002RemoveByRepoPath` | verified | It returns 1 and `api` stays. |
| REQ-002 AC-2 | `TestReq002RemoveByRepoPathUnknownPath` | verified | It returns 0 with no error. |
| REQ-003 AC-1 | `ccl install --no-probe` on the scratch registry | verified | Exit 0. `sessions.json` lists `api` only. |
| REQ-003 AC-2 | The same run | verified | `api` stays. A second run exits 0. |
| REQ-003 AC-3 | `TestReq003InstallRunsWithNoRegistry` | verified | Install succeeds with no registry. |

The agent did not run `ccl list` against a live Terminal. The session-id match rests on the fake process lister in tests. A live check belongs to the human. The chart criteria for step 1 run locally and need no live Terminal.
