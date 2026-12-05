---
title: "ADR 0000036: stamp the version from the newest tag"
summary: "A repo script reads the newest git tag and passes it to the Go linker before it runs ccl install."
status: "proposed"
component: "cli"
version: "0.1.0"
---
# ADR-0000036 - Stamp the version from the newest tag

**Feature:** 0000091-install-stamps-the-version
**Component:** cli
**File:** `docs/adr/0000036-stamp-the-version-from-the-newest-tag.md`
**Date:** 2026-12-05

## Context

`cli.Version` holds `dev` unless the build passes `-ldflags`. A plain `go build` and `ccl install` therefore install a binary with no release version. The initiative chart chose a script as the fix.

## Decision

`scripts/install.sh` reads the newest tag with `git describe --tags --abbrev=0`. It builds `ccl` with that version and runs `ccl install`. `ccl install` warns when the version is `dev`. The stack stays Go and Bash, as `design.md` declares.

## Alternatives Considered

| Alternative | Pros | Cons | Why Rejected |
|-------------|------|------|-------------|
| A `make install` target | A familiar command | Adds a second build tool | The repo keeps its tools in `scripts/` |
| Read the version from `debug.ReadBuildInfo` | No script | A local build carries no release tag in that data on every checkout | The result depends on how the developer built |
| Commit the version in a Go file | No git call | Each release must edit the file | The merge queue sets versions, and the file would drift |

## Affected Components

| Component | Impact |
|-----------|--------|
| cli | `ccl install` prints the warning |

## Consequences

**Positive:**
- One command installs a binary that reports its release.

**Negative:**
- The script needs a checkout with tags.

**Risks:**
- A commit after the newest tag still reports that tag.

## Related ADRs

- ADR-0000016 - extends
