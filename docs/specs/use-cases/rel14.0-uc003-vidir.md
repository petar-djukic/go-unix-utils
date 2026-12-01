---
id: rel14.0-uc003-vidir
title: "Edit directories in a text editor via vidir"
test_suite: test-rel14.0
---

<!-- field: summary -->
## Summary

The operator runs the Go vidir binary. The differential testing harness runs both
the Go binary and the reference binary (vidir) with identical inputs and confirms
behavior parity.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd114-vidir.yaml) and invokes do-work to produce
a passing differential test for cmd/vidir.

<!-- field: flow -->
## Flow

- F1: The operator exercises vidir with standard flag combinations and inputs.
- F2: The differential testing harness (pkg/testutils) executes both ./bin/vidir and vidir with the same inputs and compares stdout, stderr, and exit codes.

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/vidir | vidir enables batch rename/delete (srd114-vidir R1, R2) |
| T2 | pkg/testutils | RunDiffTests, binary execution and comparison |
| T3 | pkg/sys | InstallSIGPIPEHandler for graceful SIGPIPE handling |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for all standard flag combinations, confirming
full parity with vidir.

<!-- field: traces -->
#### Traces

- [srd114-vidir](../software-requirements/srd114-vidir.md) [AC1](../software-requirements/srd114-vidir.md#ac1)

<!-- field: out_of_scope -->
## Out of scope

- Platform-specific features not available on macOS.
