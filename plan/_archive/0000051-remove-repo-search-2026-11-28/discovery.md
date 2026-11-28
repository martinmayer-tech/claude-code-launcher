---
title: "Discovery - 0000051-remove-repo-search"
summary: "Raw discovery-pass findings: what the orchestrator knew before coaching began."
---
# Discovery - 0000051-remove-repo-search

## Header (all modes)

| Field | Value |
|-------|-------|
| Adoption mode detected | `standard-iterative` |
| Detection signal | Source in `src/` beside `plan/_archive/` |
| Git pre-flight | Branch `feat/0000051-remove-repo-search`, cut by the driver from the initiative branch |
| Skills inbox | empty |
| Track | full |

## Mode Findings

### Standard Iterative

- Current version (`docs/about.md`): `0.14.0`
- Prior features (`plan/_archive/`): 0000050-remote-control-setting is the newest. It added the per-project `remote-control` file and the `remoteControl` registry field.
- Component map: `projects` owns `~/Library/Application Support/ccl/projects/{name}/`. `repos` owns `~/.ccl/repos.json` and scans roots. `cli` holds `ccl repos`, `ccl open`, and `ccl resume`.
- Fault source: `cli/open.go` `openRepoFolder` accepts a path or a name that `repos.Resolve` finds under the roots. `cli/resume.go` calls it. `cli/repos.go` lists the catalogue.
- Existing state: `repos` holds config, scan, resolve, and name files, each with tests. `cli` tests use `withRepoEnv` and `gitRepo` from `repos_test.go`.
- Constraint: the `go.mod` module has no third-party requirement. Step 3 adds none.
- Destructive data change: removal of the `repos` component and its data contract for `~/.ccl/repos.json`. Hard Limit 4 stops the step for human approval.
- Queue: no items name step 3.
