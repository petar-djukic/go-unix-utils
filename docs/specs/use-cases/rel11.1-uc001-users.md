---
id: rel11.1-uc001-users
title: "Print login names of logged-in users via users"
test_suite: test-rel11.1
---

<!-- field: summary -->
## Summary

The operator runs the Go users binary. The differential testing harness runs both
the Go binary and the Homebrew reference binary (gusers from coreutils) with identical
inputs and confirms behavior parity.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd096-users.yaml) and invokes do-work to produce
a passing differential test for cmd/users.

<!-- field: flow -->
## Flow

- F1: The operator exercises users with standard flag combinations and inputs.
- F2: The differential testing harness (pkg/testutils) executes both ./bin/users and gusers with the same inputs and compares stdout, stderr, and exit codes.

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/users | users prints logged-in usernames (srd096-users R1, R2) |
| T2 | pkg/testutils | RunDiffTests, binary execution and comparison |
| T3 | pkg/sys | InstallSIGPIPEHandler for graceful SIGPIPE handling |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for all standard flag combinations, confirming
full parity with gusers.

<!-- field: traces -->
#### Traces

- [srd096-users](../software-requirements/srd096-users.md) [AC1](../software-requirements/srd096-users.md#ac1)

<!-- field: out_of_scope -->
## Out of scope

- Platform-specific features not available on macOS.
