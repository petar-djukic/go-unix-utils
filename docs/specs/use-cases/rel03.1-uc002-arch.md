---
id: rel03.1-uc002-arch
title: "Print machine hardware name via arch"
test_suite: test-rel03.1
---

<!-- field: summary -->
## Summary

The operator invokes the Go arch binary to print the machine hardware name (e.g.,
x86_64, arm64), equivalent to uname -m. The differential testing harness runs both
the Go binary and the Homebrew reference binary (garch from coreutils) with the same
arguments and compares stdout byte-for-byte.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd045-arch.yaml) and invokes do-work to
produce a passing differential test for cmd/arch.

<!-- field: flow -->
## Flow

- F1: Build cmd/arch via mage build. Requires no prior steps.
- F2: The differential testing harness (pkg/testutils) executes both ./bin/arch and garch with identical arguments and environment, comparing stdout byte-for-byte and exit codes. Requires F1 (binary must be built).

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/arch | machine hardware name output (srd045-arch R1, R2) |
| T2 | pkg/testutils | RunDiffTests, stdout comparison |
| T3 | pkg/sys | InstallSIGPIPEHandler |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for normal invocation and error cases (extra
operand, unknown flag), confirming full parity with garch.

<!-- field: traces -->
#### Traces

- [srd045-arch](../software-requirements/srd045-arch.md) [AC1](../software-requirements/srd045-arch.md#ac1)
- [srd045-arch](../software-requirements/srd045-arch.md) [AC2](../software-requirements/srd045-arch.md#ac2)
- [srd045-arch](../software-requirements/srd045-arch.md) [AC3](../software-requirements/srd045-arch.md#ac3)

<!-- field: out_of_scope -->
## Out of scope

- Processor type (-p) and hardware platform (-i) are not reported by arch; use uname for those fields.
