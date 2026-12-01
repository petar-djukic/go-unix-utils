---
id: rel03.1-uc005-hostid
title: "Print numeric host identifier via hostid"
test_suite: test-rel03.1
---

<!-- field: summary -->
## Summary

The operator invokes the Go hostid binary to print the 32-bit numeric host identifier
as an 8-digit lowercase hexadecimal number. The differential testing harness runs both
the Go binary and the Homebrew reference binary (ghostid from coreutils) with the same
arguments and compares stdout byte-for-byte.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd048-hostid.yaml) and invokes do-work to
produce a passing differential test for cmd/hostid.

<!-- field: flow -->
## Flow

- F1: Build cmd/hostid via mage build. Requires no prior steps.
- F2: The differential testing harness (pkg/testutils) executes both ./bin/hostid and ghostid with identical arguments and environment, comparing stdout byte-for-byte and exit codes. Requires F1 (binary must be built).

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/hostid | host identifier output (srd048-hostid R1, R2) |
| T2 | pkg/testutils | RunDiffTests, stdout comparison |
| T3 | pkg/sys | InstallSIGPIPEHandler |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for normal invocation and error cases (extra
operand, unknown flag), confirming full parity with ghostid.

<!-- field: traces -->
#### Traces

- [srd048-hostid](../software-requirements/srd048-hostid.md) [AC1](../software-requirements/srd048-hostid.md#ac1)
- [srd048-hostid](../software-requirements/srd048-hostid.md) [AC2](../software-requirements/srd048-hostid.md#ac2)
- [srd048-hostid](../software-requirements/srd048-hostid.md) [AC3](../software-requirements/srd048-hostid.md#ac3)

<!-- field: out_of_scope -->
## Out of scope

- Setting the host identifier is not supported and not tested.
- The meaning of the host identifier value is platform-dependent and not validated beyond matching the reference binary output.
