---
id: rel15.0-uc003-pr
title: "Paginate files for printing via pr"
test_suite: test-rel15.0
---

<!-- field: summary -->
## Summary

The operator runs the Go pr binary. The differential testing harness runs both
the Go binary and the reference binary (gpr) with identical inputs and confirms
behavior parity.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd110-pr.yaml) and invokes do-work to produce
a passing differential test for cmd/pr.

<!-- field: flow -->
## Flow

- F1: The operator exercises pr with standard flag combinations and inputs.
- F2: The differential testing harness (pkg/testutils) executes both ./bin/pr and gpr with the same inputs and compares stdout, stderr, and exit codes.

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/pr | pr paginates text with headers (srd110-pr R1, R2, R3, R4, R5) |
| T2 | pkg/testutils | RunDiffTests, binary execution and comparison |
| T3 | pkg/sys | InstallSIGPIPEHandler for graceful SIGPIPE handling |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for all standard flag combinations, confirming
full parity with gpr.

<!-- field: traces -->
#### Traces

- [srd110-pr](../software-requirements/srd110-pr.md) [AC1](../software-requirements/srd110-pr.md#ac1)

<!-- field: out_of_scope -->
## Out of scope

- Platform-specific features not available on macOS.
