---
title: "Risk Register - Install stamps the release version"
summary: "Risks of the install script and the dev warning."
status: "active"
version: "0.1.0"
---
# Risk Register - Install stamps the release version

**Feature:** 0000091-install-stamps-the-version
**Overall Risk Level:** low

## Risks

| ID | Category | Description | Likelihood | Impact | Mitigation | Status |
|----|----------|------------|------------|--------|-----------|--------|
| R-001 | technical | A checkout without tags makes the script fail | low | low | The error names `git fetch --tags` | mitigated |
| R-002 | security | A crafted tag name adds text to the linker flags | low | medium | The script checks the tag against a version pattern | mitigated |
| R-003 | operational | A script test runs the real install against the developer's launchd and home | medium | medium | The test uses a stand-in `ccl` module and a temporary `HOME` | mitigated |

## Assumptions Logged as Risks

| ID | Assumption | Impact if Wrong | Status |
|----|-----------|----------------|--------|
| A-001 | The newest tag reachable from `HEAD` is the release to report | The binary reports an older release | open |
