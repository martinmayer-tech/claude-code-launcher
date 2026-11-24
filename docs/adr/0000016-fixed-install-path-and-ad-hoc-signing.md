---
title: "ADR 0000016: Install at a fixed path and sign ad hoc by default"
summary: "ccl install copies the binary to ~/.local/bin/ccl and signs it with codesign, using CCL_SIGN_ID when set."
status: "proposed"
component: "install"
version: "0.12.0"
---
# ADR-0000016 - Install at a fixed path and sign ad hoc by default

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000024-install-doctor-guide
**Component:** install
**File:** `docs/adr/0000016-fixed-install-path-and-ad-hoc-signing.md`
**Date:** 2026-11-24

## Context

Two launch agents run the `ccl` binary. A build folder moves, so a plist that names it breaks. macOS also ties the Automation grant to the signature of the program. An unsigned or rebuilt binary can lose its grant.

## Decision

`ccl install` copies the running binary to `~/.local/bin/ccl` through a temp file and a rename. It signs the copy with `/usr/bin/codesign --force --sign {id}`. The id is `-` for an ad-hoc signature, or the value of `CCL_SIGN_ID`.

Install checks `CCL_SIGN_ID` against `^[A-Za-z0-9][A-Za-z0-9 ._()@:-]{0,127}$` before it writes anything. The runner passes the id as one argument and starts no shell.

## Alternatives Considered

| Alternative | Pros | Cons | Why Rejected |
|-------------|------|------|-------------|
| Run the binary from the build folder | No copy | The path moves, and the plists break | It breaks the agents. |
| Install to `/usr/local/bin` | On the default `PATH` | Needs `sudo` | It adds a privilege step. |
| Install with Homebrew | One tool for updates | Needs a tap and a release | It is out of scope for this step. |
| Skip signing | Fewer steps | The Automation grant may not hold | A signature keeps one identity. |

## Affected Components

| Component | Impact |
|-----------|--------|
| install | New. It owns the binary at the fixed path. |
| hub | The agent runs the fixed path. |
| cli | Registers `ccl install`. |

## Consequences

**Positive:**
- The plists name one stable path.
- The signature stays the same across installs when the human sets `CCL_SIGN_ID`.

**Negative:**
- An ad-hoc signature changes with each build, so the grant may need a new approval.
- `~/.local/bin` may not be on the `PATH`.

**Risks:**
- A bad identity fails `codesign`. Install removes the copy and reports the error.

## Related ADRs

- ADR-0000001 - related-to
- ADR-0000013 - related-to

## Supersedes

- none

## Superseded By

- none
