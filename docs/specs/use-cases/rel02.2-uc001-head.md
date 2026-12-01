---
id: rel02.2-uc001-head
title: "Print the first lines or bytes of files via head"
test_suite: test-rel-02.2
---

<!-- field: summary -->
## Summary

The operator invokes the Go head binary to extract the beginning of files or pipeline
output. The differential testing harness runs both the Go binary and the Homebrew
reference binary (ghead from coreutils) with the same arguments, stdin, and environment,
then compares stdout byte-for-byte.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd018-head.yaml) and invokes do-work to
produce a passing differential test for cmd/head.

<!-- field: flow -->
## Flow

- F1: The operator exercises head in line-count (-n), byte-count (-c), and negative-count modes. Negative counts require buffering all input before output, changing the internal processing model.
- F2: The operator tests multi-file mode with automatic headers ("==> FILENAME <==") and header control (-q, -v). Multi-file mode changes the output format.
- F3: The differential testing harness (pkg/testutils) executes both ./bin/head and ghead with the same arguments and stdin. Requires F1 (binary must be built).

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/head | line-count, byte-count, negative counts, multi-file headers, quiet/verbose (srd018-head R1, R2, R3, R4) |
| T2 | pkg/testutils | RunDiffTests, stdout comparison |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for default, -n, -c, negative counts, multi-file,
-q, -v, stdin, and error cases, confirming full parity with ghead.

<!-- field: traces -->
#### Traces

- AC1
- AC2
- AC3
- AC4
- AC5
- AC6
- AC7

<!-- sc: S2 -->
### S2

Negative line count ("head -n -5") correctly buffers all input and excludes the
last N lines, matching ghead. This validates the distinct processing model
required for negative counts versus the streaming approach for positive counts.

<!-- field: traces -->
#### Traces

- AC3

<!-- field: out_of_scope -->
## Out of scope

- Zero-terminated line mode (-z) is excluded per the PRD.
- Decimal multiplier suffixes (kB, MB, GB) are excluded per the PRD.
