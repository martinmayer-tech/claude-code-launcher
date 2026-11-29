---
title: "Data Contract: install"
summary: "Defines the probe result file and the installed binary, which the install component owns."
status: "active"
version: "0.13.0"
---
# Data Contract - install

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Component:** install
**Feature:** 0000024-install-doctor-guide
**Owner:** install
**Schema Version:** 1.0.0

> This is the authoritative schema definition for this component's data.

## Files

### Probe result file

Path: `~/Library/Application Support/ccl/probe/{random}.json`. The folder has mode `0700` and each file has mode `0600`. The writer uses a temp file and a rename. Each probe deletes its file after it reads it.

| Field | Type | Nullable | Default | Constraints |
|-------|------|----------|---------|------------|
| status | string | no | none | `ok` or `fail`. |
| detail | string | no | `""` | At most 200 characters. |
| fix | string | no | `""` | Empty when the status is `ok`. |

The reader stops at 4 KiB. The file holds no token and no URL.

### Installed binary

Path: `~/.local/bin/ccl`. The file has mode `0755`. The installer writes it through a temp file and a rename, then signs it.

## Ownership

| Data | Owner | Other components |
|------|-------|------------------|
| The probe result file | install | none |
| The installed binary | install | none |
| The old hub plist, hub folder, health file, and supervisor log | none | `install` deletes them and writes none. |

## Migrations

`src/install/docs/migrations/proposed-probe-result-file.md` records the new file. The chart's fallback for unpredicted additive changes approved it.
