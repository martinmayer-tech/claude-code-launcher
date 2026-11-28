# Verification report - 0000051-remove-repo-search

The agent built `ccl` with `go build ./src/cli/cmd/ccl` and ran it with a fake `HOME`. The fake home held an old `~/.ccl/repos.json`.

| Criterion | Method | Outcome | Evidence |
|-----------|--------|---------|----------|
| REQ-002 AC-1: `ccl repos` is gone | CLI run of `ccl repos` | verified | The command printed `unknown command "repos"` and exited 2. |
| REQ-002 AC-2: the component is gone | `TestReq002*` and a listing of `src/` | verified | `src/repos/` does not exist. `product.yml` holds no `repos` entry. |
| REQ-002 AC-3: `ccl project list` lists both projects | `TestReq002ProjectListReplacesRepos` | verified | The test passes. The real binary printed `no projects` for an empty home and exited 0. |
| REQ-001 AC: an unknown name fails | CLI run of `ccl open foo` and `ccl resume nope` | verified | Both printed `no project named` with the `ccl project add` hint and exited 1. |
| REQ-001 AC: a path or an invalid name fails | CLI run of `ccl open ./proj` and `ccl open ../x` | verified | Both printed `is not a project name` and exited 2. |
| REQ-001 AC: a known name opens its folder | `open_test.go` and `resume_test.go` with the terminal fake | verified | The tests pass. |
| REQ-001 on real Terminal.app | `ccl open {name}` with a real window | not-verifiable | The unattended session holds no Automation grant for Terminal. |
| REQ-001 with a real non-empty project list | `ccl project add` on a real folder | not-verifiable | `project add` refuses a folder that `~/.claude.json` does not trust, and the fake home holds none. Tests cover it. |
| REQ-003 AC-1: no shipped code names `.ccl` | `TestReq003NoShippedCodeNamesTheCclFolder` | verified | The test passes with no exempt file. |
| Old file untouched | `cat` of the fake `~/.ccl/repos.json` after every run | verified | The content is unchanged. |
| `ccl doctor` stays silent about the old file | CLI run of `ccl doctor` with the old file present | verified | Zero output lines name `repos.json`. |
| REQ-004 | none | dropped | The human dropped the doctor warning on 2026-11-28. |
