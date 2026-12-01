---
id: rel06.0-uc005-unlink
title: "Remove a single file via unlink"
test_suite: test-rel06.0
---

<!-- field: summary -->
## Summary

The operator invokes the Go unlink binary to remove exactly one file by
calling the unlink system call. Unlike rm, unlink accepts only a single
path and refuses to operate on directories. The differential testing harness
runs both the Go binary and the Homebrew reference binary (gunlink from
coreutils) with the same arguments and compares stderr and exit codes.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd038-unlink.yaml) and invokes do-work to
produce a passing differential test for cmd/unlink.

<!-- field: flow -->
## Flow

- F1: The operator exercises unlink with a regular file, a symbolic link, a nonexistent path, a directory, zero arguments, and multiple arguments. unlink is deliberately minimal: it calls unlink(2) on exactly one path and rejects all other usage.
- F2: The differential testing harness (pkg/testutils) executes both ./bin/unlink and gunlink with the same arguments and environment. Requires F1 (binary must be built). The harness compares stderr output and exit codes.

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/unlink | single file removal, error on missing file, error on directory (srd038-unlink R1, R2) |
| T2 | pkg/testutils | RunDiffTests, stdout comparison |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for regular file removal, symbolic link
removal, nonexistent path errors, directory errors, zero-argument errors,
and multi-argument errors, confirming full parity with gunlink.

<!-- field: traces -->
#### Traces

- [srd038-unlink](../software-requirements/srd038-unlink.md) [AC1](../software-requirements/srd038-unlink.md#ac1)
- [srd038-unlink](../software-requirements/srd038-unlink.md) [AC2](../software-requirements/srd038-unlink.md#ac2)
- [srd038-unlink](../software-requirements/srd038-unlink.md) [AC3](../software-requirements/srd038-unlink.md#ac3)
- [srd038-unlink](../software-requirements/srd038-unlink.md) [AC4](../software-requirements/srd038-unlink.md#ac4)
- [srd038-unlink](../software-requirements/srd038-unlink.md) [AC5](../software-requirements/srd038-unlink.md#ac5)
- [srd038-unlink](../software-requirements/srd038-unlink.md) [AC6](../software-requirements/srd038-unlink.md#ac6)

<!-- field: out_of_scope -->
## Out of scope

- Unlinking symbolic links to directories; the test covers regular files and plain directories only.
- Behavior when the file is open by another process (OS-dependent semantics).
