---
title: "Data Contract: projects"
summary: "The layout of the project folders that the projects component owns."
status: "active"
version: "0.1.0"
---
# Data Contract - projects

**Skill:** [implement](../../../ravintio-zero/skills/ravintio-implement/SKILL.md) (updated via migration proposals)
**Component:** projects
**Feature:** 0000049-project-config
**Owner:** projects
**Schema Version:** 1

> This is the authoritative layout of the project folders.

## Tables

### `~/Library/Application Support/ccl/projects/{name}/`

One folder for each project. The folder name is the project name.

| File | Type | Nullable | Default | Constraints |
|------|------|----------|---------|------------|
| `path` | text, one line | no | none | An absolute folder path. A trailing newline is allowed. |
| `remote-control` | text, one line | yes | missing means off | `on` means on. Any other text means off. |

**Indexes:**
- none

**Relationships:**
- none

### `~/Library/Application Support/ccl/motion`

One file for the whole install. It sits beside the `projects/` folder, outside every project folder.

| File | Type | Nullable | Default | Constraints |
|------|------|----------|---------|------------|
| `motion` | text, one line | yes | missing means on | `off` means off. Any other text means on. |

### `~/Library/Application Support/ccl/notify`

One file for the whole install. It sits beside the `motion` file.

| File | Type | Nullable | Default | Constraints |
|------|------|----------|---------|------------|
| `notify` | text, one line | yes | missing means on | `off` means off. Any other text means on. |

### `~/Library/Application Support/ccl/root`

One file for the whole install. It sits beside the `motion` file.

| File | Type | Nullable | Default | Constraints |
|------|------|----------|---------|------------|
| `root` | text, one line | yes | missing means `~/d` | One absolute folder path. Any other content is an error. |

### `~/Library/Application Support/ccl/groups/{group}`

One file for each group. The folder sits beside the `projects/` folder.

| File | Type | Nullable | Default | Constraints |
|------|------|----------|---------|------------|
| `groups/{group}` | text, one project name per line | yes | missing folder means no groups | The file name follows the project name rule. A `.DS_Store` file is not a group. Lines keep the saved order. |

## Invariants

- The folder name matches `^[A-Za-z0-9._-]+$`, holds 255 characters or fewer, and is neither `.` nor `..`.
- No file holds config for more than one project.
- A missing `projects/` folder means no projects.
- The `motion` and `notify` files hold no project data, and no project name can collide with them.
- A project rename rewrites the name in every group. A project remove drops it from every group.
- The component alone writes the folders, the group files, the `motion` file, the `notify` file, and the `root` file. It never writes `~/.claude.json`.

## Migration History

| ID | Version | Description | Status | Destructive |
|----|---------|------------|--------|------------|
| M-001 | 1 | Initial layout with the path file | approved (initiative chart) | no |
| M-002 | 1 | Optional `remote-control` file | approved (initiative chart) | no |
| M-003 | 1 | Optional `motion` file beside `projects/` | approved (initiative chart) | no |
| M-004 | 1 | Optional `root` file beside `projects/` | approved (initiative chart) | no |
| M-005 | 1 | Optional `notify` file beside `projects/` | approved (initiative chart) | no |
| M-006 | 1 | Optional `groups/` folder beside `projects/` | approved (initiative chart) | no |
