---
id: rel06.1-uc003-id
title: "Print user and group information via id"
test_suite: test-rel06.1
---

<!-- field: summary -->
## Summary

The operator invokes the Go id binary to display user and group identity. The
default output shows uid, gid, and supplementary groups in the standard format.
Flags select individual fields: -u for uid, -g for gid, -G for all group IDs, and
-n to print names instead of numbers. An optional username argument queries a named
user. The differential testing harness runs both the Go binary and the Homebrew
reference binary (gid from coreutils) with the same arguments and compares stdout
byte-for-byte.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd041-id.yaml) and invokes do-work to
produce a passing differential test for cmd/id.

<!-- field: flow -->
## Flow

- F1: The operator exercises id with no arguments (default uid/gid/groups line), -u, -g, -G selection flags, -n name modifier, -r real-ID modifier, named user lookup, and error cases (invalid user, conflicting flags). The selection flags (-u, -g, -G) change the output from the full identity line to a single field, and -n further modifies that field from numeric to name.
- F2: The differential testing harness (pkg/testutils) executes both ./bin/id and gid with the same arguments and environment. Requires F1 (binary must be built). The harness compares stdout byte-for-byte and exit codes.

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/id | default output, -u, -g, -G, -n, named user lookup (srd041-id R1, R2, R3) |
| T2 | pkg/testutils | RunDiffTests, stdout comparison |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for default output (uid/gid/groups), -u, -g,
-G, -un, -gn, -Gn, -r real-ID modifier, named user lookup, and invalid
user error, confirming full parity with gid.

<!-- field: traces -->
#### Traces

- [srd041-id](../software-requirements/srd041-id.md) [AC1](../software-requirements/srd041-id.md#ac1)
- [srd041-id](../software-requirements/srd041-id.md) [AC2](../software-requirements/srd041-id.md#ac2)
- [srd041-id](../software-requirements/srd041-id.md) [AC3](../software-requirements/srd041-id.md#ac3)
- [srd041-id](../software-requirements/srd041-id.md) [AC4](../software-requirements/srd041-id.md#ac4)
- [srd041-id](../software-requirements/srd041-id.md) [AC5](../software-requirements/srd041-id.md#ac5)
- [srd041-id](../software-requirements/srd041-id.md) [AC6](../software-requirements/srd041-id.md#ac6)

<!-- field: out_of_scope -->
## Out of scope

- SELinux context output (--context / -Z) is not tested.
- Real vs effective ID distinction (-r flag) is tested only if the test environment supports setuid scenarios.
