---
id: rel09.1-uc001-base32
title: "Encode and decode Base32 data via base32"
test_suite: test-rel09.1
---

<!-- field: summary -->
## Summary

The operator runs the Go base32 binary to encode or decode Base32 data. The
differential testing harness runs both the Go binary and the Homebrew reference
binary (gbase32 from coreutils) with identical inputs and confirms that their
outputs are identical byte-for-byte.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd079-base32.yaml) and invokes do-work to
produce a passing differential test for cmd/base32.

<!-- field: flow -->
## Flow

- F1: The operator exercises base32 in encode mode (stdin and file), decode mode (-d), and with custom wrap width (-w).
- F2: The operator tests decode with invalid input and --ignore-garbage to verify error handling and garbage tolerance.
- F3: The differential testing harness (pkg/testutils) executes both ./bin/base32 and gbase32 with the same inputs and compares stdout byte-for-byte.

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/base32 | Base32 encoding/decoding, wrap control, garbage handling (srd079-base32 R1, R2, R3) |
| T2 | pkg/testutils | RunDiffTests, binary execution and byte-for-byte comparison |
| T3 | pkg/sys | InstallSIGPIPEHandler for graceful SIGPIPE handling |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for encode, decode, wrap control, ignore-garbage,
and error cases, confirming full parity with gbase32.

<!-- field: traces -->
#### Traces

- [srd079-base32](../software-requirements/srd079-base32.md) [AC1](../software-requirements/srd079-base32.md#ac1)
- [srd079-base32](../software-requirements/srd079-base32.md) [AC2](../software-requirements/srd079-base32.md#ac2)
- [srd079-base32](../software-requirements/srd079-base32.md) [AC3](../software-requirements/srd079-base32.md#ac3)
- [srd079-base32](../software-requirements/srd079-base32.md) [AC4](../software-requirements/srd079-base32.md#ac4)

<!-- field: out_of_scope -->
## Out of scope

- Base32hex (extended hex alphabet) is not implemented.
