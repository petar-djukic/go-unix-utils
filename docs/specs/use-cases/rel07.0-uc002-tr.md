---
id: rel07.0-uc002-tr
title: "Translate or delete characters via tr"
test_suite: test-rel-07.0
---

<!-- field: summary -->
## Summary

The operator invokes the Go tr binary to translate, delete, or squeeze characters
from stdin. The differential testing harness runs both the Go binary and the Homebrew
reference binary (gtr from coreutils) with the same arguments, stdin, and environment,
then compares stdout byte-for-byte.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd054-tr.yaml) and invokes do-work to
produce a passing differential test for cmd/tr.

<!-- field: flow -->
## Flow

- F1: The operator exercises tr with basic character translation (SET1 to SET2), -d delete mode, -s squeeze mode, -c complement mode, -ds combined delete-and-squeeze, character ranges, POSIX character classes, case conversion ([:lower:] to [:upper:]), octal escapes, and error cases. The -d flag changes the processing model from translate to delete, removing characters in SET1 rather than mapping them.
- F2: The differential testing harness (pkg/testutils) executes both ./bin/tr and gtr with the same arguments, stdin, and environment. Requires F1 (binary must be built). The harness compares stdout byte-for-byte and exit codes.

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/tr | character translation, deletion, squeezing, complement, character classes, ranges, escapes (srd054-tr R1, R2, R3, R4) |
| T2 | pkg/testutils | RunDiffTests, stdout comparison |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for basic translation, -d delete, -s squeeze,
-c complement, -ds combined, character ranges, POSIX character classes,
case conversion, octal escapes, and error cases, confirming full parity
with gtr.

<!-- field: traces -->
#### Traces

- AC1
- AC2
- AC3
- AC4
- AC5
- AC6
- AC7

<!-- field: out_of_scope -->
## Out of scope

- Multibyte character support is excluded per the PRD.
