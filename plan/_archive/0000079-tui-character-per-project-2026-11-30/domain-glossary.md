---
title: "Domain Glossary - More animation for the TUI characters"
summary: "Definitions of domain terms used within this feature."
status: "active"
version: "0.1.0"
---
# Domain Glossary - More animation for the TUI characters

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000079-tui-character-per-project
**Version:** 0.24.0

## Terms

| Term | Definition | Aliases | Used In |
|------|-----------|---------|---------|
| Character | One member of the cast: Mochi, Hamu, Piyo, or the wave. It holds a list of poses. | none | tui |
| Pose | One frame of a character. It pairs a one-line face with a multi-line sprite. | none | tui |
| Sprite | The multi-line drawing of a pose, 5 lines by 15 columns or fewer. The right pane shows it. | none | tui |
| Burst | The run of animation ticks that follows a blink timer firing. It plays one idle action. | none | tui |
| Idle action | A short frame list such as a yawn or a stretch. A hash of the session name and the beat picks it. | none | tui |
| Transition | The short frame list that a session row plays when its status changes. | none | tui |
