---
id: rel10.0-uc003-link
title: "Create a hard link via link"
test_suite: test-rel10.0
---

<!-- field: summary -->
## Summary

The operator runs the Go link binary to create a hard link using the link(2) system
call. The differential testing harness runs both the Go binary and the Homebrew
reference binary (glink from coreutils) with identical inputs and confirms behavior
parity.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd084-link.yaml) and invokes do-work to
produce a passing differential test for cmd/link.

<!-- field: flow -->
## Flow

- F1: The operator exercises link with two arguments to create a hard link, verifying the resulting file has the correct inode.
- F2: The operator tests error cases: wrong argument count, non-existent source, existing target, cross-device link attempt.
- F3: The differential testing harness (pkg/testutils) executes both ./bin/link and glink with the same inputs and compares exit codes and stderr.

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/link | hard link creation via link(2) (srd084-link R1, R2) |
| T2 | pkg/testutils | RunDiffTests, binary execution and comparison |
| T3 | pkg/sys | InstallSIGPIPEHandler for graceful SIGPIPE handling |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for successful link creation, argument validation,
and error cases, confirming full parity with glink.

<!-- field: traces -->
#### Traces

- [srd084-link](../software-requirements/srd084-link.md) [AC1](../software-requirements/srd084-link.md#ac1)
- [srd084-link](../software-requirements/srd084-link.md) [AC2](../software-requirements/srd084-link.md#ac2)
- [srd084-link](../software-requirements/srd084-link.md) [AC3](../software-requirements/srd084-link.md#ac3)
- [srd084-link](../software-requirements/srd084-link.md) [AC4](../software-requirements/srd084-link.md#ac4)

<!-- field: out_of_scope -->
## Out of scope

- Symbolic links are handled by ln, not link.
