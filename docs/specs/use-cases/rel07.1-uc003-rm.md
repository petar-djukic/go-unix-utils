---
id: rel07.1-uc003-rm
title: "Remove files or directories via rm"
test_suite: test-rel07.1
---

<!-- field: summary -->
## Summary

The operator invokes the Go rm binary to delete files and directory trees. The
differential testing harness runs both the Go binary and the Homebrew reference
binary (grm from coreutils) with the same arguments and environment, then compares
exit codes and the resulting file system state.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd058-rm.yaml) and invokes do-work to
produce a passing differential test for cmd/rm.

<!-- field: flow -->
## Flow

- F1: The operator exercises rm with single file removal, multi-file removal, -r recursive directory removal, -f force (suppress errors on non-existent), -d empty directory removal, -v verbose, and error cases (directory without -r, refusing '.' and '..'). The -r flag changes the processing model from single-entry unlink to recursive tree traversal, and -f suppresses the non-existent error that would normally cause a non-zero exit.
- F2: The differential testing harness (pkg/testutils) executes both ./bin/rm and grm with the same arguments and environment. Requires F1 (binary must be built). The harness compares exit codes and resulting file system state (file existence).

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/rm | single removal, multi-file, recursive, force, interactive, verbose, empty directory (srd058-rm R1, R2, R3, R4) |
| T2 | pkg/testutils | RunDiffTests, exit code and file system comparison |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for single file removal, multi-file removal,
-r recursive, -f force on non-existent, -d empty directory, -v verbose,
error on directory without -r, and refusing '.' or '..', confirming full
parity with grm.

<!-- field: traces -->
#### Traces

- [srd058-rm](../software-requirements/srd058-rm.md) [AC1](../software-requirements/srd058-rm.md#ac1)
- [srd058-rm](../software-requirements/srd058-rm.md) [AC2](../software-requirements/srd058-rm.md#ac2)
- [srd058-rm](../software-requirements/srd058-rm.md) [AC3](../software-requirements/srd058-rm.md#ac3)
- [srd058-rm](../software-requirements/srd058-rm.md) [AC4](../software-requirements/srd058-rm.md#ac4)
- [srd058-rm](../software-requirements/srd058-rm.md) [AC5](../software-requirements/srd058-rm.md#ac5)
- [srd058-rm](../software-requirements/srd058-rm.md) [AC6](../software-requirements/srd058-rm.md#ac6)
- [srd058-rm](../software-requirements/srd058-rm.md) [AC7](../software-requirements/srd058-rm.md#ac7)

<!-- field: out_of_scope -->
## Out of scope

- One-file-system mode is excluded per the PRD.
