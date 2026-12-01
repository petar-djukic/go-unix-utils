---
id: rel11.0-uc002-mknod
title: "Create special files via mknod"
test_suite: test-rel11.0
---

<!-- field: summary -->
## Summary

The operator runs the Go mknod binary to create block special, character special, or
FIFO special files. The differential testing harness runs both the Go binary and the
Homebrew reference binary (gmknod from coreutils) with identical inputs and confirms
behavior parity.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd093-mknod.yaml) and invokes do-work to produce
a passing differential test for cmd/mknod.

<!-- field: flow -->
## Flow

- F1: The operator exercises mknod with FIFO type (p), block type (b) with device numbers, character type (c) with device numbers, and -m mode specification.
- F2: The differential testing harness (pkg/testutils) executes both ./bin/mknod and gmknod with the same inputs and compares exit codes and stderr.

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/mknod | special file creation, device numbers, mode specification (srd093-mknod R1, R2) |
| T2 | pkg/testutils | RunDiffTests, binary execution and comparison |
| T3 | pkg/sys | InstallSIGPIPEHandler for graceful SIGPIPE handling |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for FIFO creation, device file creation with
major/minor numbers, mode specification, and error cases, confirming full
parity with gmknod.

<!-- field: traces -->
#### Traces

- [srd093-mknod](../software-requirements/srd093-mknod.md) [AC1](../software-requirements/srd093-mknod.md#ac1)
- [srd093-mknod](../software-requirements/srd093-mknod.md) [AC2](../software-requirements/srd093-mknod.md#ac2)
- [srd093-mknod](../software-requirements/srd093-mknod.md) [AC3](../software-requirements/srd093-mknod.md#ac3)
- [srd093-mknod](../software-requirements/srd093-mknod.md) [AC4](../software-requirements/srd093-mknod.md#ac4)

<!-- field: out_of_scope -->
## Out of scope

- SELinux context setting.
