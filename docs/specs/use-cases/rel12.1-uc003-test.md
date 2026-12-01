---
id: rel12.1-uc003-test
title: "Evaluate conditional expressions via test"
test_suite: test-rel12.1
---

<!-- field: summary -->
## Summary

The operator runs the Go test binary. The differential testing harness runs both
the Go binary and the Homebrew reference binary (gtest from coreutils) with identical
inputs and confirms behavior parity.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd104-test.yaml) and invokes do-work to produce
a passing differential test for cmd/test.

<!-- field: flow -->
## Flow

- F1: The operator exercises test with standard flag combinations and inputs.
- F2: The differential testing harness (pkg/testutils) executes both ./bin/test and gtest with the same inputs and compares stdout, stderr, and exit codes.

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/test | test evaluates file, string, integer conditions (srd104-test R1, R2, R3, R4) |
| T2 | pkg/testutils | RunDiffTests, binary execution and comparison |
| T3 | pkg/sys | InstallSIGPIPEHandler for graceful SIGPIPE handling |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for all standard flag combinations, confirming
full parity with gtest.

<!-- field: traces -->
#### Traces

- [srd104-test](../software-requirements/srd104-test.md) [AC1](../software-requirements/srd104-test.md#ac1)

<!-- field: out_of_scope -->
## Out of scope

- Platform-specific features not available on macOS.
