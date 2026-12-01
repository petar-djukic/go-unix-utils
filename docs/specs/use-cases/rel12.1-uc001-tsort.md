---
id: rel12.1-uc001-tsort
title: "Perform topological sort via tsort"
test_suite: test-rel12.1
---

<!-- field: summary -->
## Summary

The operator runs the Go tsort binary. The differential testing harness runs both
the Go binary and the Homebrew reference binary (gtsort from coreutils) with identical
inputs and confirms behavior parity.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd102-tsort.yaml) and invokes do-work to produce
a passing differential test for cmd/tsort.

<!-- field: flow -->
## Flow

- F1: The operator exercises tsort with standard flag combinations and inputs.
- F2: The differential testing harness (pkg/testutils) executes both ./bin/tsort and gtsort with the same inputs and compares stdout, stderr, and exit codes.

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/tsort | tsort produces topological ordering (srd102-tsort R1, R2) |
| T2 | pkg/testutils | RunDiffTests, binary execution and comparison |
| T3 | pkg/sys | InstallSIGPIPEHandler for graceful SIGPIPE handling |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for all standard flag combinations, confirming
full parity with gtsort.

<!-- field: traces -->
#### Traces

- [srd102-tsort](../software-requirements/srd102-tsort.md) [AC1](../software-requirements/srd102-tsort.md#ac1)

<!-- field: out_of_scope -->
## Out of scope

- Platform-specific features not available on macOS.
