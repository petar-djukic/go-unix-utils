---
id: rel06.1-uc005-groups
title: "Print group memberships via groups"
test_suite: test-rel06.1
---

<!-- field: summary -->
## Summary

The operator invokes the Go groups binary to print group memberships. With no
arguments it prints the groups of the current user. With a username argument it
prints the groups of the named user. The differential testing harness runs both
the Go binary and the Homebrew reference binary (ggroups from coreutils) with the
same arguments and compares stdout byte-for-byte.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd043-groups.yaml) and invokes do-work to
produce a passing differential test for cmd/groups.

<!-- field: flow -->
## Flow

- F1: The operator exercises groups with no arguments (current user), single named user, multiple named users, and nonexistent user error. Named-user mode changes the output format to include a "user :" prefix on each line.
- F2: The differential testing harness (pkg/testutils) executes both ./bin/groups and ggroups with the same arguments and environment. Requires F1 (binary must be built). The harness compares stdout byte-for-byte and exit codes.

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/groups | current user groups, named user groups (srd043-groups R1, R2) |
| T2 | pkg/testutils | RunDiffTests, stdout comparison |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for current-user groups, single named user,
multiple named users, nonexistent user error, and mixed valid/invalid
users, confirming full parity with ggroups.

<!-- field: traces -->
#### Traces

- [srd043-groups](../software-requirements/srd043-groups.md) [AC1](../software-requirements/srd043-groups.md#ac1)
- [srd043-groups](../software-requirements/srd043-groups.md) [AC2](../software-requirements/srd043-groups.md#ac2)
- [srd043-groups](../software-requirements/srd043-groups.md) [AC3](../software-requirements/srd043-groups.md#ac3)
- [srd043-groups](../software-requirements/srd043-groups.md) [AC4](../software-requirements/srd043-groups.md#ac4)
- [srd043-groups](../software-requirements/srd043-groups.md) [AC5](../software-requirements/srd043-groups.md#ac5)
- [srd043-groups](../software-requirements/srd043-groups.md) [AC6](../software-requirements/srd043-groups.md#ac6)

<!-- field: out_of_scope -->
## Out of scope

- Multiple username arguments on a single invocation are tested only if ggroups supports them.
- The exact format of the "user : group1 group2" prefix varies across platforms; the test compares against ggroups output, not a hardcoded format.
