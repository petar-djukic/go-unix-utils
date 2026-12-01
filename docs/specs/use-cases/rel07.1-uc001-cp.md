---
id: rel07.1-uc001-cp
title: "Copy files and directories via cp"
test_suite: test-rel07.1
---

<!-- field: summary -->
## Summary

The operator invokes the Go cp binary to duplicate files and directory trees. The
differential testing harness runs both the Go binary and the Homebrew reference
binary (gcp from coreutils) with the same arguments and environment, then compares
exit codes and the resulting file system state.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd056-cp.yaml) and invokes do-work to
produce a passing differential test for cmd/cp.

<!-- field: flow -->
## Flow

- F1: The operator exercises cp with single file copy, multi-file copy into a directory, -r recursive directory copy, -p preserve (mode, ownership, timestamps), -a archive, -f force, -n no-clobber, -v verbose, symlink handling (-L dereference, -P no-dereference), and error cases (missing source, directory without -r). The -r flag changes the processing model from single-file to recursive tree traversal, and -a combines -r with full attribute preservation.
- F2: The differential testing harness (pkg/testutils) executes both ./bin/cp and gcp with the same arguments and environment. Requires F1 (binary must be built). The harness compares exit codes and resulting file system state (existence, content, permissions).

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/cp | single copy, multi-file, recursive, preserve, archive, force, no-clobber, interactive, symlinks, verbose (srd056-cp R1, R2, R3, R4) |
| T2 | pkg/testutils | RunDiffTests, exit code and file system comparison |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for single file copy, multi-file copy, -r
recursive, -p preserve, -a archive, -f force, -n no-clobber, -v verbose,
symlink handling, and error cases (missing source, directory without -r),
confirming full parity with gcp.

<!-- field: traces -->
#### Traces

- [srd056-cp](../software-requirements/srd056-cp.md) [AC1](../software-requirements/srd056-cp.md#ac1)
- [srd056-cp](../software-requirements/srd056-cp.md) [AC2](../software-requirements/srd056-cp.md#ac2)
- [srd056-cp](../software-requirements/srd056-cp.md) [AC3](../software-requirements/srd056-cp.md#ac3)
- [srd056-cp](../software-requirements/srd056-cp.md) [AC4](../software-requirements/srd056-cp.md#ac4)
- [srd056-cp](../software-requirements/srd056-cp.md) [AC5](../software-requirements/srd056-cp.md#ac5)
- [srd056-cp](../software-requirements/srd056-cp.md) [AC6](../software-requirements/srd056-cp.md#ac6)
- [srd056-cp](../software-requirements/srd056-cp.md) [AC7](../software-requirements/srd056-cp.md#ac7)

<!-- field: out_of_scope -->
## Out of scope

- Reflink and sparse file support are excluded per the PRD.
