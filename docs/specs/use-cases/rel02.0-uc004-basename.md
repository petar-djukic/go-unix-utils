---
id: rel02.0-uc004-basename
title: "Strip directory and suffix from filenames via basename"
test_suite: test-rel02.0
---

<!-- field: summary -->
## Summary

The operator invokes the Go basename binary with file paths to extract the filename
component, optionally removing a suffix. The differential testing harness runs both
the Go binary and the Homebrew reference binary (gbasename from coreutils) with the
same arguments and compares stdout byte-for-byte.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd015-basename.yaml) and invokes do-work to
produce a passing differential test for cmd/basename.

<!-- field: flow -->
## Flow

- F1: The operator exercises basename in single-path mode with optional suffix removal, and in multi-path mode (-a, -s). All modes are pure string operations on path components; no filesystem access occurs.
- F2: The differential testing harness (pkg/testutils) executes both ./bin/basename and gbasename with the same arguments. Requires F1 (binary must be built). Edge cases (root, trailing slashes, empty string) are included to catch boundary behavior.

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/basename | path stripping, suffix removal, multi-argument mode, NUL output (srd015-basename R1, R2, R3) |
| T2 | pkg/testutils | RunDiffTests, stdout comparison |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for simple paths, suffix removal, -a, -s, -z,
root, trailing slashes, and empty string, confirming full parity with gbasename.

<!-- field: traces -->
#### Traces

- [srd015-basename](../software-requirements/srd015-basename.md) [AC1](../software-requirements/srd015-basename.md#ac1)
- [srd015-basename](../software-requirements/srd015-basename.md) [AC2](../software-requirements/srd015-basename.md#ac2)
- [srd015-basename](../software-requirements/srd015-basename.md) [AC3](../software-requirements/srd015-basename.md#ac3)
- [srd015-basename](../software-requirements/srd015-basename.md) [AC4](../software-requirements/srd015-basename.md#ac4)
- [srd015-basename](../software-requirements/srd015-basename.md) [AC5](../software-requirements/srd015-basename.md#ac5)
- [srd015-basename](../software-requirements/srd015-basename.md) [AC6](../software-requirements/srd015-basename.md#ac6)

<!-- field: out_of_scope -->
## Out of scope

- Encoding-specific path handling is not tested; paths are byte sequences with "/" as separator.
- NUL-delimited output (-z) is tested for byte correctness but not for consumption by downstream tools (xargs -0).
