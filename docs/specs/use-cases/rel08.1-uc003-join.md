---
id: rel08.1-uc003-join
title: "Join lines of two files on a common field via join"
test_suite: test-rel08.1
---

<!-- field: summary -->
## Summary

The operator invokes the Go join binary to perform relational joins on two sorted files.
The differential testing harness runs both the Go binary and the Homebrew reference binary
(gjoin from coreutils) with the same arguments and environment, then compares stdout and
exit codes. All tests use LC_ALL=C for deterministic collation.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd069-join.yaml) and invokes do-work to produce
a passing differential test for cmd/join.

<!-- field: flow -->
## Flow

- F1: The operator exercises join with default first-field join, -1/-2 field selection, -j combined field, -t custom separator, -o output format, -a unpairable lines, -v unpairable only, -e empty replacement, --header, stdin as one input, and error cases (missing file, invalid field number).
- F2: The differential testing harness (pkg/testutils) executes both ./bin/join and gjoin with the same arguments and environment. Requires F1 (binary must be built). Tests compare stdout and exit codes under LC_ALL=C.

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/join | field join, separators, unpairable lines, header mode (srd069-join R1, R2, R3, R4) |
| T2 | pkg/testutils | RunDiffTests, stdout and exit code comparison |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for default join, field selection, custom separators,
output format, unpairable lines, empty replacement, header mode, stdin input, and
error cases, confirming output and exit code parity with gjoin.

<!-- field: traces -->
#### Traces

- [srd069-join](../software-requirements/srd069-join.md) [AC1](../software-requirements/srd069-join.md#ac1)
- [srd069-join](../software-requirements/srd069-join.md) [AC2](../software-requirements/srd069-join.md#ac2)
- [srd069-join](../software-requirements/srd069-join.md) [AC3](../software-requirements/srd069-join.md#ac3)
- [srd069-join](../software-requirements/srd069-join.md) [AC4](../software-requirements/srd069-join.md#ac4)
- [srd069-join](../software-requirements/srd069-join.md) [AC5](../software-requirements/srd069-join.md#ac5)

<!-- field: out_of_scope -->
## Out of scope

- Locale-aware collation beyond LC_ALL=C is excluded per the PRD.
- --nocheck-order is excluded per the PRD.
