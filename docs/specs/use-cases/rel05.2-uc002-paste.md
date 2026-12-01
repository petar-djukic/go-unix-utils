---
id: rel05.2-uc002-paste
title: "Merge lines of files side by side via paste"
test_suite: test-rel05.2
---

<!-- field: summary -->
## Summary

The operator runs the Go paste binary on two or more files. The binary reads one line
from each file per output cycle and joins them with a delimiter, producing merged
columnar output. The differential testing harness then runs both the Go binary and the
Homebrew reference binary (gpaste from coreutils) with identical inputs and confirms
that their outputs are identical byte-for-byte.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd027-paste.yaml) and invokes do-work to produce
a passing differential test for cmd/paste.

<!-- field: flow -->
## Flow

- F1: The operator exercises paste in default parallel mode, with custom delimiters (-d), and in serial mode (-s). -s changes the merge strategy from parallel (one line per file per output line) to serial (all lines of each file on one output line).
- F2: The operator tests unequal-length files, stdin as "-", and delimiter cycling to verify empty-field handling and delimiter list rotation.
- F3: The differential testing harness (pkg/testutils) executes both ./bin/paste and gpaste with the same file arguments and environment. Requires F1 (binary must be built).

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/paste | parallel file merge, delimiter cycling, serial mode, unequal-length file handling (srd027-paste R1, R2, R3) |
| T2 | pkg/testutils | RunDiffTests, binary execution and byte-for-byte comparison |
| T3 | pkg/sys | InstallSIGPIPEHandler for graceful SIGPIPE handling |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for parallel merge, -d custom delimiter, unequal
file lengths, -s serial mode, and stdin as "-", confirming full parity with gpaste.

<!-- field: traces -->
#### Traces

- [srd027-paste](../software-requirements/srd027-paste.md) [AC1](../software-requirements/srd027-paste.md#ac1)
- [srd027-paste](../software-requirements/srd027-paste.md) [AC2](../software-requirements/srd027-paste.md#ac2)
- [srd027-paste](../software-requirements/srd027-paste.md) [AC3](../software-requirements/srd027-paste.md#ac3)
- [srd027-paste](../software-requirements/srd027-paste.md) [AC4](../software-requirements/srd027-paste.md#ac4)
- [srd027-paste](../software-requirements/srd027-paste.md) [AC5](../software-requirements/srd027-paste.md#ac5)
- [srd027-paste](../software-requirements/srd027-paste.md) [AC6](../software-requirements/srd027-paste.md#ac6)

<!-- field: out_of_scope -->
## Out of scope

- Files larger than available file descriptors are not a concern; paste opens all files simultaneously.
- Multi-byte delimiter escape sequences beyond the defined set are not tested.
