---
id: rel08.0-uc005-shuf
title: "Shuffle lines randomly via shuf"
test_suite: test-rel08.0
---

<!-- field: summary -->
## Summary

The operator invokes the Go shuf binary to randomly permute input lines or generate
random samples. The differential testing harness runs both the Go binary and the Homebrew
reference binary (gshuf from coreutils) with the same arguments and compares structural
properties of the output (line count, value ranges, uniqueness) rather than exact bytes,
because shuf output is non-deterministic.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd064-shuf.yaml) and invokes do-work to produce
a passing differential test for cmd/shuf.

<!-- field: flow -->
## Flow

- F1: The operator exercises shuf with stdin line shuffle, file line shuffle, -i range mode, -n head count, -r repeat mode, -e echo mode, -z zero-terminated, empty input, and error cases (invalid range, -i with files).
- F2: The differential testing harness (pkg/testutils) executes both ./bin/shuf and gshuf with the same arguments. Requires F1 (binary must be built). The harness verifies structural properties: line count matches, values fall within expected range, no duplicates appear without -r.

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/shuf | line shuffle, range mode, head count, repeat, echo, zero-terminated (srd064-shuf R1, R2, R3, R4) |
| T2 | pkg/testutils | RunDiffTests, structural property comparison |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for stdin shuffle, file shuffle, -i range mode,
-n head count, -r repeat mode, -e echo mode, -z zero-terminated, empty input,
and error cases, confirming structural output parity with gshuf.

<!-- field: traces -->
#### Traces

- [srd064-shuf](../software-requirements/srd064-shuf.md) [AC1](../software-requirements/srd064-shuf.md#ac1)
- [srd064-shuf](../software-requirements/srd064-shuf.md) [AC2](../software-requirements/srd064-shuf.md#ac2)
- [srd064-shuf](../software-requirements/srd064-shuf.md) [AC3](../software-requirements/srd064-shuf.md#ac3)
- [srd064-shuf](../software-requirements/srd064-shuf.md) [AC4](../software-requirements/srd064-shuf.md#ac4)
- [srd064-shuf](../software-requirements/srd064-shuf.md) [AC5](../software-requirements/srd064-shuf.md#ac5)

<!-- field: out_of_scope -->
## Out of scope

- Exact byte-for-byte output comparison is not possible because shuf output is random.
- --random-source testing is excluded because it changes the output deterministically but depends on the random file content.
