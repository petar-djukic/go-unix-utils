---
id: rel08.1-uc001-split
title: "Split files into pieces via split"
test_suite: test-rel08.1
---

<!-- field: summary -->
## Summary

The operator invokes the Go split binary to divide files into pieces by line count, byte
count, or chunk count. The differential testing harness runs both the Go binary and the
Homebrew reference binary (gsplit from coreutils) with the same arguments and environment,
then compares the output file contents and exit codes.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd067-split.yaml) and invokes do-work to produce
a passing differential test for cmd/split.

<!-- field: flow -->
## Flow

- F1: The operator exercises split with default 1000-line splitting, -l with custom line counts, -b byte splitting with size suffixes, -C line-bytes mode, -n chunk modes (N, l/N, r/N), -a suffix length, -d numeric suffixes, --additional-suffix, custom prefix, stdin input, and error cases (conflicting options, invalid counts).
- F2: The differential testing harness (pkg/testutils) executes both ./bin/split and gsplit with the same arguments and environment. Requires F1 (binary must be built). Tests compare output file contents and exit codes under LC_ALL=C.

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/split | line split, byte split, chunk split, suffix options (srd067-split R1, R2, R3, R4) |
| T2 | pkg/testutils | RunDiffTests, output file and exit code comparison |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for default line splitting, -l custom line count, -b
byte splitting, -C line-bytes, -n chunk modes, -a suffix length, -d numeric suffixes,
--additional-suffix, custom prefix, stdin input, and error cases, confirming output
and exit code parity with gsplit.

<!-- field: traces -->
#### Traces

- [srd067-split](../software-requirements/srd067-split.md) [AC1](../software-requirements/srd067-split.md#ac1)
- [srd067-split](../software-requirements/srd067-split.md) [AC2](../software-requirements/srd067-split.md#ac2)
- [srd067-split](../software-requirements/srd067-split.md) [AC3](../software-requirements/srd067-split.md#ac3)
- [srd067-split](../software-requirements/srd067-split.md) [AC4](../software-requirements/srd067-split.md#ac4)
- [srd067-split](../software-requirements/srd067-split.md) [AC5](../software-requirements/srd067-split.md#ac5)

<!-- field: out_of_scope -->
## Out of scope

- --filter mode is not tested via differential comparison because it executes shell commands.
- --verbose output is excluded per the PRD.
