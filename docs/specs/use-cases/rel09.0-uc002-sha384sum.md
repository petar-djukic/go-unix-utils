---
id: rel09.0-uc002-sha384sum
title: "Compute and verify SHA-384 digests via sha384sum"
test_suite: test-rel09.0
---

<!-- field: summary -->
## Summary

The operator runs the Go sha384sum binary on one or more files or stdin. The binary
computes SHA-384 digests and prints them in GNU format, or verifies a checksum file.
The differential testing harness then runs both the Go binary and the Homebrew
reference binary (gsha384sum from coreutils) with identical inputs and confirms that
their outputs are identical byte-for-byte.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd075-sha384sum.yaml) and invokes do-work to
produce a passing differential test for cmd/sha384sum.

<!-- field: flow -->
## Flow

- F1: The operator exercises sha384sum in digest mode (file and stdin), check mode (--check), and tag mode (--tag). --check changes the processing model from digest computation to verification against stored hashes.
- F2: The operator tests --check with both matching and mismatching digests to verify OK/FAILED output and correct exit codes.
- F3: The differential testing harness (pkg/testutils) executes both ./bin/sha384sum and gsha384sum with the same inputs and compares stdout byte-for-byte. Requires F1 (binary must be built).

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/sha384sum | SHA-384 digest computation, GNU format output, check mode, binary/tag flags (srd075-sha384sum R1, R2, R3, R4) |
| T2 | pkg/testutils | RunDiffTests, binary execution and byte-for-byte comparison |
| T3 | pkg/sys | InstallSIGPIPEHandler for graceful SIGPIPE handling |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for file digest, stdin digest, --check valid,
--check mismatch, and --tag BSD format, confirming full parity with gsha384sum.

<!-- field: traces -->
#### Traces

- [srd075-sha384sum](../software-requirements/srd075-sha384sum.md) [AC1](../software-requirements/srd075-sha384sum.md#ac1)
- [srd075-sha384sum](../software-requirements/srd075-sha384sum.md) [AC2](../software-requirements/srd075-sha384sum.md#ac2)
- [srd075-sha384sum](../software-requirements/srd075-sha384sum.md) [AC3](../software-requirements/srd075-sha384sum.md#ac3)
- [srd075-sha384sum](../software-requirements/srd075-sha384sum.md) [AC4](../software-requirements/srd075-sha384sum.md#ac4)
- [srd075-sha384sum](../software-requirements/srd075-sha384sum.md) [AC5](../software-requirements/srd075-sha384sum.md#ac5)

<!-- field: out_of_scope -->
## Out of scope

- SHA-512 digests are not implemented by this utility.
