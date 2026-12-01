---
id: rel00.0-uc007-encutil
title: "Shared encoding and decoding pipeline via encutil"
test_suite: test-rel00.0
---

<!-- field: summary -->
## Summary

The pkg/encutil library provides shared logic for encoding and decoding data with
configurable encoding schemes, line wrapping, and garbage tolerance. The base32,
base64, and basenc cmd/ utilities import this package instead of reimplementing the
encode/decode/wrap pipeline.

<!-- field: actor -->
## Actor

Stitch Agent

<!-- field: trigger -->
## Trigger

The stitch agent implements an encoding utility PRD and needs the shared encode/decode
pipeline.

<!-- field: flow -->
## Flow

- F1: The stitch agent reads the encutil PRD and implements the shared library with Encode, Decode, and OpenInput functions.
- F2: The stitch agent writes unit tests for encoding with wrap control, decoding with garbage tolerance, and file input handling.

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | pkg/encutil | encoding/decoding pipeline, wrap control, garbage handling (srd088-encutil R1, R2, R3) |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

Unit tests pass for Encode with wrap control, Decode with garbage tolerance,
and OpenInput with stdin fallback.

<!-- field: traces -->
#### Traces

- [srd088-encutil](../software-requirements/srd088-encutil.md) [AC1](../software-requirements/srd088-encutil.md#ac1)
- [srd088-encutil](../software-requirements/srd088-encutil.md) [AC2](../software-requirements/srd088-encutil.md#ac2)
- [srd088-encutil](../software-requirements/srd088-encutil.md) [AC3](../software-requirements/srd088-encutil.md#ac3)
- [srd088-encutil](../software-requirements/srd088-encutil.md) [AC4](../software-requirements/srd088-encutil.md#ac4)
- [srd088-encutil](../software-requirements/srd088-encutil.md) [AC5](../software-requirements/srd088-encutil.md#ac5)
- [srd088-encutil](../software-requirements/srd088-encutil.md) [AC6](../software-requirements/srd088-encutil.md#ac6)

<!-- field: out_of_scope -->
## Out of scope

- Specific encoding scheme implementations (provided by Go standard library).
- SIGPIPE handling (each cmd/ utility handles independently).
