---
id: rel05.1-uc002-unexpand
title: "Convert spaces to tabs via unexpand"
test_suite: test-rel05.1
---

<!-- field: summary -->
## Summary

The operator runs the Go unexpand binary on one or more files or stdin. By default the
binary converts only leading whitespace runs to tabs where alignment permits; with -a it
converts all whitespace runs in the line. The differential testing harness then runs
both the Go binary and the Homebrew reference binary (gunexpand from coreutils) with
identical inputs and confirms that their outputs are identical byte-for-byte.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd025-unexpand.yaml) and invokes do-work to produce
a passing differential test for cmd/unexpand.

<!-- field: flow -->
## Flow

- F1: The operator exercises unexpand in default mode (leading whitespace only) and all-whitespace mode (-a). -a changes the processing scope from leading-only to full-line whitespace conversion.
- F2: The operator tests partial space runs (not reaching a tab stop) and custom tab stops (-t N) to verify alignment-aware conversion. -t implies -a, changing the default scope.
- F3: The differential testing harness (pkg/testutils) executes both ./bin/unexpand and gunexpand with the same stdin, args, and environment. Requires F1 (binary must be built).

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/unexpand | space-to-tab conversion, leading vs. all-whitespace mode, custom tab stops (srd025-unexpand R1, R2, R3) |
| T2 | pkg/testutils | RunDiffTests, binary execution and byte-for-byte comparison |
| T3 | pkg/sys | InstallSIGPIPEHandler for graceful SIGPIPE handling |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for default leading-only mode, -a all-whitespace mode,
partial space runs, -t N custom tab stops, and non-leading space preservation,
confirming full parity with gunexpand.

<!-- field: traces -->
#### Traces

- [srd025-unexpand](../software-requirements/srd025-unexpand.md) [AC1](../software-requirements/srd025-unexpand.md#ac1)
- [srd025-unexpand](../software-requirements/srd025-unexpand.md) [AC2](../software-requirements/srd025-unexpand.md#ac2)
- [srd025-unexpand](../software-requirements/srd025-unexpand.md) [AC3](../software-requirements/srd025-unexpand.md#ac3)
- [srd025-unexpand](../software-requirements/srd025-unexpand.md) [AC4](../software-requirements/srd025-unexpand.md#ac4)
- [srd025-unexpand](../software-requirements/srd025-unexpand.md) [AC5](../software-requirements/srd025-unexpand.md#ac5)
- [srd025-unexpand](../software-requirements/srd025-unexpand.md) [AC6](../software-requirements/srd025-unexpand.md#ac6)

<!-- field: out_of_scope -->
## Out of scope

- unexpand is not a lossless inverse of expand for all inputs; the asymmetry is intentional.
- Unicode multi-column character width is not tested; LC_ALL=C is used.
