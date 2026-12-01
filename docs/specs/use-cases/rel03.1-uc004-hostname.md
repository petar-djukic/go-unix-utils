---
id: rel03.1-uc004-hostname
title: "Print system hostname via hostname"
test_suite: test-rel03.1
---

<!-- field: summary -->
## Summary

The operator invokes the Go hostname binary to print the system hostname. The GNU
coreutils hostname is a minimal utility that prints the hostname and exits. The
differential testing harness runs both the Go binary and the Homebrew reference binary
(ghostname from coreutils) with the same arguments and compares stdout byte-for-byte.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd047-hostname.yaml) and invokes do-work to
produce a passing differential test for cmd/hostname.

<!-- field: flow -->
## Flow

- F1: Build cmd/hostname via mage build. Requires no prior steps.
- F2: The differential testing harness (pkg/testutils) executes both ./bin/hostname and ghostname with identical arguments and environment, comparing stdout byte-for-byte and exit codes. Requires F1 (binary must be built).

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/hostname | hostname output (srd047-hostname R1, R2) |
| T2 | pkg/testutils | RunDiffTests, stdout comparison |
| T3 | pkg/sys | InstallSIGPIPEHandler |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for normal invocation and error cases (extra
operand, unknown flag), confirming full parity with ghostname.

<!-- field: traces -->
#### Traces

- [srd047-hostname](../software-requirements/srd047-hostname.md) [AC1](../software-requirements/srd047-hostname.md#ac1)
- [srd047-hostname](../software-requirements/srd047-hostname.md) [AC2](../software-requirements/srd047-hostname.md#ac2)
- [srd047-hostname](../software-requirements/srd047-hostname.md) [AC3](../software-requirements/srd047-hostname.md#ac3)

<!-- field: out_of_scope -->
## Out of scope

- Setting the hostname is not supported and not tested.
- Flags found in net-tools hostname (-s, -f, -d, -i) are not part of the GNU coreutils hostname and are not tested.
