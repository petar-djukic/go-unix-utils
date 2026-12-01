---
id: rel08.0-uc001-date
title: "Display and format date/time via date"
test_suite: test-rel08.0
---

<!-- field: summary -->
## Summary

The operator invokes the Go date binary to print formatted date and time output. The
differential testing harness runs both the Go binary and the Homebrew reference binary
(gdate from coreutils) with the same arguments and environment, then compares stdout
and exit codes. Tests use fixed epoch timestamps via -d @EPOCH to produce deterministic
output.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd060-date.yaml) and invokes do-work to produce
a passing differential test for cmd/date.

<!-- field: flow -->
## Flow

- F1: The operator exercises date with default output (using fixed epoch), +FORMAT with various conversion specifications (%Y, %m, %d, %H, %M, %S, %s, %N, %Z), -d with epoch and ISO strings, -u UTC mode, -r reference file, padding modifiers (%-d, %_d, %0d), and error cases (invalid date string, missing reference file).
- F2: The differential testing harness (pkg/testutils) executes both ./bin/date and gdate with the same arguments and environment. Requires F1 (binary must be built). All tests set TZ=UTC and use -d @EPOCH for deterministic comparison.

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/date | format output, date parsing, UTC mode, reference file (srd060-date R1, R2, R3, R4) |
| T2 | pkg/testutils | RunDiffTests, stdout and exit code comparison |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for fixed-epoch formatting, all conversion specs,
-d date parsing, -u UTC mode, -r reference file, padding modifiers, and error
cases, confirming output and exit code parity with gdate.

<!-- field: traces -->
#### Traces

- [srd060-date](../software-requirements/srd060-date.md) [AC1](../software-requirements/srd060-date.md#ac1)
- [srd060-date](../software-requirements/srd060-date.md) [AC2](../software-requirements/srd060-date.md#ac2)
- [srd060-date](../software-requirements/srd060-date.md) [AC3](../software-requirements/srd060-date.md#ac3)
- [srd060-date](../software-requirements/srd060-date.md) [AC4](../software-requirements/srd060-date.md#ac4)
- [srd060-date](../software-requirements/srd060-date.md) [AC5](../software-requirements/srd060-date.md#ac5)

<!-- field: out_of_scope -->
## Out of scope

- Default (current time) output is not tested via differential comparison because the two binaries execute at slightly different times. Tests use -d @EPOCH exclusively.
- Relative date strings (yesterday, 2 days ago) are excluded per the PRD.
