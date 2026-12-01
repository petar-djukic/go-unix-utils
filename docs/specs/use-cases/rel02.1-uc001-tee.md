---
id: rel02.1-uc001-tee
title: "Copy stdin to stdout and files via tee"
test_suite: test-rel02.1
---

<!-- field: summary -->
## Summary

The operator pipes data through the Go tee binary to capture a copy in one or more
files while passing the stream through to stdout. The differential testing harness
runs both the Go binary and the Homebrew reference binary (gtee from coreutils) with
the same arguments, stdin, and environment, then compares stdout and output file
contents byte-for-byte.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd017-tee.yaml) and invokes do-work to
produce a passing differential test for cmd/tee.

<!-- field: flow -->
## Flow

- F1: The operator pipes data through tee to one or more output files. tee writes to stdout and all file arguments simultaneously (fan-out pattern).
- F2: The operator tests append mode (-a) and passthrough (no file arguments). Append mode must not truncate existing file content before writing.
- F3: The differential testing harness (pkg/testutils) executes both ./bin/tee and gtee with the same stdin and arguments. Requires F1 (binary must be built). Compares both stdout and output file contents byte-for-byte via file-state comparison.

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/tee | stdin copy, file output, append mode, SIGINT suppression (srd017-tee R1, R2, R3) |
| T2 | pkg/testutils | RunDiffTests, stdout and file comparison |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for single file, multiple files, append mode,
passthrough, and write-error cases, confirming full parity with gtee.

<!-- field: traces -->
#### Traces

- [srd017-tee](../software-requirements/srd017-tee.md) [AC1](../software-requirements/srd017-tee.md#ac1)
- [srd017-tee](../software-requirements/srd017-tee.md) [AC2](../software-requirements/srd017-tee.md#ac2)
- [srd017-tee](../software-requirements/srd017-tee.md) [AC3](../software-requirements/srd017-tee.md#ac3)
- [srd017-tee](../software-requirements/srd017-tee.md) [AC4](../software-requirements/srd017-tee.md#ac4)
- [srd017-tee](../software-requirements/srd017-tee.md) [AC5](../software-requirements/srd017-tee.md#ac5)

<!-- sc: S2 -->
### S2

Write-error handling: tee exits 1 when an output file cannot be opened, prints
a diagnostic to stderr, and continues writing to remaining destinations. This
validates error-recovery across multiple output streams.

<!-- field: traces -->
#### Traces

- [srd017-tee](../software-requirements/srd017-tee.md) [AC4](../software-requirements/srd017-tee.md#ac4)

<!-- field: out_of_scope -->
## Out of scope

- SIGINT suppression (-i) is tested for compilation but interactive signal delivery is not automated in the differential harness.
- Output-error modes (--output-error) and -p flag are excluded per the PRD.
