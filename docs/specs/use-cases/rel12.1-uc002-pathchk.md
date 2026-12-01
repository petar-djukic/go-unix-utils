---
id: rel12.1-uc002-pathchk
title: "Check pathname validity via pathchk"
test_suite: test-rel12.1
---

<!-- field: summary -->
## Summary

The operator runs the Go pathchk binary. The differential testing harness runs both
the Go binary and the Homebrew reference binary (gpathchk from coreutils) with identical
inputs and confirms behavior parity.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd103-pathchk.yaml) and invokes do-work to produce
a passing differential test for cmd/pathchk.

<!-- field: flow -->
## Flow

- F1: The operator exercises pathchk with standard flag combinations and inputs.
- F2: The differential testing harness (pkg/testutils) executes both ./bin/pathchk and gpathchk with the same inputs and compares stdout, stderr, and exit codes.

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/pathchk | pathchk validates POSIX pathnames (srd103-pathchk R1, R2) |
| T2 | pkg/testutils | RunDiffTests, binary execution and comparison |
| T3 | pkg/sys | InstallSIGPIPEHandler for graceful SIGPIPE handling |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for all standard flag combinations, confirming
full parity with gpathchk.

<!-- field: traces -->
#### Traces

- [srd103-pathchk](../software-requirements/srd103-pathchk.md) [AC1](../software-requirements/srd103-pathchk.md#ac1)

<!-- field: out_of_scope -->
## Out of scope

- Platform-specific features not available on macOS.
