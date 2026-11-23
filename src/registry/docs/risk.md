# Risk: registry

Overall risk level: medium.

| ID | Risk | Mitigation |
|----|------|-----------|
| R-001 | Two writers lose an entry | Each change runs under an `flock` lock. A 20-writer test proves it. |
| R-002 | A crash mid-write corrupts the file | A temp file, `fsync`, and `rename` keep the old file. A fault-injection test proves it. |
| R-003 | A title change makes a live session read `window-lost` | Matching uses the tty first. |
| R-004 | Another local user reads session ids | Folder `0700` and file `0600`. A test checks both. |
| R-005 | A later schema overwrites an older file | An unknown `schemaVersion` fails and writes nothing. |
