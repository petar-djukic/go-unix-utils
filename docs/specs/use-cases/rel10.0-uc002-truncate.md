---
id: rel10.0-uc002-truncate
title: "Shrink or extend file size via truncate"
test_suite: test-rel10.0
---

<!-- field: summary -->
## Summary

The operator runs the Go truncate binary to set or adjust file sizes. The binary
supports absolute sizes, relative adjustments, unit suffixes, and reference files.
The differential testing harness runs both the Go binary and the Homebrew reference
binary (gtruncate from coreutils) with identical inputs and confirms behavior parity.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd083-truncate.yaml) and invokes do-work to
produce a passing differential test for cmd/truncate.

<!-- field: flow -->
## Flow

- F1: The operator exercises truncate with absolute size (-s 100), relative size (-s +50, -s -10), unit suffixes (-s 1K), and reference file (-r ref).
- F2: The operator tests --no-create mode, multiple files, and error cases.
- F3: The differential testing harness (pkg/testutils) executes both ./bin/truncate and gtruncate with the same inputs and compares resulting file sizes.

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/truncate | file size control, relative adjustment, reference file (srd083-truncate R1, R2, R3) |
| T2 | pkg/testutils | RunDiffTests, binary execution and comparison |
| T3 | pkg/sys | InstallSIGPIPEHandler for graceful SIGPIPE handling |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for absolute size, relative adjustment, reference
file, no-create mode, and error cases, confirming full parity with gtruncate.

<!-- field: traces -->
#### Traces

- [srd083-truncate](../software-requirements/srd083-truncate.md) [AC1](../software-requirements/srd083-truncate.md#ac1)
- [srd083-truncate](../software-requirements/srd083-truncate.md) [AC2](../software-requirements/srd083-truncate.md#ac2)
- [srd083-truncate](../software-requirements/srd083-truncate.md) [AC3](../software-requirements/srd083-truncate.md#ac3)
- [srd083-truncate](../software-requirements/srd083-truncate.md) [AC4](../software-requirements/srd083-truncate.md#ac4)
- [srd083-truncate](../software-requirements/srd083-truncate.md) [AC5](../software-requirements/srd083-truncate.md#ac5)

<!-- field: out_of_scope -->
## Out of scope

- Sparse file optimization is not implemented.
