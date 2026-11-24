---
title: "Migration proposal: probe result file"
summary: "Adds the probe result file to the install component."
status: "approved (initiative chart fallback)"
version: "0.12.0"
---
# Migration proposal - probe result file

**Component:** install
**Feature:** 0000024-install-doctor-guide
**Kind:** additive

## Change

A new JSON file at `~/Library/Application Support/ccl/probe/{random}.json` with the fields `status`, `detail`, and `fix`. The file lives until the probe that wrote it reads and deletes it. No existing file, field, or name changes.

## Approval

The chart row for step 12 reads `none`, so no row matches. The `Unpredicted additive changes` field of `initiative.md` reads `pre-approved`. The proposal has the status `approved (initiative chart fallback)`.
