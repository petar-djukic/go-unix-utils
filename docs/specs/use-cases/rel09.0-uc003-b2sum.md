---
id: rel09.0-uc003-b2sum
title: "Compute and verify BLAKE2 digests via b2sum"
test_suite: test-rel09.0
---

<!-- field: summary -->
## Summary

The operator runs the Go b2sum binary on one or more files or stdin. The binary
computes BLAKE2b digests and prints them in GNU format, or verifies a checksum file.
The differential testing harness then runs both the Go binary and the Homebrew
reference binary (gb2sum from coreutils) with identical inputs and confirms that
their outputs are identical byte-for-byte.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd076-b2sum.yaml) and invokes do-work to
produce a passing differential test for cmd/b2sum.

<!-- field: flow -->
## Flow

- F1: The operator exercises b2sum in digest mode (file and stdin), check mode (--check), tag mode (--tag), and variable-length mode (--length=256).
- F2: The operator tests --check with both matching and mismatching digests to verify OK/FAILED output and correct exit codes.
- F3: The differential testing harness (pkg/testutils) executes both ./bin/b2sum and gb2sum with the same inputs and compares stdout byte-for-byte. Requires F1 (binary must be built).

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/b2sum | BLAKE2b digest computation, GNU format output, check mode, binary/tag/length flags (srd076-b2sum R1, R2, R3, R4) |
| T2 | pkg/testutils | RunDiffTests, binary execution and byte-for-byte comparison |
| T3 | pkg/sys | InstallSIGPIPEHandler for graceful SIGPIPE handling |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for file digest, stdin digest, --check valid,
--check mismatch, --tag BSD format, and --length=256 variable-length mode,
confirming full parity with gb2sum.

<!-- field: traces -->
#### Traces

- [srd076-b2sum](../software-requirements/srd076-b2sum.md) [AC1](../software-requirements/srd076-b2sum.md#ac1)
- [srd076-b2sum](../software-requirements/srd076-b2sum.md) [AC2](../software-requirements/srd076-b2sum.md#ac2)
- [srd076-b2sum](../software-requirements/srd076-b2sum.md) [AC3](../software-requirements/srd076-b2sum.md#ac3)
- [srd076-b2sum](../software-requirements/srd076-b2sum.md) [AC4](../software-requirements/srd076-b2sum.md#ac4)
- [srd076-b2sum](../software-requirements/srd076-b2sum.md) [AC5](../software-requirements/srd076-b2sum.md#ac5)
- [srd076-b2sum](../software-requirements/srd076-b2sum.md) [AC6](../software-requirements/srd076-b2sum.md#ac6)

<!-- field: out_of_scope -->
## Out of scope

- BLAKE2s algorithm is not implemented.
- Keyed hashing and BLAKE2 MAC mode are not implemented.
