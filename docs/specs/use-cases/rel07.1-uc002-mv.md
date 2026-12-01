---
id: rel07.1-uc002-mv
title: "Move or rename files via mv"
test_suite: test-rel07.1
---

<!-- field: summary -->
## Summary

The operator invokes the Go mv binary to move or rename files and directories. The
differential testing harness runs both the Go binary and the Homebrew reference
binary (gmv from coreutils) with the same arguments and environment, then compares
exit codes and the resulting file system state.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd057-mv.yaml) and invokes do-work to
produce a passing differential test for cmd/mv.

<!-- field: flow -->
## Flow

- F1: The operator exercises mv with single file rename, move into directory, multi-file move, -f force, -n no-clobber, -v verbose, -t target directory, directory move (no -r needed), and error cases (missing source, permission denied). Unlike cp, mv does not require -r for directories because rename(2) operates on directory entries directly.
- F2: The differential testing harness (pkg/testutils) executes both ./bin/mv and gmv with the same arguments and environment. Requires F1 (binary must be built). The harness compares exit codes and resulting file system state (existence, content, location).

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/mv | rename, move into directory, multi-file, interactive, force, no-clobber, verbose, target directory (srd057-mv R1, R2, R3, R4) |
| T2 | pkg/testutils | RunDiffTests, exit code and file system comparison |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for single file rename, move into directory,
multi-file move, -f force, -n no-clobber, -v verbose, -t target directory,
directory move, and error cases (missing source, permission denied),
confirming full parity with gmv.

<!-- field: traces -->
#### Traces

- [srd057-mv](../software-requirements/srd057-mv.md) [AC1](../software-requirements/srd057-mv.md#ac1)
- [srd057-mv](../software-requirements/srd057-mv.md) [AC2](../software-requirements/srd057-mv.md#ac2)
- [srd057-mv](../software-requirements/srd057-mv.md) [AC3](../software-requirements/srd057-mv.md#ac3)
- [srd057-mv](../software-requirements/srd057-mv.md) [AC4](../software-requirements/srd057-mv.md#ac4)
- [srd057-mv](../software-requirements/srd057-mv.md) [AC5](../software-requirements/srd057-mv.md#ac5)
- [srd057-mv](../software-requirements/srd057-mv.md) [AC6](../software-requirements/srd057-mv.md#ac6)
- [srd057-mv](../software-requirements/srd057-mv.md) [AC7](../software-requirements/srd057-mv.md#ac7)

<!-- field: out_of_scope -->
## Out of scope

- Backup mode (--backup) is excluded per the PRD.
