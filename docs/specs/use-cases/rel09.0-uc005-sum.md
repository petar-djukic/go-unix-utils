---
id: rel09.0-uc005-sum
title: "Compute checksums and block counts via sum"
test_suite: test-rel09.0
---

<!-- field: summary -->
## Summary

The operator runs the Go sum binary on one or more files or stdin. The binary computes
BSD or System V checksums and prints the checksum and block count. The differential
testing harness then runs both the Go binary and the Homebrew reference binary (gsum
from coreutils) with identical inputs and confirms that their outputs are identical
byte-for-byte.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd078-sum.yaml) and invokes do-work to
produce a passing differential test for cmd/sum.

<!-- field: flow -->
## Flow

- F1: The operator exercises sum in default BSD mode (file and stdin) and System V mode (-s).
- F2: The operator tests multi-file input and error cases (missing files) to verify correct output and exit codes.
- F3: The differential testing harness (pkg/testutils) executes both ./bin/sum and gsum with the same inputs and compares stdout byte-for-byte. Requires F1 (binary must be built).

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/sum | BSD and System V checksum algorithms, block count output (srd078-sum R1, R2, R3) |
| T2 | pkg/testutils | RunDiffTests, binary execution and byte-for-byte comparison |
| T3 | pkg/sys | InstallSIGPIPEHandler for graceful SIGPIPE handling |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for BSD mode, System V mode (-s), stdin input,
multi-file input, and error cases, confirming full parity with gsum.

<!-- field: traces -->
#### Traces

- [srd078-sum](../software-requirements/srd078-sum.md) [AC1](../software-requirements/srd078-sum.md#ac1)
- [srd078-sum](../software-requirements/srd078-sum.md) [AC2](../software-requirements/srd078-sum.md#ac2)
- [srd078-sum](../software-requirements/srd078-sum.md) [AC3](../software-requirements/srd078-sum.md#ac3)
- [srd078-sum](../software-requirements/srd078-sum.md) [AC4](../software-requirements/srd078-sum.md#ac4)

<!-- field: out_of_scope -->
## Out of scope

- Modern hash algorithms are not implemented; use sha256sum or cksum for that.
