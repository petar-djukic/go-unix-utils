---
id: rel05.0-uc002-tac
title: "Reverse lines of files via tac"
test_suite: test-rel05.0
---

<!-- field: summary -->
## Summary

The operator runs the Go tac binary on one or more files or stdin. The binary buffers
all input, splits it into records on the separator, and writes the records in reverse
order to stdout. The differential testing harness then runs both the Go binary and the
Homebrew reference binary (gtac from coreutils) with identical inputs and confirms that
their outputs are identical byte-for-byte.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd021-tac.yaml) and invokes do-work to produce
a passing differential test for cmd/tac.

<!-- field: flow -->
## Flow

- F1: The operator exercises tac in default mode, with custom separators (-s), and with before-separator mode (-b). tac buffers the entire input before producing output, so all modes require full-input reads.
- F2: The operator tests multi-file input and input without a trailing newline to verify per-file independent reversal and trailing-separator handling.
- F3: The differential testing harness (pkg/testutils) executes both ./bin/tac and gtac with the same stdin, args, and environment. Requires F1 (binary must be built).

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/tac | full-input buffering, record reversal, separator handling (srd021-tac R1, R2, R3) |
| T2 | pkg/testutils | RunDiffTests, binary execution and byte-for-byte comparison |
| T3 | pkg/sys | InstallSIGPIPEHandler for graceful SIGPIPE handling |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for default reversal, missing trailing newline,
-s with custom separator, -b before-separator mode, and multi-file input,
confirming full parity with gtac.

<!-- field: traces -->
#### Traces

- [srd021-tac](../software-requirements/srd021-tac.md) [AC1](../software-requirements/srd021-tac.md#ac1)
- [srd021-tac](../software-requirements/srd021-tac.md) [AC2](../software-requirements/srd021-tac.md#ac2)
- [srd021-tac](../software-requirements/srd021-tac.md) [AC3](../software-requirements/srd021-tac.md#ac3)
- [srd021-tac](../software-requirements/srd021-tac.md) [AC4](../software-requirements/srd021-tac.md#ac4)
- [srd021-tac](../software-requirements/srd021-tac.md) [AC5](../software-requirements/srd021-tac.md#ac5)
- [srd021-tac](../software-requirements/srd021-tac.md) [AC6](../software-requirements/srd021-tac.md#ac6)

<!-- field: out_of_scope -->
## Out of scope

- Files larger than available memory are not supported; tac buffers the full input.
- Regex separator testing (-r) is covered but not the primary use case.
