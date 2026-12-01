---
id: rel09.1-uc003-basenc
title: "Encode and decode with multiple alphabets via basenc"
test_suite: test-rel09.1
---

<!-- field: summary -->
## Summary

The operator runs the Go basenc binary to encode or decode data using a selectable
encoding scheme (Base64, Base64URL, Base32, Base32hex, Base16, Z85). The differential
testing harness runs both the Go binary and the Homebrew reference binary (gbasenc
from coreutils) with identical inputs and confirms that their outputs are identical
byte-for-byte.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd081-basenc.yaml) and invokes do-work to
produce a passing differential test for cmd/basenc.

<!-- field: flow -->
## Flow

- F1: The operator exercises basenc with each encoding scheme (--base64, --base64url, --base32, --base32hex, --base16, --z85) in encode and decode modes.
- F2: The operator tests error cases: no encoding specified, invalid decode input, wrong input length for Z85.
- F3: The differential testing harness (pkg/testutils) executes both ./bin/basenc and gbasenc with the same inputs and compares stdout byte-for-byte.

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/basenc | multi-alphabet encoding/decoding, wrap control, garbage handling (srd081-basenc R1, R2, R3) |
| T2 | pkg/testutils | RunDiffTests, binary execution and byte-for-byte comparison |
| T3 | pkg/sys | InstallSIGPIPEHandler for graceful SIGPIPE handling |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for all encoding schemes (base64, base64url,
base32, base32hex, base16, z85) in encode and decode modes, confirming full
parity with gbasenc.

<!-- field: traces -->
#### Traces

- [srd081-basenc](../software-requirements/srd081-basenc.md) [AC1](../software-requirements/srd081-basenc.md#ac1)
- [srd081-basenc](../software-requirements/srd081-basenc.md) [AC2](../software-requirements/srd081-basenc.md#ac2)
- [srd081-basenc](../software-requirements/srd081-basenc.md) [AC3](../software-requirements/srd081-basenc.md#ac3)
- [srd081-basenc](../software-requirements/srd081-basenc.md) [AC4](../software-requirements/srd081-basenc.md#ac4)
- [srd081-basenc](../software-requirements/srd081-basenc.md) [AC5](../software-requirements/srd081-basenc.md#ac5)

<!-- field: out_of_scope -->
## Out of scope

- Base2 (binary) encoding is not implemented.
- Custom alphabet specification is not supported.
