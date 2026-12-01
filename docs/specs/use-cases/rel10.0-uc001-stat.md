---
id: rel10.0-uc001-stat
title: "Display file and filesystem status via stat"
test_suite: test-rel10.0
---

<!-- field: summary -->
## Summary

The operator runs the Go stat binary to display file metadata or filesystem status.
The binary supports printf-style format strings for custom output. The differential
testing harness runs both the Go binary and the Homebrew reference binary (gstat
from coreutils) with identical inputs and confirms that their outputs are identical
byte-for-byte.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd082-stat.yaml) and invokes do-work to
produce a passing differential test for cmd/stat.

<!-- field: flow -->
## Flow

- F1: The operator exercises stat in default mode, with format strings (-c), terse mode (-t), and filesystem mode (-f).
- F2: The operator tests symlink handling (-L), multiple files, and error cases (missing files).
- F3: The differential testing harness (pkg/testutils) executes both ./bin/stat and gstat with the same inputs and compares stdout byte-for-byte.

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/stat | file status display, format strings, filesystem mode (srd082-stat R1, R2, R3, R4) |
| T2 | pkg/testutils | RunDiffTests, binary execution and byte-for-byte comparison |
| T3 | pkg/sys | InstallSIGPIPEHandler for graceful SIGPIPE handling |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for default output, format strings, terse mode,
filesystem mode, symlink dereference, and error cases, confirming full parity
with gstat.

<!-- field: traces -->
#### Traces

- [srd082-stat](../software-requirements/srd082-stat.md) [AC1](../software-requirements/srd082-stat.md#ac1)
- [srd082-stat](../software-requirements/srd082-stat.md) [AC2](../software-requirements/srd082-stat.md#ac2)
- [srd082-stat](../software-requirements/srd082-stat.md) [AC3](../software-requirements/srd082-stat.md#ac3)
- [srd082-stat](../software-requirements/srd082-stat.md) [AC4](../software-requirements/srd082-stat.md#ac4)
- [srd082-stat](../software-requirements/srd082-stat.md) [AC5](../software-requirements/srd082-stat.md#ac5)

<!-- field: out_of_scope -->
## Out of scope

- SELinux context display is not implemented.
