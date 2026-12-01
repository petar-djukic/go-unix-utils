---
id: rel05.3-uc001-uniq
title: "Filter adjacent duplicate lines via uniq"
test_suite: test-rel05.3
---

<!-- field: summary -->
## Summary

The operator runs the Go uniq binary on a file or stdin. The binary processes adjacent
duplicate lines, printing each unique run once by default, or filtering by duplicate-
only or unique-only modes. The differential testing harness then runs both the Go
binary and the Homebrew reference binary (guniq from coreutils) with identical inputs
and confirms that their outputs are identical byte-for-byte.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd028-uniq.yaml) and invokes do-work to produce
a passing differential test for cmd/uniq.

<!-- field: flow -->
## Flow

- F1: The operator exercises uniq in default mode, with output filters (-d, -u, -c), and with comparison modifiers (-i, -f, -s, -w). -c changes the output format by prepending a count prefix; -f/-s change which portion of each line is compared.
- F2: The operator tests adjacent duplicates, non-adjacent duplicates (which uniq does not merge), and case-insensitive comparison to verify run-detection boundaries.
- F3: The differential testing harness (pkg/testutils) executes both ./bin/uniq and guniq with the same stdin, args, and environment. Requires F1 (binary must be built).

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/uniq | run detection, output filtering, count prefix, field/char skip, case folding (srd028-uniq R1, R2, R3) |
| T2 | pkg/testutils | RunDiffTests, binary execution and byte-for-byte comparison |
| T3 | pkg/sys | InstallSIGPIPEHandler for graceful SIGPIPE handling |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for default deduplication, -c count prefix, -d
duplicate-only, -u unique-only, -i case-insensitive, and -f/-s field/char skip,
confirming full parity with guniq.

<!-- field: traces -->
#### Traces

- [srd028-uniq](../software-requirements/srd028-uniq.md) [AC1](../software-requirements/srd028-uniq.md#ac1)
- [srd028-uniq](../software-requirements/srd028-uniq.md) [AC2](../software-requirements/srd028-uniq.md#ac2)
- [srd028-uniq](../software-requirements/srd028-uniq.md) [AC3](../software-requirements/srd028-uniq.md#ac3)
- [srd028-uniq](../software-requirements/srd028-uniq.md) [AC4](../software-requirements/srd028-uniq.md#ac4)
- [srd028-uniq](../software-requirements/srd028-uniq.md) [AC5](../software-requirements/srd028-uniq.md#ac5)
- [srd028-uniq](../software-requirements/srd028-uniq.md) [AC6](../software-requirements/srd028-uniq.md#ac6)
- [srd028-uniq](../software-requirements/srd028-uniq.md) [AC7](../software-requirements/srd028-uniq.md#ac7)

<!-- field: out_of_scope -->
## Out of scope

- uniq does not sort its input; tests use pre-sorted or deliberately ordered input.
- The --group flag is not implemented.
