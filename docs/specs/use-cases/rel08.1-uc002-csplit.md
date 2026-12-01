---
id: rel08.1-uc002-csplit
title: "Split files at context boundaries via csplit"
test_suite: test-rel08.1
---

<!-- field: summary -->
## Summary

The operator invokes the Go csplit binary to split files at lines matching regular
expressions or at specified line numbers. The differential testing harness runs both the
Go binary and the Homebrew reference binary (gcsplit from coreutils) with the same
arguments and environment, then compares the output file contents and exit codes.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd068-csplit.yaml) and invokes do-work to produce
a passing differential test for cmd/csplit.

<!-- field: flow -->
## Flow

- F1: The operator exercises csplit with regex patterns (/REGEXP/), line number patterns, skip patterns (%REGEXP%), repeat counts ({N} and {*}), offset modifiers (+N/-N), -f custom prefix, -n digit width, -z elide empty files, stdin input, and error cases (no match, invalid regex).
- F2: The differential testing harness (pkg/testutils) executes both ./bin/csplit and gcsplit with the same arguments and environment. Requires F1 (binary must be built). Tests compare output file contents and exit codes under LC_ALL=C.

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/csplit | regex split, line number split, repeat counts, output control (srd068-csplit R1, R2, R3, R4) |
| T2 | pkg/testutils | RunDiffTests, output file and exit code comparison |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for regex splitting, line number splitting, skip
patterns, repeat counts, offset modifiers, custom prefix and digit width, elide
empty files, stdin input, and error cases, confirming output and exit code parity
with gcsplit.

<!-- field: traces -->
#### Traces

- [srd068-csplit](../software-requirements/srd068-csplit.md) [AC1](../software-requirements/srd068-csplit.md#ac1)
- [srd068-csplit](../software-requirements/srd068-csplit.md) [AC2](../software-requirements/srd068-csplit.md#ac2)
- [srd068-csplit](../software-requirements/srd068-csplit.md) [AC3](../software-requirements/srd068-csplit.md#ac3)
- [srd068-csplit](../software-requirements/srd068-csplit.md) [AC4](../software-requirements/srd068-csplit.md#ac4)
- [srd068-csplit](../software-requirements/srd068-csplit.md) [AC5](../software-requirements/srd068-csplit.md#ac5)

<!-- field: out_of_scope -->
## Out of scope

- --suppress-matched advanced behavior is excluded per the PRD.
- --keep-files on error is excluded per the PRD.
