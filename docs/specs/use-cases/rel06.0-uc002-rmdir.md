---
id: rel06.0-uc002-rmdir
title: "Remove empty directories via rmdir"
test_suite: test-rel06.0
---

<!-- field: summary -->
## Summary

The operator invokes the Go rmdir binary to remove one or more empty
directories, optionally removing ancestor directories with -p. The
differential testing harness runs both the Go binary and the Homebrew
reference binary (grmdir from coreutils) with the same arguments and
compares stderr and exit codes.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd035-rmdir.yaml) and invokes do-work to
produce a passing differential test for cmd/rmdir.

<!-- field: flow -->
## Flow

- F1: The operator exercises rmdir with single empty directories, multiple directories, -p ancestor chains, non-empty directory errors, nonexistent directory errors, --ignore-fail-on-non-empty suppression, and -v verbose output. The -p flag changes the processing model from single removal to ascending ancestor removal.
- F2: The differential testing harness (pkg/testutils) executes both ./bin/rmdir and grmdir with the same arguments and environment. Requires F1 (binary must be built). The harness compares stdout, stderr, and exit codes.

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/rmdir | single directory removal, parent removal (-p), non-empty directory error (srd035-rmdir R1, R2, R3) |
| T2 | pkg/testutils | RunDiffTests, stdout comparison |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for single empty directory removal, multiple
directories, -p ancestor chains, non-empty directory errors, nonexistent
directory errors, --ignore-fail-on-non-empty suppression, and -v verbose
output, confirming full parity with grmdir.

<!-- field: traces -->
#### Traces

- [srd035-rmdir](../software-requirements/srd035-rmdir.md) [AC1](../software-requirements/srd035-rmdir.md#ac1)
- [srd035-rmdir](../software-requirements/srd035-rmdir.md) [AC2](../software-requirements/srd035-rmdir.md#ac2)
- [srd035-rmdir](../software-requirements/srd035-rmdir.md) [AC3](../software-requirements/srd035-rmdir.md#ac3)
- [srd035-rmdir](../software-requirements/srd035-rmdir.md) [AC4](../software-requirements/srd035-rmdir.md#ac4)
- [srd035-rmdir](../software-requirements/srd035-rmdir.md) [AC5](../software-requirements/srd035-rmdir.md#ac5)
- [srd035-rmdir](../software-requirements/srd035-rmdir.md) [AC6](../software-requirements/srd035-rmdir.md#ac6)

<!-- field: out_of_scope -->
## Out of scope

- Recursive removal of non-empty directories; that is the domain of rm -r.
- Behavior when the directory is a mount point.
