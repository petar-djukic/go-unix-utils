---
id: rel06.0-uc001-mkdir
title: "Create directories via mkdir"
test_suite: test-rel06.0
---

<!-- field: summary -->
## Summary

The operator invokes the Go mkdir binary to create one or more directories,
optionally creating intermediate parent directories with -p or setting
permissions with -m. The differential testing harness runs both the Go binary
and the Homebrew reference binary (gmkdir from coreutils) with the same
arguments and compares stdout, stderr, and exit codes.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd034-mkdir.yaml) and invokes do-work to
produce a passing differential test for cmd/mkdir.

<!-- field: flow -->
## Flow

- F1: The operator exercises mkdir with single directories, multiple directories, -p parent chains, -m permission modes, and -v verbose output. The -p flag changes the processing model from fail-on-existing to create-if-missing, which also affects how -m applies to intermediate vs final directories.
- F2: The differential testing harness (pkg/testutils) executes both ./bin/mkdir and gmkdir with the same arguments and environment. Requires F1 (binary must be built). The harness compares stdout, stderr, exit codes, and resulting filesystem state including permission bits.

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/mkdir | single directory creation, parent creation (-p), permission mode (-m) (srd034-mkdir R1, R2, R3) |
| T2 | pkg/testutils | RunDiffTests, stdout comparison |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for single directory creation, multiple
directories, -p parent chains, -m permission modes, -v verbose output,
already-existing directory errors, and missing-parent errors, confirming
full parity with gmkdir.

<!-- field: traces -->
#### Traces

- [srd034-mkdir](../software-requirements/srd034-mkdir.md) [AC1](../software-requirements/srd034-mkdir.md#ac1)
- [srd034-mkdir](../software-requirements/srd034-mkdir.md) [AC2](../software-requirements/srd034-mkdir.md#ac2)
- [srd034-mkdir](../software-requirements/srd034-mkdir.md) [AC3](../software-requirements/srd034-mkdir.md#ac3)
- [srd034-mkdir](../software-requirements/srd034-mkdir.md) [AC4](../software-requirements/srd034-mkdir.md#ac4)
- [srd034-mkdir](../software-requirements/srd034-mkdir.md) [AC5](../software-requirements/srd034-mkdir.md#ac5)
- [srd034-mkdir](../software-requirements/srd034-mkdir.md) [AC6](../software-requirements/srd034-mkdir.md#ac6)

<!-- field: out_of_scope -->
## Out of scope

- SELinux or ACL-based permission handling beyond POSIX mode bits.
- Behavior on filesystems that do not support standard POSIX permissions.
