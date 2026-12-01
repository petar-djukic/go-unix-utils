---
id: rel09.1-uc002-base64
title: "Encode and decode Base64 data via base64"
test_suite: test-rel09.1
---

<!-- field: summary -->
## Summary

The operator runs the Go base64 binary to encode or decode Base64 data. The
differential testing harness runs both the Go binary and the Homebrew reference
binary (gbase64 from coreutils) with identical inputs and confirms that their
outputs are identical byte-for-byte.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd080-base64.yaml) and invokes do-work to
produce a passing differential test for cmd/base64.

<!-- field: flow -->
## Flow

- F1: The operator exercises base64 in encode mode (stdin and file), decode mode (-d), and with custom wrap width (-w).
- F2: The operator tests decode with invalid input and --ignore-garbage to verify error handling and garbage tolerance.
- F3: The differential testing harness (pkg/testutils) executes both ./bin/base64 and gbase64 with the same inputs and compares stdout byte-for-byte.

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/base64 | Base64 encoding/decoding, wrap control, garbage handling (srd080-base64 R1, R2, R3) |
| T2 | pkg/testutils | RunDiffTests, binary execution and byte-for-byte comparison |
| T3 | pkg/sys | InstallSIGPIPEHandler for graceful SIGPIPE handling |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for encode, decode, wrap control, ignore-garbage,
and error cases, confirming full parity with gbase64.

<!-- field: traces -->
#### Traces

- [srd080-base64](../software-requirements/srd080-base64.md) [AC1](../software-requirements/srd080-base64.md#ac1)
- [srd080-base64](../software-requirements/srd080-base64.md) [AC2](../software-requirements/srd080-base64.md#ac2)
- [srd080-base64](../software-requirements/srd080-base64.md) [AC3](../software-requirements/srd080-base64.md#ac3)
- [srd080-base64](../software-requirements/srd080-base64.md) [AC4](../software-requirements/srd080-base64.md#ac4)

<!-- field: out_of_scope -->
## Out of scope

- Base64URL (URL-safe alphabet) is not implemented; use basenc for that.
