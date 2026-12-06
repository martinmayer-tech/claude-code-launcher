# Changelog (0000090-project-names-from-path, 06 Dec 2026)

**Feature:** Project names from the path
**Version:** set by the merge queue at merge
**PR:** pending

## What changed

- `ccl project add` names a folder below the projects folder after its relative path, with hyphens between the parts.
- `ccl project root [path]` prints or sets the projects folder. The default is `~/d`.
- The TUI name prompt offers the same default name.
- Existing projects keep their names.

## Why

A nested folder got a generic name such as `app`, so the human renamed projects by hand.

## Deviations

- The TUI shows a failed default name on a new line above the open prompt. The design named the status line, which an open prompt hides.

## Validation results

Every CI gate passed in a clean clone. A run of the built `ccl` with a temporary `HOME` verified all eight acceptance criteria.

## Skipped phases

None
