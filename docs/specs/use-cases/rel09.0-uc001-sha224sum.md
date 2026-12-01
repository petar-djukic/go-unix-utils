---
id: rel09.0-uc001-sha224sum
title: "Compute and verify SHA-224 digests via sha224sum"
test_suite: test-rel09.0
---

<!-- field: summary -->
## Summary

The operator runs the Go sha224sum binary on one or more files or stdin. The binary
computes SHA-224 digests and prints them in GNU format, or verifies a checksum file.
The differential testing harness then runs both the Go binary and the Homebrew
reference binary (gsha224sum from coreutils) with identical inputs and confirms that
their outputs are identical byte-for-byte.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd074-sha224sum.yaml) and invokes do-work to
produce a passing differential test for cmd/sha224sum.

<!-- field: flow -->
## Flow

- F1: The operator exercises sha224sum in digest mode (file and stdin), check mode (--check), and tag mode (--tag). --check changes the processing model from digest computation to verification against stored hashes.
- F2: The operator tests --check with both matching and mismatching digests to verify OK/FAILED output and correct exit codes.
- F3: The differential testing harness (pkg/testutils) executes both ./bin/sha224sum and gsha224sum with the same inputs and compares stdout byte-for-byte. Requires F1 (binary must be built).

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/sha224sum | SHA-224 digest computation, GNU format output, check mode, binary/tag flags (srd074-sha224sum R1, R2, R3, R4) |
| T2 | pkg/testutils | RunDiffTests, binary execution and byte-for-byte comparison |
| T3 | pkg/sys | InstallSIGPIPEHandler for graceful SIGPIPE handling |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for file digest, stdin digest, --check valid,
--check mismatch, and --tag BSD format, confirming full parity with gsha224sum.

<!-- field: traces -->
#### Traces

- [srd074-sha224sum](../software-requirements/srd074-sha224sum.md) [AC1](../software-requirements/srd074-sha224sum.md#ac1)
- [srd074-sha224sum](../software-requirements/srd074-sha224sum.md) [AC2](../software-requirements/srd074-sha224sum.md#ac2)
- [srd074-sha224sum](../software-requirements/srd074-sha224sum.md) [AC3](../software-requirements/srd074-sha224sum.md#ac3)
- [srd074-sha224sum](../software-requirements/srd074-sha224sum.md) [AC4](../software-requirements/srd074-sha224sum.md#ac4)
- [srd074-sha224sum](../software-requirements/srd074-sha224sum.md) [AC5](../software-requirements/srd074-sha224sum.md#ac5)

<!-- field: out_of_scope -->
## Out of scope

- SHA-256 digests are not implemented by this utility.
