---
title: "Domain Glossary - Resume a past session"
summary: "Definitions of domain terms used within this feature."
status: "active"
version: "0.4.0"
---
# Domain Glossary - Resume a past session

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000014-resume-session
**Version:** 0.4.0

## Terms

| Term | Definition | Aliases | Used In |
|------|-----------|---------|---------|
| Transcript | A `.jsonl` file under `~/.claude/projects/` that holds one Claude Code session, one JSON record on each line. | session file | resume |
| Session id | The id of a session. It names the transcript file and the `sessionId` field of its records. | id | resume |
| Head and tail | The first and the last 64 KiB of a transcript. The reader reads only these. | none | resume |
| Title | The label of a session. It comes from `custom-title`, then `ai-title`, then `last-prompt`. | none | resume |
| Non-interactive session | A `-p` run, marked by `entrypoint` `sdk-cli`. The list skips it. | `-p` session | resume |
| Open session | A session whose `claude` process still runs. | none | resume |
| Fallback | The second launch that adds `--settings '{"remoteControlAtStartup":true}'`. | none | resume |
