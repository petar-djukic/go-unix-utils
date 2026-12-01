---
id: rel08.1-uc005-numfmt
title: "Convert numbers to/from human-readable format via numfmt"
test_suite: test-rel08.1
---

<!-- field: summary -->
## Summary

The operator invokes the Go numfmt binary to convert numbers between raw numeric values
and human-readable formats with SI or IEC suffixes. The differential testing harness runs
both the Go binary and the Homebrew reference binary (gnumfmt from coreutils) with the
same arguments and environment, then compares stdout and exit codes.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd071-numfmt.yaml) and invokes do-work to produce
a passing differential test for cmd/numfmt.

<!-- field: flow -->
## Flow

- F1: The operator exercises numfmt with --to si/iec/iec-i, --from si/iec, --format with width and precision, --padding, --round modes (up, down, from-zero, towards-zero, nearest), --suffix, --field selection, --delimiter, --header, --to-unit/--from-unit, stdin and operand input, and error cases (invalid number, unknown suffix).
- F2: The differential testing harness (pkg/testutils) executes both ./bin/numfmt and gnumfmt with the same arguments and environment. Requires F1 (binary must be built). Tests compare stdout and exit codes under LC_ALL=C.

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/numfmt | unit conversion, format control, field selection, header mode (srd071-numfmt R1, R2, R3, R4) |
| T2 | pkg/testutils | RunDiffTests, stdout and exit code comparison |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for --to and --from conversions, format control,
padding, rounding modes, suffix, field selection, delimiter, header mode,
unit scaling, stdin and operand input, and error cases, confirming output and
exit code parity with gnumfmt.

<!-- field: traces -->
#### Traces

- [srd071-numfmt](../software-requirements/srd071-numfmt.md) [AC1](../software-requirements/srd071-numfmt.md#ac1)
- [srd071-numfmt](../software-requirements/srd071-numfmt.md) [AC2](../software-requirements/srd071-numfmt.md#ac2)
- [srd071-numfmt](../software-requirements/srd071-numfmt.md) [AC3](../software-requirements/srd071-numfmt.md#ac3)
- [srd071-numfmt](../software-requirements/srd071-numfmt.md) [AC4](../software-requirements/srd071-numfmt.md#ac4)
- [srd071-numfmt](../software-requirements/srd071-numfmt.md) [AC5](../software-requirements/srd071-numfmt.md#ac5)

<!-- field: out_of_scope -->
## Out of scope

- Locale-aware digit grouping is excluded per the PRD.
- --grouping is excluded per the PRD.
