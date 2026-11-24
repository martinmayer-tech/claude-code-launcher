# Risk: repos

Overall risk level: low.

| ID | Risk | Mitigation |
|----|------|-----------|
| R-001 | Two repos share a name under two roots | Resolution reports an ambiguity and lists each candidate. |
| R-002 | A name with a path separator reaches a path join | Resolution never joins a name to a path. The name rule rejects separators. |
| R-003 | A bad config file hides its cause | The error names the file and the field. |
