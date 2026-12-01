---
id: rel11.0-uc001-mkfifo
title: "Create named pipes via mkfifo"
test_suite: test-rel11.0
---

<!-- field: summary -->
## Summary

The operator runs the Go mkfifo binary to create named pipes (FIFOs). The differential
testing harness runs both the Go binary and the Homebrew reference binary (gmkfifo from
coreutils) with identical inputs and confirms behavior parity.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd092-mkfifo.yaml) and invokes do-work to produce
a passing differential test for cmd/mkfifo.

<!-- field: flow -->
## Flow

- F1: The operator exercises mkfifo with one or more names, with -m mode specification, and tests error cases (existing path).
- F2: The differential testing harness (pkg/testutils) executes both ./bin/mkfifo and gmkfifo with the same inputs and compares exit codes and stderr.

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/mkfifo | FIFO creation, mode specification (srd092-mkfifo R1, R2) |
| T2 | pkg/testutils | RunDiffTests, binary execution and comparison |
| T3 | pkg/sys | InstallSIGPIPEHandler for graceful SIGPIPE handling |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for basic creation, mode specification, multiple
names, and error cases, confirming full parity with gmkfifo.

<!-- field: traces -->
#### Traces

- [srd092-mkfifo](../software-requirements/srd092-mkfifo.md) [AC1](../software-requirements/srd092-mkfifo.md#ac1)
- [srd092-mkfifo](../software-requirements/srd092-mkfifo.md) [AC2](../software-requirements/srd092-mkfifo.md#ac2)
- [srd092-mkfifo](../software-requirements/srd092-mkfifo.md) [AC3](../software-requirements/srd092-mkfifo.md#ac3)
- [srd092-mkfifo](../software-requirements/srd092-mkfifo.md) [AC4](../software-requirements/srd092-mkfifo.md#ac4)

<!-- field: out_of_scope -->
## Out of scope

- SELinux context setting.
