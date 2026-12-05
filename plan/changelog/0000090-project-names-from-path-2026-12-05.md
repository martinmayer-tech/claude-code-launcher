# Changelog (0000090-project-names-from-path, 05 Dec 2026)

**Feature:** Project names from the path
**Version:** set by the merge queue at merge
**PR:** pending

## What changed

- `ccl project add` names a folder under the projects folder after its relative path, joined with hyphens. `~/d/ravintio/zero` becomes `ravintio-zero`.
- A folder directly under the projects folder, and a folder outside it, keep their folder name. `--name` still overrides the default.
- The new `ccl project root [path]` command prints or sets the projects folder. The default is `~/d`.
- The `projects` component owns a new `root` file in the `ccl` data folder (ADR-0000036).
- The TUI add prompt offers the same default name. `tui.Backend` gains `DefaultName`.
- Existing projects keep their names.

## Why

On 2026-12-01 the human renamed eight projects by hand, because nested folders got generic names.

## Deviations

- The step split the planned units so that each code unit changes one production file.

## Validation results

- `go test ./...` and `golangci-lint run` pass.

## Skipped phases

None.
