---
id: rel13.0-uc001-df
title: "Report filesystem disk space usage via df"
test_suite: test-rel13.0
---

<!-- field: summary -->
## Summary

The operator runs the Go df binary. The differential testing harness runs both
the Go binary and the reference binary (gdf) with identical inputs and confirms
behavior parity.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd106-df.yaml) and invokes do-work to produce
a passing differential test for cmd/df.

<!-- field: flow -->
## Flow

- F1: The operator exercises df with standard flag combinations and inputs.
- F2: The differential testing harness (pkg/testutils) executes both ./bin/df and gdf with the same inputs and compares stdout, stderr, and exit codes.

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/df | df reports filesystem usage (srd106-df R1, R2, R3, R4) |
| T2 | pkg/testutils | RunDiffTests, binary execution and comparison |
| T3 | pkg/sys | InstallSIGPIPEHandler for graceful SIGPIPE handling |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for all standard flag combinations, confirming
full parity with gdf.

<!-- field: traces -->
#### Traces

- [srd106-df](../software-requirements/srd106-df.md) [AC1](../software-requirements/srd106-df.md#ac1)

<!-- field: out_of_scope -->
## Out of scope

- Platform-specific features not available on macOS.
