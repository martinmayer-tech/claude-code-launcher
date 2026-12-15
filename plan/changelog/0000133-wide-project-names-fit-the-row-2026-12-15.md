---
title: "Changelog: 0000133 - Wide project names fit the row"
summary: "Closes entry 0000124 with evidence that no wide name reaches the row. No code changes."
status: "active"
version: "1.0.0"
---

# Changelog (0000133-wide-project-names-fit-the-row, 15 Dec 2026)

**Feature:** Wide project names fit the row
**Version:** set by the merge queue at merge
**PR:** pending

## What changed

- The step closes backlog entry 0000124 and deletes its folder.
- No file under `src/` changes.

## Why

`ValidName` allows only `[A-Za-z0-9._-]`, so every character is one cell wide. `Store.List` fails on a folder with any other name, so no wide name reaches the row.

## Deviations

None.

## Validation results

- A throwaway test confirmed `List` rejects a folder with an emoji name.
- `go test ./...` passed on the base commit with no baseline failures.

## Skipped phases

None.
