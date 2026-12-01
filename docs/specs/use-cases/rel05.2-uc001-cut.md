---
id: rel05.2-uc001-cut
title: "Extract fields and byte ranges from lines via cut"
test_suite: test-rel05.2
---

<!-- field: summary -->
## Summary

The operator runs the Go cut binary on one or more files or stdin. The binary extracts
the selected bytes, characters, or delimited fields from each line and writes them to
stdout. The differential testing harness then runs both the Go binary and the Homebrew
reference binary (gcut from coreutils) with identical inputs and confirms that their
outputs are identical byte-for-byte.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd026-cut.yaml) and invokes do-work to produce
a passing differential test for cmd/cut.

<!-- field: flow -->
## Flow

- F1: The operator exercises cut in byte mode (-b), character mode (-c), and field mode (-f) with delimiter (-d), suppress (-s), complement (--complement), and output delimiter (--output-delimiter). Field mode changes the extraction model from positional bytes to delimiter-split fields.
- F2: The operator tests range list syntax (N, N-M, N-, -M) and --complement to verify selection inversion across all modes.
- F3: The differential testing harness (pkg/testutils) executes both ./bin/cut and gcut with the same stdin, args, and environment. Requires F1 (binary must be built).

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/cut | byte/char/field extraction, range list parsing, delimiter handling, complement mode (srd026-cut R1, R2, R3) |
| T2 | pkg/testutils | RunDiffTests, binary execution and byte-for-byte comparison |
| T3 | pkg/sys | InstallSIGPIPEHandler for graceful SIGPIPE handling |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for -b byte ranges, -f field selection with -d,
-f with -s, --complement, --output-delimiter, and range list syntax,
confirming full parity with gcut.

<!-- field: traces -->
#### Traces

- [srd026-cut](../software-requirements/srd026-cut.md) [AC1](../software-requirements/srd026-cut.md#ac1)
- [srd026-cut](../software-requirements/srd026-cut.md) [AC2](../software-requirements/srd026-cut.md#ac2)
- [srd026-cut](../software-requirements/srd026-cut.md) [AC3](../software-requirements/srd026-cut.md#ac3)
- [srd026-cut](../software-requirements/srd026-cut.md) [AC4](../software-requirements/srd026-cut.md#ac4)
- [srd026-cut](../software-requirements/srd026-cut.md) [AC5](../software-requirements/srd026-cut.md#ac5)
- [srd026-cut](../software-requirements/srd026-cut.md) [AC6](../software-requirements/srd026-cut.md#ac6)
- [srd026-cut](../software-requirements/srd026-cut.md) [AC7](../software-requirements/srd026-cut.md#ac7)

<!-- field: out_of_scope -->
## Out of scope

- Multi-byte delimiter support is not tested; -d accepts one byte.
- Locale-aware character cutting for -c is not tested beyond LC_ALL=C behavior.
