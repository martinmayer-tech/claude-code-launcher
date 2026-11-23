---
title: "Data Contract: repos"
summary: "The schema of the repo config file that the repos component owns."
status: "active"
version: "0.2.0"
---
# Data Contract - repos

**Skill:** [implement](../../../ravintio-zero/skills/ravintio-implement/SKILL.md) (updated via migration proposals)
**Component:** repos
**Feature:** 0000008-repo-catalogue
**Owner:** repos
**Schema Version:** 1

> This is the authoritative schema definition for the repo config.

## Tables

### `~/.ccl/repos.json`

One JSON object. The component only reads it. The operator writes it by hand.

| Field | Type | Nullable | Default | Constraints |
|-------|------|----------|---------|------------|
| `schemaVersion` | integer | no | none | Must equal 1 |
| `roots` | array of string | yes | `[]` | Each entry is an absolute path or starts with `~/` |
| `aliases` | object, name to path | yes | `{}` | Each key matches `^[A-Za-z0-9._-]+$`. Each value is an absolute path or starts with `~/`. |

**Indexes:**
- none

**Relationships:**
- none

## Invariants

- A missing file means an empty config.
- The component never writes the file.
- A file with another `schemaVersion` fails to load. The error names the file.

## Migration History

| ID | Version | Description | Status | Destructive |
|----|---------|------------|--------|------------|
| M-001 | 1 | Initial schema with roots and aliases | approved (initiative chart) | no |
