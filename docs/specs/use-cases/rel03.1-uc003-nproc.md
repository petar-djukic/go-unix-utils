---
id: rel03.1-uc003-nproc
title: "Print available processor count via nproc"
test_suite: test-rel03.1
---

<!-- field: summary -->
## Summary

The operator invokes the Go nproc binary to print the number of available processing
units. nproc supports --all for installed count and --ignore=N to subtract cores. The
differential testing harness runs both the Go binary and the Homebrew reference binary
(gnproc from coreutils) with the same flags and compares stdout byte-for-byte.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd046-nproc.yaml) and invokes do-work to
produce a passing differential test for cmd/nproc.

<!-- field: flow -->
## Flow

- F1: Build cmd/nproc via mage build. Requires no prior steps.
- F2: Run ./bin/nproc with each flag combination (default, --all, --ignore=N). Requires F1 (binary must be built).
- F3: The differential testing harness (pkg/testutils) executes both ./bin/nproc and gnproc with identical flags and environment, comparing stdout byte-for-byte and exit codes. Requires F1 (binary must be built).

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/nproc | processor count output (srd046-nproc R1, R2) |
| T2 | pkg/testutils | RunDiffTests, stdout comparison |
| T3 | pkg/sys | InstallSIGPIPEHandler |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for all flag combinations (default, --all,
--ignore=N, --all --ignore=N, and error cases), confirming full parity
with gnproc.

<!-- field: traces -->
#### Traces

- [srd046-nproc](../software-requirements/srd046-nproc.md) [AC1](../software-requirements/srd046-nproc.md#ac1)
- [srd046-nproc](../software-requirements/srd046-nproc.md) [AC2](../software-requirements/srd046-nproc.md#ac2)
- [srd046-nproc](../software-requirements/srd046-nproc.md) [AC3](../software-requirements/srd046-nproc.md#ac3)

<!-- field: out_of_scope -->
## Out of scope

- CPU affinity and cgroup limits are not tested; on macOS, available and installed counts are typically identical.
