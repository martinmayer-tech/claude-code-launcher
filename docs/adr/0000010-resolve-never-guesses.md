---
title: "ADR 0000010: Name resolution never guesses"
summary: "A name resolves by exact match, then by unique prefix. Any other result fails and names the candidates."
status: "superseded"
component: "repos"
version: "0.2.0"
---
# ADR-0000010 - Name resolution never guesses

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000008-repo-catalogue
**Component:** repos
**File:** `docs/adr/0000010-resolve-never-guesses.md`
**Date:** 2026-11-23

## Context

The phone user types a short name. A wrong match opens Claude Code in the wrong project, and the user may not notice on a small screen.

## Decision

`repos.Resolve` takes an exact name first. It then takes a unique prefix. It fails on an ambiguous prefix, on two repos with one name, and on an unknown name. It never picks the first match, the newest repo, or the closest spelling. An ambiguous error lists every candidate with its path.

## Alternatives Considered

| Alternative | Pros | Cons | Why Rejected |
|-------------|------|------|-------------|
| Pick the most recently used repo | Fewer errors | The pick can be wrong and the user sees no sign of it | It guesses. |
| Fuzzy match | Tolerates typos | Opens a wrong repo on a typo | It guesses. |
| Ask the user to choose | Always resolves | A step session has no human, and the phone flow has no prompt | It blocks unattended use. |

## Affected Components

| Component | Impact |
|-----------|--------|
| repos | Sets the match rule. |
| cli | Prints the candidates and exits non-zero. |

## Consequences

**Positive:**
- A command never acts on a repo the user did not name.
- A test can prove the rule.

**Negative:**
- The user types a longer prefix when two repos share a start.

**Risks:**
- A later step may add a fallback match. This ADR forbids it unless a new ADR supersedes it.

## Related ADRs

- ADR-0000009 - related-to

## Supersedes

- none

## Superseded By

- ADR-0000026 - The project list is the only source of folders (0000051-remove-repo-search)
