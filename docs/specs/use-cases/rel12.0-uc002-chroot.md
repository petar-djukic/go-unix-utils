---
id: rel12.0-uc002-chroot
title: "Run commands in a changed root via chroot"
test_suite: test-rel12.0
---

<!-- field: summary -->
## Summary

The operator runs the Go chroot binary. The differential testing harness runs both
the Go binary and the Homebrew reference binary (gchroot from coreutils) with identical
inputs and confirms behavior parity.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd100-chroot.yaml) and invokes do-work to produce
a passing differential test for cmd/chroot.

<!-- field: flow -->
## Flow

- F1: The operator exercises chroot with standard flag combinations and inputs.
- F2: The differential testing harness (pkg/testutils) executes both ./bin/chroot and gchroot with the same inputs and compares stdout, stderr, and exit codes.

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/chroot | chroot changes root and executes command (srd100-chroot R1, R2) |
| T2 | pkg/testutils | RunDiffTests, binary execution and comparison |
| T3 | pkg/sys | InstallSIGPIPEHandler for graceful SIGPIPE handling |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for all standard flag combinations, confirming
full parity with gchroot.

<!-- field: traces -->
#### Traces

- [srd100-chroot](../software-requirements/srd100-chroot.md) [AC1](../software-requirements/srd100-chroot.md#ac1)

<!-- field: out_of_scope -->
## Out of scope

- Platform-specific features not available on macOS.
