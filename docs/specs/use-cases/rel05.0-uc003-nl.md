---
id: rel05.0-uc003-nl
title: "Number lines of files via nl"
test_suite: test-rel05.0
---

<!-- field: summary -->
## Summary

The operator runs the Go nl binary on one or more files or stdin. The binary numbers
lines according to the active numbering style (body only by default), applying
configurable format, width, separator, and start/increment values. The differential
testing harness then runs both the Go binary and the Homebrew reference binary (gnl
from coreutils) with identical inputs and confirms that their outputs are identical
byte-for-byte.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd022-nl.yaml) and invokes do-work to produce
a passing differential test for cmd/nl.

<!-- field: flow -->
## Flow

- F1: The operator exercises nl in default mode, with style flags (-b a, -b t, -h a), and with format/width/separator/start/increment options (-n, -w, -s, -v, -i). Section delimiters change the active numbering style mid-stream.
- F2: The operator tests section delimiter handling (\\:\\:\\:, \\:\\:, \\:) to verify that delimiter lines are consumed and section-specific styles are applied.
- F3: The differential testing harness (pkg/testutils) executes both ./bin/nl and gnl with the same stdin, args, and environment. Requires F1 (binary must be built).

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/nl | section parsing, line numbering, format/width/separator options (srd022-nl R1, R2, R3, R4) |
| T2 | pkg/testutils | RunDiffTests, binary execution and byte-for-byte comparison |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for default mode, -b a, -n ln/rn/rz, -w, -s,
-v, -i, section delimiters with -h a, and multi-file input, confirming full
parity with gnl.

<!-- field: traces -->
#### Traces

- [srd022-nl](../software-requirements/srd022-nl.md) [AC1](../software-requirements/srd022-nl.md#ac1)
- [srd022-nl](../software-requirements/srd022-nl.md) [AC2](../software-requirements/srd022-nl.md#ac2)
- [srd022-nl](../software-requirements/srd022-nl.md) [AC3](../software-requirements/srd022-nl.md#ac3)
- [srd022-nl](../software-requirements/srd022-nl.md) [AC4](../software-requirements/srd022-nl.md#ac4)
- [srd022-nl](../software-requirements/srd022-nl.md) [AC5](../software-requirements/srd022-nl.md#ac5)
- [srd022-nl](../software-requirements/srd022-nl.md) [AC6](../software-requirements/srd022-nl.md#ac6)

<!-- field: out_of_scope -->
## Out of scope

- Regex numbering style (-b p RE) beyond basic pattern matching is not the primary test focus.
- Locale-aware regex collation is not tested; LC_ALL=C is used throughout.
