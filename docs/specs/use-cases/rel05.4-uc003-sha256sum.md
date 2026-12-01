---
id: rel05.4-uc003-sha256sum
title: "Compute and verify SHA-256 digests via sha256sum"
test_suite: test-rel05.4
---

<!-- field: summary -->
## Summary

The operator runs the Go sha256sum binary on one or more files or stdin. The binary
computes SHA-256 digests and prints them in GNU format, or verifies a checksum file.
The differential testing harness then runs both the Go binary and the Homebrew
reference binary (gsha256sum from coreutils) with identical inputs and confirms that
their outputs are identical byte-for-byte.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd032-sha256sum.yaml) and invokes do-work to
produce a passing differential test for cmd/sha256sum.

<!-- field: flow -->
## Flow

- F1: The operator exercises sha256sum in digest mode (file and stdin), check mode (--check), and tag mode (--tag). --check changes the processing model from digest computation to verification against stored hashes.
- F2: The operator tests --check with both matching and mismatching digests to verify OK/FAILED output and correct exit codes.
- F3: The differential testing harness (pkg/testutils) executes both ./bin/sha256sum and gsha256sum with the same inputs and compares stdout byte-for-byte. Requires F1 (binary must be built).

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/sha256sum | SHA-256 digest computation, GNU format output, check mode, binary/tag flags (srd032-sha256sum R1, R2, R3) |
| T2 | pkg/testutils | RunDiffTests, binary execution and byte-for-byte comparison |
| T3 | pkg/sys | InstallSIGPIPEHandler for graceful SIGPIPE handling |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for file digest, stdin digest, --check valid,
--check mismatch, and --tag BSD format, confirming full parity with gsha256sum.

<!-- field: traces -->
#### Traces

- [srd032-sha256sum](../software-requirements/srd032-sha256sum.md) [AC1](../software-requirements/srd032-sha256sum.md#ac1)
- [srd032-sha256sum](../software-requirements/srd032-sha256sum.md) [AC2](../software-requirements/srd032-sha256sum.md#ac2)
- [srd032-sha256sum](../software-requirements/srd032-sha256sum.md) [AC3](../software-requirements/srd032-sha256sum.md#ac3)
- [srd032-sha256sum](../software-requirements/srd032-sha256sum.md) [AC4](../software-requirements/srd032-sha256sum.md#ac4)
- [srd032-sha256sum](../software-requirements/srd032-sha256sum.md) [AC5](../software-requirements/srd032-sha256sum.md#ac5)

<!-- field: out_of_scope -->
## Out of scope

- SHA-224 and SHA-256/224 truncations are not implemented.
