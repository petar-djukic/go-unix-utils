---
id: rel08.1-uc004-fmt
title: "Reformat text paragraphs via fmt"
test_suite: test-rel08.1
---

<!-- field: summary -->
## Summary

The operator invokes the Go fmt binary to reformat paragraphs of text to a specified line
width. The differential testing harness runs both the Go binary and the Homebrew reference
binary (gfmt from coreutils) with the same arguments and environment, then compares stdout
and exit codes.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd070-fmt.yaml) and invokes do-work to produce
a passing differential test for cmd/fmt.

<!-- field: flow -->
## Flow

- F1: The operator exercises fmt with default 75-character formatting, -w custom width, -g goal width, -s split-only mode, -u uniform spacing, -p prefix mode, -t tagged paragraph, multi-file input, stdin input, blank line paragraph boundaries, indentation preservation, and error cases (invalid width, missing file).
- F2: The differential testing harness (pkg/testutils) executes both ./bin/fmt and gfmt with the same arguments and environment. Requires F1 (binary must be built). Tests compare stdout and exit codes under LC_ALL=C.

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/fmt | paragraph formatting, width control, split-only, uniform-spacing, prefix mode, tagged-paragraph (srd070-fmt R1, R2, R3, R4, R5) |
| T2 | pkg/testutils | RunDiffTests, stdout and exit code comparison |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for default formatting, custom width, goal width,
split-only mode, uniform spacing, prefix mode, tagged paragraph, multi-file input,
stdin input, paragraph boundaries, indentation preservation, and error cases,
confirming output and exit code parity with gfmt.

<!-- field: traces -->
#### Traces

- [srd070-fmt](../software-requirements/srd070-fmt.md) [AC1](../software-requirements/srd070-fmt.md#ac1)
- [srd070-fmt](../software-requirements/srd070-fmt.md) [AC2](../software-requirements/srd070-fmt.md#ac2)
- [srd070-fmt](../software-requirements/srd070-fmt.md) [AC3](../software-requirements/srd070-fmt.md#ac3)
- [srd070-fmt](../software-requirements/srd070-fmt.md) [AC4](../software-requirements/srd070-fmt.md#ac4)
- [srd070-fmt](../software-requirements/srd070-fmt.md) [AC5](../software-requirements/srd070-fmt.md#ac5)
- [srd070-fmt](../software-requirements/srd070-fmt.md) [AC6](../software-requirements/srd070-fmt.md#ac6)
- [srd070-fmt](../software-requirements/srd070-fmt.md) [AC7](../software-requirements/srd070-fmt.md#ac7)

<!-- field: out_of_scope -->
## Out of scope

- Crown margin mode (-c) is excluded per the PRD.
- Locale-aware line breaking is excluded per the PRD.
