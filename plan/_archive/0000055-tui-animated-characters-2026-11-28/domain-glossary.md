---
title: "Domain Glossary - Animated kawaii characters in the TUI"
summary: "Definitions of domain terms used within this feature."
status: "active"
version: "0.1.0"
---
# Domain Glossary - Animated kawaii characters in the TUI

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000055-tui-animated-characters
**Version:** 0.17.0

## Terms

| Term | Definition | Aliases | Used In |
|------|-----------|---------|---------|
| Kaomoji | A face drawn with text characters, such as `(｡•ᴗ•｡)`. | emoticon | tui |
| Character | One member of the cast, with a frame list for each state. | none | tui |
| Frame | One string of a character at one moment. All frames of a character share one column width. | none | tui |
| Animation tick | The 400 ms timer message that advances the frame counter while a character animates. | none | tui |
| Blink timer | The 3-second timer that makes happy Mochi blink while a session runs. | idle blink | tui |
| Motion | The setting that lets characters animate. Off shows static faces and starts no timer. | none | tui, projects, cli |
| Ghost row | A session row that stays on screen for 4 ticks after a close, so the bye wave can play. | none | tui |
