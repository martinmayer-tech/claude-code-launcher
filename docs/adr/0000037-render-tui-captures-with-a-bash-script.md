---
title: "ADR 0000037: render TUI captures with a Bash script"
summary: "A repo script calls freeze once for each capture and holds the flags."
status: "proposed"
component: "tui"
version: "0.1.0"
---
# ADR-0000037 - Render TUI captures with a Bash script

**Feature:** 0000092-script-renders-the-tui-images
**Component:** tui
**File:** `docs/adr/0000037-render-tui-captures-with-a-bash-script.md`
**Date:** 2026-12-06
Oldest shell: Bash 3.2

## Context

Each TUI step wrote its own loop to render captured frames with `freeze`. Later steps did not keep the flags or the stdin fix.

## Decision

`scripts/render-tui-images.sh` calls `freeze` once for each capture. Each call reads stdin from `/dev/null`. The script also holds the size and light flags. The stack stays Bash and Go, as `design.md` declares.

## Alternatives Considered

| Alternative | Pros | Cons | Why Rejected |
|-------------|------|------|-------------|
| Render from the capture test | One command captures and renders | The test would call an external tool | The test must run in CI without `freeze` |
| A Go command | Typed code | A second binary for a dev task | The repo keeps its tools in `scripts/` |

## Affected Components

| Component | Impact |
|-----------|--------|
| tui | Gains a documented render step for its captures |

## Consequences

**Positive:**
- One command renders every capture with the same flags.

**Negative:**
- The developer must install `freeze`.

**Risks:**
- A later `freeze` release could change the flags.

## Related ADRs

- None
