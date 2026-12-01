---
id: rel00.0-uc004-testutils
title: "Execute differential tests and compare binary outputs via pkg/testutils"
test_suite: test-rel00.0
---

<!-- field: summary -->
## Summary

The operator verifies that pkg/testutils correctly executes Go and reference binaries
with identical inputs, compares their outputs, and reports divergence. The test exercises
each harness capability in isolation: RunDiffTests runs named subtests and compares
stdout, stderr, and exit code byte-for-byte; normalization hooks strip non-deterministic
fields before comparison; ComposeNormalizers chains multiple hooks; file-state comparison
validates output files for utilities like sponge; and the timeout mechanism prevents
hanging test runs.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD revision (srd001-testutils.yaml) and wants to verify
that pkg/testutils satisfies its requirements via unit tests.

<!-- field: flow -->
## Flow

- F1: The operator runs go test ./pkg/testutils/... which executes the unit tests for pkg/testutils. The harness tests itself using mock binaries that produce known stdout, stderr, and exit codes.
- F2: The core execution tests verify RunDiffTests with matching and divergent mock binaries. The matching test confirms silent pass; the divergent test confirms failure reporting includes args, stdin, both outputs, and both exit codes.
- F3: The normalization tests verify TimestampNormalizer and ComposeNormalizers. These depend on RunDiffTests (F2) being correct, since normalization is applied within the comparison pipeline.
- F4: The file-state comparison test verifies ExpectedFiles. This depends on RunDiffTests (F2) for execution and extends it with post-execution file content checks.
- F5: The timeout and environment tests verify edge cases: timeout prevents hangs, LC_ALL=C default is applied. Both depend on RunDiffTests (F2) for execution.

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | pkg/testutils | DiffTest, NormalizeFunc (srd001-testutils R1) |
| T2 | pkg/testutils | RunDiffTests, WorkDir, LC_ALL default (srd001-testutils R2) |
| T3 | pkg/testutils | comparison and divergence reporting (srd001-testutils R3) |
| T4 | pkg/testutils | TimestampNormalizer, ComposeNormalizers (srd001-testutils R4) |
| T5 | pkg/testutils | ExpectedFiles file-state comparison (srd001-testutils R5) |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

go test ./pkg/testutils/... passes, validating execution, comparison, normalization,
file-state checking, timeout, and environment defaults in a single test run.

<!-- field: traces -->
#### Traces

- [srd001-testutils](../software-requirements/srd001-testutils.md) [AC1](../software-requirements/srd001-testutils.md#ac1)
- [srd001-testutils](../software-requirements/srd001-testutils.md) [AC2](../software-requirements/srd001-testutils.md#ac2)
- [srd001-testutils](../software-requirements/srd001-testutils.md) [AC3](../software-requirements/srd001-testutils.md#ac3)
- [srd001-testutils](../software-requirements/srd001-testutils.md) [AC4](../software-requirements/srd001-testutils.md#ac4)
- [srd001-testutils](../software-requirements/srd001-testutils.md) [AC5](../software-requirements/srd001-testutils.md#ac5)
- [srd001-testutils](../software-requirements/srd001-testutils.md) [AC6](../software-requirements/srd001-testutils.md#ac6)
- [srd001-testutils](../software-requirements/srd001-testutils.md) [AC7](../software-requirements/srd001-testutils.md#ac7)
- [srd001-testutils](../software-requirements/srd001-testutils.md) [AC8](../software-requirements/srd001-testutils.md#ac8)
- [srd001-testutils](../software-requirements/srd001-testutils.md) [AC9](../software-requirements/srd001-testutils.md#ac9)

<!-- sc: S2 -->
### S2

RunDiffTests with matching mock binaries produces no output, and with divergent mock
binaries reports args, stdin, both stdouts, both stderrs, and both exit codes. This
validates the complete comparison pipeline end-to-end.

<!-- field: traces -->
#### Traces

- [srd001-testutils](../software-requirements/srd001-testutils.md) [AC1](../software-requirements/srd001-testutils.md#ac1)
- [srd001-testutils](../software-requirements/srd001-testutils.md) [AC2](../software-requirements/srd001-testutils.md#ac2)

<!-- sc: S3 -->
### S3

TimestampNormalizer composed with a custom normalizer via ComposeNormalizers produces
correct results when applied within RunDiffTests, confirming the normalization hook
integrates with the comparison pipeline.

<!-- field: traces -->
#### Traces

- [srd001-testutils](../software-requirements/srd001-testutils.md) [AC3](../software-requirements/srd001-testutils.md#ac3)
- [srd001-testutils](../software-requirements/srd001-testutils.md) [AC7](../software-requirements/srd001-testutils.md#ac7)

<!-- field: out_of_scope -->
## Out of scope

- Utility-specific normalizers (LsNormalizer, LsExtendedNormalizer) are defined in their respective cmd/ packages, not in pkg/testutils.
- Binary compilation and installation are handled by magefiles, not pkg/testutils.
- Retry logic and filesystem mocking are explicitly excluded by the PRD.
