---
id: rel07.0-uc001-sort
title: "Sort lines of text files via sort"
test_suite: test-rel07.0
---

<!-- field: summary -->
## Summary

The operator invokes the Go sort binary to order lines from files or pipeline input.
The differential testing harness runs both the Go binary and the Homebrew reference
binary (gsort from coreutils) with the same arguments, stdin, and environment, then
compares stdout byte-for-byte.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd053-sort.yaml) and invokes do-work to
produce a passing differential test for cmd/sort.

<!-- field: flow -->
## Flow

- F1: The operator exercises sort with default lexicographic ordering, -n numeric, -h human-numeric, -M month, -V version sort modes, -k key fields with -t delimiters, -r reverse, -u unique, -s stable, -c check mode, -o output file, -b ignore-leading-blanks, multi-file input, and stdin. Each sort mode (-n, -h, -M, -V) changes the comparison function applied to lines or key fields.
- F2: The differential testing harness (pkg/testutils) executes both ./bin/sort and gsort with the same arguments, stdin, and environment. Requires F1 (binary must be built). The harness compares stdout byte-for-byte and exit codes.

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/sort | lexicographic, numeric, human-numeric, month, version sort, key fields, delimiters, reverse, unique, stable, check mode (srd053-sort R1, R2, R3, R4) |
| T2 | pkg/testutils | RunDiffTests, stdout comparison |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for default lexicographic sort, -n numeric,
-h human-numeric, -M month, -V version sort, -k key fields with -t
delimiters, -r reverse, -u unique, -s stable, -c check mode, -b
ignore-leading-blanks, multi-file input, and stdin, confirming full parity
with gsort.

<!-- field: traces -->
#### Traces

- [srd053-sort](../software-requirements/srd053-sort.md) [AC1](../software-requirements/srd053-sort.md#ac1)
- [srd053-sort](../software-requirements/srd053-sort.md) [AC2](../software-requirements/srd053-sort.md#ac2)
- [srd053-sort](../software-requirements/srd053-sort.md) [AC3](../software-requirements/srd053-sort.md#ac3)
- [srd053-sort](../software-requirements/srd053-sort.md) [AC4](../software-requirements/srd053-sort.md#ac4)
- [srd053-sort](../software-requirements/srd053-sort.md) [AC5](../software-requirements/srd053-sort.md#ac5)
- [srd053-sort](../software-requirements/srd053-sort.md) [AC6](../software-requirements/srd053-sort.md#ac6)
- [srd053-sort](../software-requirements/srd053-sort.md) [AC7](../software-requirements/srd053-sort.md#ac7)

<!-- field: out_of_scope -->
## Out of scope

- Parallel sort (--parallel) is excluded per the PRD.
- Random sort (-R) is excluded per the PRD.
