---
title: "Initiative: 0000089 - ccl backlog sweep"
summary: "Names projects after their path, stamps the version at install, adds a TUI image script, and fixes a stale docs link."
status: "delivered"
---
# Initiative: 0000089 - ccl backlog sweep

**Goal:** the four open `ccl` backlog entries ship. `ccl project add` names a nested folder after its path under `~/d`. An install reports the release version. One script renders the TUI images. The registry docs hold no stale link.

**Branch:** initiative/0000089-ccl-backlog-sweep

**Status:** delivered

**Position:** 5

**Speed:** standard

**Step CI fixes:** allowed

**Concurrency:** 3

## Stop conditions

- A step prints a `Blocked:` line.
- A step's CI fails twice after its own fix attempt.
- A step meets a fork that no `## Decisions` row covers.
- A step needs a destructive data change. Hard Limit 4 allows no pre-approval.

## Schema changes

**Unpredicted additive changes:** stop

| Step | Component | Change | Kind |
|------|-----------|--------|------|
| 1 | projects | A `root` file in the ccl settings folder holds the projects folder path, next to the `motion` file | additive |
| 2 | none | none | none |
| 3 | none | none | none |
| 4 | none | none | none |

## Dependencies

| Step | Name | Kind | Purpose |
|------|------|------|---------|
| 1 | none | none | none |
| 2 | none | none | none |
| 3 | `freeze` v0.2.2 at `~/go/bin/freeze` | library | A dev tool, not linked into `ccl`. The script calls it to render captured TUI frames to PNG. |
| 4 | none | none | none |

## Decisions

| Step | Fork | Pre-approved answer | Bump effect |
|------|------|---------------------|-------------|
| 1-4 | The P0 baseline would run the pack suite, which CI doesn't run | Run `go test ./...` and the repo's CI gates as the baseline. Skip the pack suite. | none |
| 1-4 | An inline unit has no `RED:` line | Log a `RED:` line with the failing test before each unit's code, and a `GREEN:` line after. Write each `Done:` line as `({class}, {tier}, {effort}, {timestamp})`. | none |
| 1-4 | Ship order | Archive `plan/current/`, write the build report and the run retrospective, and push them before writing `ready` | none |
| 1-4 | Lint | Run `golangci-lint run` before each unit commit, and log a `Lint:` line with the result | none |
| 1-4 | A `Blocked:` line | Leave it in the build log. Only a `Resolved:` line ends a stop. Never edit or reword a `Blocked:` line. | none |
| 1-4 | A step finds a pack gap | File it as an uncommitted entry in `~/d/ravintio/zero` with `ravintio-file-backlog`. File `ccl` gaps in this repo. | none |
| 1 | The projects folder setting | Add `ccl project root [path]`. With no argument it prints the folder. The default is `~/d`. | none |
| 1 | The default name | If the folder sits under the projects folder, join each part of the relative path with a hyphen. Otherwise use the folder name. `--name` still overrides it. | none |
| 1 | Existing projects | Leave their names as they are. The step renames nothing. | none |
| 1 | The TUI add prompt | Fill the name prompt with the same default name as `ccl project add` | none |
| 2 | Where the version comes from | Add `scripts/install.sh`. It reads the newest tag with `git describe --tags --abbrev=0`, builds with `-ldflags`, and runs `ccl install`. | none |
| 2 | A binary that reports `dev` | `ccl install` prints a warning that names `scripts/install.sh`, and still installs | none |
| 3 | Script flags | `scripts/render-tui-images.sh {capture dir} {output dir}` reads stdin from `/dev/null`. It uses `--theme github` and a white background for `light-*` files, at 100 by 30 cells. | none |
| 3 | A glyph renders as a box in `freeze` | Note the gap in the script's help text. The step adds no font. | none |
| 4 | The link target | Point the link at `plan/_archive/0000076-tui-projects-and-colour-initiative-2026-11-30/initiative.md` | none |

## Baselines

| Step | Target | Baseline | Source |
|------|--------|----------|--------|
| 1 | `ccl project add ~/d/ravintio/zero` names the project `ravintio-zero` | It names it `zero` | `filepath.Base` in `src/cli/project.go:128` on v0.25.0 |
| 2 | An install through the script reports the tag | A plain `go build` and install reports `ccl dev` | The coordinator's install on 2026-11-30 |
| 3 | One command renders every capture | Each step wrote its own shell loop | Entry 0000085 and the 0000080 retrospective |

## Criteria

| Step | Criterion | Noise and margin | Checked in |
|------|-----------|------------------|------------|
| 1 | A test covers a nested folder, a folder directly under the projects folder, and a folder outside it | No noise | local |
| 2 | A test sees the `dev` warning, and `scripts/install.sh` installs a binary that prints the newest tag | No noise | local |
| 3 | The script renders every `.ansi` file in a test folder to PNG and exits 0 in under 30 seconds | Runs take a few seconds, well inside the margin | local |
| 4 | `grep -rn "plan/current-initiative" src` finds no match | No noise | local |

## P1 skips

| Step | Skip P1 | Reason |
|------|---------|--------|
| 1 | no | The step changes code. |
| 2 | no | The step changes code. |
| 3 | no | The step adds a script. |
| 4 | yes | The step changes one docs link, with the exact target in `## Decisions`. |

## Steps

| Step | Feature id | Title | Backlog entries | Bump | Version | Status | Lane | After |
|------|------------|-------|-----------------|------|---------|--------|------|-------|
| 1 | 0000090-project-names-from-path | Project names from the path | 0000086 | minor | 0.27.0 | merged | cli | |
| 2 | 0000091-install-stamps-the-version | Install stamps the release version | 0000087 | minor | 0.26.0 | merged | scripts | |
| 3 | 0000092-script-renders-the-tui-images | A script renders the TUI images | 0000085 | patch | 0.27.1 | merged | scripts | |
| 4 | 0000093-fix-the-stale-initiative-link | Fix a stale initiative link | 0000088 | patch | 0.26.1 | merged | docs | |

## Merges

The merge queue adds one row for each step it merges. See the merge queue section of the roadmap standards.

| Step | PR | Merge commit | Version | Merged at |
|------|----|--------------|---------|-----------|
| 2 | #68 | tag v0.26.0 | 0.26.0 | 2026-12-05T01:58:48Z |
| 4 | #70 | tag v0.26.1 | 0.26.1 | 2026-12-06T02:32:14Z |
| 1 | #72 | tag v0.27.0 | 0.27.0 | 2026-12-06T02:42:32Z |
| 3 | #71 | tag v0.27.1 | 0.27.1 | 2026-12-06T03:23:16Z |
