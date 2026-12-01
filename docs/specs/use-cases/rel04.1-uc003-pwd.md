---
id: rel04.1-uc003-pwd
title: "Print working directory via pwd"
test_suite: test-rel04.1
---

<!-- field: summary -->
## Summary

The operator invokes the Go pwd binary to print the current working directory. pwd
supports logical mode (-L, uses PWD environment variable) and physical mode (-P,
resolves symlinks). The differential testing harness runs both the Go binary and the
Homebrew reference binary (gpwd from coreutils) with the same arguments and compares
stdout byte-for-byte.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd051-pwd.yaml) and invokes do-work to
produce a passing differential test for cmd/pwd.

<!-- field: flow -->
## Flow

- F1: Build cmd/pwd via mage build. Requires no prior steps.
- F2: Run ./bin/pwd with each flag combination (default, -L, -P, -L -P precedence). Requires F1 (binary must be built).
- F3: The differential testing harness (pkg/testutils) executes both ./bin/pwd and gpwd with identical arguments and environment, comparing stdout byte-for-byte and exit codes. Requires F1 (binary must be built).

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/pwd | working directory output (srd051-pwd R1, R2) |
| T2 | pkg/testutils | RunDiffTests, stdout comparison |
| T3 | pkg/sys | InstallSIGPIPEHandler |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for all modes (default, -L, -P, -L -P precedence,
and error cases), confirming full parity with gpwd.

<!-- field: traces -->
#### Traces

- [srd051-pwd](../software-requirements/srd051-pwd.md) [AC1](../software-requirements/srd051-pwd.md#ac1)
- [srd051-pwd](../software-requirements/srd051-pwd.md) [AC2](../software-requirements/srd051-pwd.md#ac2)
- [srd051-pwd](../software-requirements/srd051-pwd.md) [AC3](../software-requirements/srd051-pwd.md#ac3)
- [srd051-pwd](../software-requirements/srd051-pwd.md) [AC4](../software-requirements/srd051-pwd.md#ac4)

<!-- field: out_of_scope -->
## Out of scope

- Changing the working directory is not supported and not tested.
- Logical mode (-L) behavior depends on the PWD environment variable, which may vary between test environments.
