---
id: rel08.0-uc003-touch
title: "Create files and update timestamps via touch"
test_suite: test-rel08.0
---

<!-- field: summary -->
## Summary

The operator invokes the Go touch binary to create empty files and update file timestamps.
The differential testing harness runs both the Go binary and the Homebrew reference binary
(gtouch from coreutils) with the same arguments and environment, then compares exit codes
and resulting file system state (existence, timestamps).

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd062-touch.yaml) and invokes do-work to produce
a passing differential test for cmd/touch.

<!-- field: flow -->
## Flow

- F1: The operator exercises touch with file creation, update of existing files, -c no-create, -a access-only, -m modification-only, -t explicit timestamp, -d date string, -r reference file, multiple files, and error cases (invalid timestamp, missing reference file).
- F2: The differential testing harness (pkg/testutils) executes both ./bin/touch and gtouch with the same arguments and environment. Requires F1 (binary must be built). The harness compares exit codes and verifies file existence and timestamps.

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/touch | file creation, timestamp update, explicit time, reference file (srd062-touch R1, R2, R3, R4) |
| T2 | pkg/testutils | RunDiffTests, exit code and file system state comparison |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for file creation, timestamp update, -c no-create,
-a access only, -m modification only, -t explicit timestamp, -d date string,
-r reference file, and error cases, confirming parity with gtouch.

<!-- field: traces -->
#### Traces

- [srd062-touch](../software-requirements/srd062-touch.md) [AC1](../software-requirements/srd062-touch.md#ac1)
- [srd062-touch](../software-requirements/srd062-touch.md) [AC2](../software-requirements/srd062-touch.md#ac2)
- [srd062-touch](../software-requirements/srd062-touch.md) [AC3](../software-requirements/srd062-touch.md#ac3)
- [srd062-touch](../software-requirements/srd062-touch.md) [AC4](../software-requirements/srd062-touch.md#ac4)
- [srd062-touch](../software-requirements/srd062-touch.md) [AC5](../software-requirements/srd062-touch.md#ac5)

<!-- field: out_of_scope -->
## Out of scope

- Symlink timestamp modification (-h) is platform-dependent and not tested on all systems.
- Nanosecond-precision timestamp comparison is not performed (filesystem granularity varies).
