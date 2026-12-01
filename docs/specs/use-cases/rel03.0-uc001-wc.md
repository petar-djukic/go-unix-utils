---
id: rel03.0-uc001-wc
title: "Count lines, words, and bytes via wc"
test_suite: test-rel03.0
---

<!-- field: summary -->
## Summary

The operator runs the Go wc binary on one or more files or stdin. The binary counts
lines, words, and bytes (or characters, or max line length) and writes formatted results
to stdout. The differential testing harness then runs both the Go binary and the Homebrew
reference binary (gwc from coreutils) with the same stdin, args, and environment and
confirms that their outputs are identical byte-for-byte. No output normalization is
needed because wc output consists of deterministic integer counts.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd005-wc.yaml) and invokes do-work to produce
a passing differential test for cmd/wc.

<!-- field: flow -->
## Flow

- F1: Build cmd/wc via mage build. Requires no prior steps.
- F2: Run ./bin/wc with stdin or file arguments using each flag combination (default, -l, -w, -c, -m, -L, multi-file). Requires F1 (binary must be built).
- F3: The differential testing harness (pkg/testutils) executes both ./bin/wc and gwc with identical stdin, args, and environment and compares stdout byte-for-byte. Requires F1 (binary must be built).
- F4: Verify error handling: a non-existent file produces stderr output, exits 1, and remaining files are still processed. Requires F1 (binary must be built).

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/wc | line, word, byte, char, max-line-length counting, multi-file totals (srd005-wc R1, R2, R3, R4, R5, R6) |
| T2 | pkg/testutils | RunDiffTests, binary execution and comparison |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for all flag combinations (default, -l, -w, -c,
-m with LC_ALL=C, -L, multi-file with totals, stdin), confirming full parity
with gwc.

<!-- field: traces -->
#### Traces

- [srd005-wc](../software-requirements/srd005-wc.md) [AC1](../software-requirements/srd005-wc.md#ac1)
- [srd005-wc](../software-requirements/srd005-wc.md) [AC2](../software-requirements/srd005-wc.md#ac2)
- [srd005-wc](../software-requirements/srd005-wc.md) [AC3](../software-requirements/srd005-wc.md#ac3)
- [srd005-wc](../software-requirements/srd005-wc.md) [AC6](../software-requirements/srd005-wc.md#ac6)

<!-- sc: S2 -->
### S2

Error recovery across multiple file operands works correctly: a non-existent file
produces stderr output and exit 1 while remaining files are still counted, matching
gwc behavior.

<!-- field: traces -->
#### Traces

- [srd005-wc](../software-requirements/srd005-wc.md) [AC4](../software-requirements/srd005-wc.md#ac4)

<!-- field: out_of_scope -->
## Out of scope

- --files0-from is covered in the test suite but is not the primary flow of this use case.
- --total=always and --total=only are covered in the test suite but are not part of the primary flow.
- Binary input edge cases are covered in the test suite but are not the primary flow.
