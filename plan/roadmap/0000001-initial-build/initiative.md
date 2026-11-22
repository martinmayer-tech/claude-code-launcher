---
title: "Initiative: 0000001 - Initial build"
summary: "Builds ccl, a Go CLI that opens, closes, resumes, and updates visible Claude Code sessions with Remote Control, driven from a hub session."
status: "proposed"
---
# Initiative: 0000001 - Initial build

**Goal:** Build `ccl`, a macOS command-line tool in Go. It opens visible Terminal windows that run Claude Code with Remote Control on, so the human can drive them from the Claude phone app. It closes and resumes those sessions and updates Claude Code through Homebrew. A hub session coordinates every other session.

**Branch:** initiative/0000001-initial-build

**Status:** proposed

**Position:** 1

**Speed:** standard

**Step CI fixes:** allowed

**Concurrency:** 3

## Stop conditions

- A step prints a `Blocked:` line.
- A step's CI fails twice after its own fix attempt.
- A step meets a fork that no `## Decisions` row covers.

## Schema changes

**Unpredicted additive changes:** stop

| Step | Component | Change | Kind |
|------|-----------|--------|------|
| 1 | none | none | none |
| 2 | none | none | none |
| 3 | none | none | none |
| 4 | none | none | none |
| 5 | none | none | none |
| 6 | none | none | none |
| 7 | none | none | none |
| 8 | none | none | none |
| 9 | none | none | none |
| 10 | none | none | none |
| 11 | none | none | none |
| 12 | none | none | none |

## Dependencies

| Step | Name | Kind | Purpose |
|------|------|------|---------|
| 1 | none | none | none |
| 2 | none | none | none |
| 3 | none | none | none |
| 4 | none | none | none |
| 5 | none | none | none |
| 6 | none | none | none |
| 7 | none | none | none |
| 8 | none | none | none |
| 9 | none | none | none |
| 10 | none | none | none |
| 11 | none | none | none |
| 12 | none | none | none |

## Decisions

| Step | Fork | Pre-approved answer | Bump effect |
|------|------|---------------------|-------------|
| 1 | none | none | none |
| 2 | none | none | none |
| 3 | none | none | none |
| 4 | none | none | none |
| 5 | none | none | none |
| 6 | none | none | none |
| 7 | none | none | none |
| 8 | none | none | none |
| 9 | none | none | none |
| 10 | none | none | none |
| 11 | none | none | none |
| 12 | none | none | none |

## Baselines

| Step | Target | Baseline | Source |
|------|--------|----------|--------|
| 1 | none | none | none |
| 2 | none | none | none |
| 3 | none | none | none |
| 4 | none | none | none |
| 5 | none | none | none |
| 6 | none | none | none |
| 7 | none | none | none |
| 8 | none | none | none |
| 9 | none | none | none |
| 10 | none | none | none |
| 11 | none | none | none |
| 12 | none | none | none |

## Criteria

| Step | Criterion | Noise and margin | Checked in |
|------|-----------|------------------|------------|
| 1 | none | none | none |
| 2 | none | none | none |
| 3 | none | none | none |
| 4 | none | none | none |
| 5 | none | none | none |
| 6 | none | none | none |
| 7 | none | none | none |
| 8 | none | none | none |
| 9 | none | none | none |
| 10 | none | none | none |
| 11 | none | none | none |
| 12 | none | none | none |

## P1 skips

| Step | Skip P1 | Reason |
|------|---------|--------|
| 1 | no | Added after the chart. The human sets this at P1. |
| 2 | no | Added after the chart. The human sets this at P1. |
| 3 | no | Added after the chart. The human sets this at P1. |
| 4 | no | Added after the chart. The human sets this at P1. |
| 5 | no | Added after the chart. The human sets this at P1. |
| 6 | no | Added after the chart. The human sets this at P1. |
| 7 | no | Added after the chart. The human sets this at P1. |
| 8 | no | Added after the chart. The human sets this at P1. |
| 9 | no | Added after the chart. The human sets this at P1. |
| 10 | no | Added after the chart. The human sets this at P1. |
| 11 | no | Added after the chart. The human sets this at P1. |
| 12 | no | Added after the chart. The human sets this at P1. |

## Steps

| Step | Feature id | Title | Backlog entries | Bump | Version | Status | Lane | After |
|------|------------|-------|-----------------|------|---------|--------|------|-------|
| 1 | 0000002-scaffold-and-gates | Scaffold and quality gates | 0000003 | minor |  | pending | core |  |
| 2 | 0000004-terminal-adapter | Terminal adapter | 0000005 | minor |  | pending | terminal | 1 |
| 3 | 0000006-session-registry | Session registry | 0000007 | minor |  | pending | registry | 1 |
| 4 | 0000008-repo-catalogue | Repo catalogue | 0000009 | minor |  | pending | repos | 1 |
| 5 | 0000010-open-session | Open a session with Remote Control | 0000011 | minor |  | pending | sessions | 2-4 |
| 6 | 0000012-list-close-sessions | List and close sessions | 0000013 | minor |  | pending | sessions | 5 |
| 7 | 0000014-resume-session | Resume a past session | 0000015 | minor |  | pending | resume | 5 |
| 8 | 0000016-snapshot-restore | Snapshot, close all, and restore | 0000017 | minor |  | pending | lifecycle | 6, 7 |
| 9 | 0000018-update-restart | Update and restart as a launchd job | 0000019 | minor |  | pending | lifecycle | 8 |
| 10 | 0000020-hub-session | Hub session | 0000021 | minor |  | pending | hub | 6 |
| 11 | 0000022-hub-supervisor | Hub supervisor | 0000023 | minor |  | pending | hub | 9, 10 |
| 12 | 0000024-install-doctor-guide | Install, doctor, and user guide | 0000025 | minor |  | pending | core | 11 |

## Merges

The merge queue adds one row for each step it merges. See the merge queue section of the roadmap standards.

| Step | PR | Merge commit | Version | Merged at |
|------|----|--------------|---------|-----------|
