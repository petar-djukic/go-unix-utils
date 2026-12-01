---
id: rel03.1-uc001-uname
title: "Print system information via uname"
test_suite: test-rel03.1
---

<!-- field: summary -->
## Summary

The operator invokes the Go uname binary to print system information fields such as
kernel name, hostname, kernel release, version, and machine architecture. Individual
flags select specific fields; -a prints all fields in canonical order. The differential
testing harness runs both the Go binary and the Homebrew reference binary (guname from
coreutils) with the same flags and compares stdout byte-for-byte.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd044-uname.yaml) and invokes do-work to
produce a passing differential test for cmd/uname.

<!-- field: flow -->
## Flow

- F1: Build cmd/uname via mage build. Requires no prior steps.
- F2: Run ./bin/uname with each flag combination (default, -s, -n, -r, -v, -m, -p, -i, -o, -a). Requires F1 (binary must be built).
- F3: The differential testing harness (pkg/testutils) executes both ./bin/uname and guname with identical flags and environment, comparing stdout byte-for-byte and exit codes. Requires F1 (binary must be built).

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/uname | system information output (srd044-uname R1, R2, R3) |
| T2 | pkg/testutils | RunDiffTests, stdout comparison |
| T3 | pkg/sys | InstallSIGPIPEHandler |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for all flag combinations (default, -s, -n, -r,
-v, -m, -p, -i, -o, -a, and error cases), confirming full parity with guname.

<!-- field: traces -->
#### Traces

- [srd044-uname](../software-requirements/srd044-uname.md) [AC1](../software-requirements/srd044-uname.md#ac1)
- [srd044-uname](../software-requirements/srd044-uname.md) [AC2](../software-requirements/srd044-uname.md#ac2)
- [srd044-uname](../software-requirements/srd044-uname.md) [AC3](../software-requirements/srd044-uname.md#ac3)
- [srd044-uname](../software-requirements/srd044-uname.md) [AC4](../software-requirements/srd044-uname.md#ac4)

<!-- field: out_of_scope -->
## Out of scope

- Setting system information is not supported and not tested.
- Long-form flag names beyond --help and --version are not tested.
