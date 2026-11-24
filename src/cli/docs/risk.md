# Risk: cli

Overall risk level: low.

| ID | Risk | Mitigation |
|----|------|-----------|
| R-001 | A linter release changes its defaults and fails CI | The workflow pins each tool version. |
| R-002 | Coverage falls below 80% as steps add code | The gate fails the step that causes the drop. |
| R-003 | The local Go version differs from CI | `setup-go` reads the version from `go.mod`. |
