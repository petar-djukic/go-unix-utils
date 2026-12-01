---
id: rel02.0-uc003-yes
title: "Repeatedly output a string via yes"
test_suite: test-rel02.0
---

<!-- field: summary -->
## Summary

The operator pipes the Go yes binary into a consumer (e.g., head) to generate repeated
lines of output. The differential testing harness runs both the Go binary and the
Homebrew reference binary (gyes from coreutils) piped through "head -n N" with the same
arguments, then compares the captured stdout byte-for-byte.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd012-yes.yaml) and invokes do-work to produce
a passing differential test for cmd/yes.

<!-- field: flow -->
## Flow

- F1: The operator runs "./bin/yes | head -n 5". yes outputs "y\n" repeatedly until head closes the pipe, sending SIGPIPE. The binary must handle SIGPIPE gracefully via pkg/sys.InstallSIGPIPEHandler.
- F2: The operator tests argument joining and "--" separator. yes joins all arguments with spaces; arguments after "--" are treated as literals.
- F3: The differential testing harness (pkg/testutils) executes both ./bin/yes and gyes piped through head with the same arguments. Requires F1 (binary must be built). Output is captured after head truncates the infinite stream.

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/yes | repeated output, argument joining, SIGPIPE handling (srd012-yes R1, R2, R3) |
| T2 | pkg/testutils | RunDiffTests, stdout comparison |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for default, single-arg, multi-arg, and "--"
separator cases, confirming output and SIGPIPE handling match gyes.

<!-- field: traces -->
#### Traces

- [srd012-yes](../software-requirements/srd012-yes.md) [AC1](../software-requirements/srd012-yes.md#ac1)
- [srd012-yes](../software-requirements/srd012-yes.md) [AC2](../software-requirements/srd012-yes.md#ac2)
- [srd012-yes](../software-requirements/srd012-yes.md) [AC3](../software-requirements/srd012-yes.md#ac3)
- [srd012-yes](../software-requirements/srd012-yes.md) [AC4](../software-requirements/srd012-yes.md#ac4)
- [srd012-yes](../software-requirements/srd012-yes.md) [AC5](../software-requirements/srd012-yes.md#ac5)

<!-- field: out_of_scope -->
## Out of scope

- Throughput benchmarking is not part of differential testing. Performance is verified manually by observing that yes saturates pipe throughput.
- Empty string argument ("yes ''") behavior is documented in the PRD but may diverge between GNU versions; test with caution.
