---
id: rel04.1-uc002-readlink
title: "Print symlink target or canonical path via readlink"
test_suite: test-rel04.1
---

<!-- field: summary -->
## Summary

The operator invokes the Go readlink binary to print the target of a symbolic link
or to canonicalize a path. readlink supports -f (canonicalize), -e (all must exist),
-m (none need exist), and -n (no trailing newline). The differential testing harness
runs both the Go binary and the Homebrew reference binary (greadlink from coreutils)
with the same arguments and compares stdout byte-for-byte.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd050-readlink.yaml) and invokes do-work to
produce a passing differential test for cmd/readlink.

<!-- field: flow -->
## Flow

- F1: Build cmd/readlink via mage build. Requires no prior steps.
- F2: Run ./bin/readlink with each flag combination (default symlink target, -f, -e, -m, -n, multiple operands, non-symlink operand). Requires F1 (binary must be built).
- F3: The differential testing harness (pkg/testutils) executes both ./bin/readlink and greadlink with identical arguments and environment, comparing stdout byte-for-byte and exit codes. Requires F1 (binary must be built).

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/readlink | symlink target and canonicalization (srd050-readlink R1, R2, R3) |
| T2 | pkg/testutils | RunDiffTests, stdout comparison |
| T3 | pkg/sys | InstallSIGPIPEHandler |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for all flag combinations (default, -f, -e, -m,
-n, multiple operands, non-symlink operand, and error cases), confirming full
parity with greadlink.

<!-- field: traces -->
#### Traces

- [srd050-readlink](../software-requirements/srd050-readlink.md) [AC1](../software-requirements/srd050-readlink.md#ac1)
- [srd050-readlink](../software-requirements/srd050-readlink.md) [AC2](../software-requirements/srd050-readlink.md#ac2)
- [srd050-readlink](../software-requirements/srd050-readlink.md) [AC3](../software-requirements/srd050-readlink.md#ac3)
- [srd050-readlink](../software-requirements/srd050-readlink.md) [AC4](../software-requirements/srd050-readlink.md#ac4)

<!-- field: out_of_scope -->
## Out of scope

- Creating or modifying symbolic links is not supported; use ln for that.
- Relative output (--relative-to) is not supported; use realpath for that.
