---
id: rel09.0-uc004-cksum
title: "Compute CRC checksums and byte counts via cksum"
test_suite: test-rel09.0
---

<!-- field: summary -->
## Summary

The operator runs the Go cksum binary on one or more files or stdin. The binary
computes CRC-32 checksums (POSIX default) or alternate digest algorithms via
--algorithm. The differential testing harness then runs both the Go binary and the
Homebrew reference binary (gcksum from coreutils) with identical inputs and confirms
that their outputs are identical byte-for-byte.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd077-cksum.yaml) and invokes do-work to
produce a passing differential test for cmd/cksum.

<!-- field: flow -->
## Flow

- F1: The operator exercises cksum in default CRC mode (file and stdin), and with --algorithm=sha256 to verify tagged hash output.
- F2: The operator tests --untagged and --raw output format options with non-CRC algorithms.
- F3: The differential testing harness (pkg/testutils) executes both ./bin/cksum and gcksum with the same inputs and compares stdout byte-for-byte. Requires F1 (binary must be built).

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/cksum | CRC-32 checksum, algorithm selection, output format control (srd077-cksum R1, R2, R3) |
| T2 | pkg/testutils | RunDiffTests, binary execution and byte-for-byte comparison |
| T3 | pkg/sys | InstallSIGPIPEHandler for graceful SIGPIPE handling |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for default CRC mode, --algorithm=sha256 tagged
output, --untagged format, stdin input, multi-file input, and error cases,
confirming full parity with gcksum.

<!-- field: traces -->
#### Traces

- [srd077-cksum](../software-requirements/srd077-cksum.md) [AC1](../software-requirements/srd077-cksum.md#ac1)
- [srd077-cksum](../software-requirements/srd077-cksum.md) [AC2](../software-requirements/srd077-cksum.md#ac2)
- [srd077-cksum](../software-requirements/srd077-cksum.md) [AC3](../software-requirements/srd077-cksum.md#ac3)
- [srd077-cksum](../software-requirements/srd077-cksum.md) [AC4](../software-requirements/srd077-cksum.md#ac4)

<!-- field: out_of_scope -->
## Out of scope

- --check mode for CRC verification is not implemented.
- --base64 encoding is not implemented.
