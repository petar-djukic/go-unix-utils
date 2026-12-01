---
id: rel02.0-uc005-dirname
title: "Strip last component from file paths via dirname"
test_suite: test-rel02.0
---

<!-- field: summary -->
## Summary

The operator invokes the Go dirname binary with file paths to extract the directory
component. The differential testing harness runs both the Go binary and the Homebrew
reference binary (gdirname from coreutils) with the same arguments and compares stdout
byte-for-byte.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd016-dirname.yaml) and invokes do-work to
produce a passing differential test for cmd/dirname.

<!-- field: flow -->
## Flow

- F1: The operator exercises dirname with simple, nested, and edge-case paths. All operations are pure string manipulation; no filesystem access occurs.
- F2: The differential testing harness (pkg/testutils) executes both ./bin/dirname and gdirname with the same arguments. Requires F1 (binary must be built). Edge cases (root, trailing slashes, dots, multiple arguments) are included.

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/dirname | path stripping, trailing slash handling, NUL output (srd016-dirname R1, R2, R3) |
| T2 | pkg/testutils | RunDiffTests, stdout comparison |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for simple paths, nested paths, trailing slashes,
root, relative paths, dots, multiple arguments, and -z mode, confirming full
parity with gdirname.

<!-- field: traces -->
#### Traces

- [srd016-dirname](../software-requirements/srd016-dirname.md) [AC1](../software-requirements/srd016-dirname.md#ac1)
- [srd016-dirname](../software-requirements/srd016-dirname.md) [AC2](../software-requirements/srd016-dirname.md#ac2)
- [srd016-dirname](../software-requirements/srd016-dirname.md) [AC3](../software-requirements/srd016-dirname.md#ac3)
- [srd016-dirname](../software-requirements/srd016-dirname.md) [AC4](../software-requirements/srd016-dirname.md#ac4)
- [srd016-dirname](../software-requirements/srd016-dirname.md) [AC5](../software-requirements/srd016-dirname.md#ac5)
- [srd016-dirname](../software-requirements/srd016-dirname.md) [AC6](../software-requirements/srd016-dirname.md#ac6)
- [srd016-dirname](../software-requirements/srd016-dirname.md) [AC7](../software-requirements/srd016-dirname.md#ac7)

<!-- field: out_of_scope -->
## Out of scope

- Symlink resolution is not tested; dirname operates on string representation only.
- NUL-delimited output (-z) is tested for byte correctness but not for consumption by downstream tools.
