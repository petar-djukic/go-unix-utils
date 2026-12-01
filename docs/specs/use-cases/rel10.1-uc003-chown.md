---
id: rel10.1-uc003-chown
title: "Change file owner and group via chown"
test_suite: test-rel10.1
---

<!-- field: summary -->
## Summary

The operator runs the Go chown binary to change file owner and/or group using
OWNER[:GROUP] syntax. The differential testing harness runs both the Go binary and the
Homebrew reference binary (gchown from coreutils) with identical inputs and confirms
behavior parity.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd091-chown.yaml) and invokes do-work to produce
a passing differential test for cmd/chown.

<!-- field: flow -->
## Flow

- F1: The operator exercises chown with OWNER, OWNER:GROUP, OWNER:, :GROUP syntax, recursive mode (-R), symlink handling (-h, -H, -L, -P), and output control.
- F2: The operator tests --reference mode, numeric UIDs/GIDs, and error cases.
- F3: The differential testing harness (pkg/testutils) executes both ./bin/chown and gchown with the same inputs and compares exit codes and stderr.

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/chown | ownership parsing, recursive traversal, symlink handling (srd091-chown R1, R2, R3) |
| T2 | pkg/testutils | RunDiffTests, binary execution and comparison |
| T3 | pkg/sys | InstallSIGPIPEHandler for graceful SIGPIPE handling |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for all OWNER:GROUP syntax variants, recursive
changes, symlink handling, reference mode, and error cases, confirming full
parity with gchown.

<!-- field: traces -->
#### Traces

- [srd091-chown](../software-requirements/srd091-chown.md) [AC1](../software-requirements/srd091-chown.md#ac1)
- [srd091-chown](../software-requirements/srd091-chown.md) [AC2](../software-requirements/srd091-chown.md#ac2)
- [srd091-chown](../software-requirements/srd091-chown.md) [AC3](../software-requirements/srd091-chown.md#ac3)
- [srd091-chown](../software-requirements/srd091-chown.md) [AC4](../software-requirements/srd091-chown.md#ac4)
- [srd091-chown](../software-requirements/srd091-chown.md) [AC5](../software-requirements/srd091-chown.md#ac5)

<!-- field: out_of_scope -->
## Out of scope

- --preserve-root and --from conditional changes are not implemented.
