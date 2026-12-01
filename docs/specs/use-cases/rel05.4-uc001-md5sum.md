---
id: rel05.4-uc001-md5sum
title: "Compute and verify MD5 digests via md5sum"
test_suite: test-rel05.4
---

<!-- field: summary -->
## Summary

The operator runs the Go md5sum binary on one or more files or stdin. The binary
computes MD5 digests and prints them in GNU format, or verifies a checksum file.
The differential testing harness then runs both the Go binary and the Homebrew
reference binary (gmd5sum from coreutils) with identical inputs and confirms that
their outputs are identical byte-for-byte.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd030-md5sum.yaml) and invokes do-work to produce
a passing differential test for cmd/md5sum.

<!-- field: flow -->
## Flow

- F1: The operator exercises md5sum in digest mode (file and stdin), check mode (--check), and tag mode (--tag). --check changes the processing model from digest computation to verification against stored hashes.
- F2: The operator tests --check with both matching and mismatching digests to verify OK/FAILED output and correct exit codes.
- F3: The differential testing harness (pkg/testutils) executes both ./bin/md5sum and gmd5sum with the same inputs and compares stdout byte-for-byte. Requires F1 (binary must be built).

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/md5sum | digest computation, GNU format output, check mode, binary/tag flags (srd030-md5sum R1, R2, R3) |
| T2 | pkg/testutils | RunDiffTests, binary execution and byte-for-byte comparison |
| T3 | pkg/sys | InstallSIGPIPEHandler for graceful SIGPIPE handling |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for file digest, stdin digest, --check valid,
--check mismatch, and --tag BSD format, confirming full parity with gmd5sum.

<!-- field: traces -->
#### Traces

- [srd030-md5sum](../software-requirements/srd030-md5sum.md) [AC1](../software-requirements/srd030-md5sum.md#ac1)
- [srd030-md5sum](../software-requirements/srd030-md5sum.md) [AC2](../software-requirements/srd030-md5sum.md#ac2)
- [srd030-md5sum](../software-requirements/srd030-md5sum.md) [AC3](../software-requirements/srd030-md5sum.md#ac3)
- [srd030-md5sum](../software-requirements/srd030-md5sum.md) [AC4](../software-requirements/srd030-md5sum.md#ac4)
- [srd030-md5sum](../software-requirements/srd030-md5sum.md) [AC5](../software-requirements/srd030-md5sum.md#ac5)
- [srd030-md5sum](../software-requirements/srd030-md5sum.md) [AC6](../software-requirements/srd030-md5sum.md#ac6)

<!-- field: out_of_scope -->
## Out of scope

- HMAC-MD5 variants are not tested.
- md5sum is not used for security; only format compatibility is verified.
