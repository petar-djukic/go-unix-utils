---
id: rel02.2-uc002-seq
title: "Print a sequence of numbers via seq"
test_suite: test-rel02.2
---

<!-- field: summary -->
## Summary

The operator invokes the Go seq binary to generate a sequence of numbers for shell
scripting and pipeline use. The differential testing harness runs both the Go binary
and the Homebrew reference binary (gseq from coreutils) with the same arguments and
environment, then compares stdout byte-for-byte.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd019-seq.yaml) and invokes do-work to produce
a passing differential test for cmd/seq.

<!-- field: flow -->
## Flow

- F1: The operator exercises seq in all three argument forms (LAST, FIRST LAST, FIRST INCREMENT LAST) including descending sequences with negative increments.
- F2: The operator tests output formatting: equal-width padding (-w), printf-style format strings (-f), and custom separators (-s). These interact with the number generation: -w width is computed from the widest endpoint.
- F3: The differential testing harness (pkg/testutils) executes both ./bin/seq and gseq with the same arguments. Requires F1 (binary must be built). Floating-point precision matching is validated by byte-for-byte comparison.

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/seq | argument forms, sequence generation, formatting (srd019-seq R1, R2, R3) |
| T2 | pkg/testutils | RunDiffTests, stdout comparison |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for all argument forms, -w, -f, -s, descending,
floating-point, and error cases, confirming full parity with gseq.

<!-- field: traces -->
#### Traces

- [srd019-seq](../software-requirements/srd019-seq.md) [AC1](../software-requirements/srd019-seq.md#ac1)
- [srd019-seq](../software-requirements/srd019-seq.md) [AC2](../software-requirements/srd019-seq.md#ac2)
- [srd019-seq](../software-requirements/srd019-seq.md) [AC3](../software-requirements/srd019-seq.md#ac3)
- [srd019-seq](../software-requirements/srd019-seq.md) [AC4](../software-requirements/srd019-seq.md#ac4)
- [srd019-seq](../software-requirements/srd019-seq.md) [AC5](../software-requirements/srd019-seq.md#ac5)
- [srd019-seq](../software-requirements/srd019-seq.md) [AC6](../software-requirements/srd019-seq.md#ac6)
- [srd019-seq](../software-requirements/srd019-seq.md) [AC7](../software-requirements/srd019-seq.md#ac7)
- [srd019-seq](../software-requirements/srd019-seq.md) [AC8](../software-requirements/srd019-seq.md#ac8)
- [srd019-seq](../software-requirements/srd019-seq.md) [AC9](../software-requirements/srd019-seq.md#ac9)

<!-- field: out_of_scope -->
## Out of scope

- Hexadecimal integer output is excluded; use -f '%a' for hex floating-point.
- Infinity (inf) as an endpoint is excluded; sequences must be bounded.
- Locale-aware decimal separators are excluded; output always uses '.'.
