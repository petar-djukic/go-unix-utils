---
id: rel01.2-uc001-sponge
title: "Soak stdin and write to file via sponge"
test_suite: test-rel01.2
---

<!-- field: summary -->
## Summary

The operator runs a pipeline that reads a file, transforms it, and pipes the result through
the Go sponge binary back to the same file. sponge reads all of stdin before opening the
output file, making the idiom "cmd file | sponge file" safe. The differential testing
harness runs both the Go binary and the Homebrew reference binary (sponge from moreutils)
with the same stdin and arguments, then compares the output file contents byte-for-byte.
Unlike wc and cat, sponge verification uses file-content comparison, not stdout comparison.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd007-sponge.yaml) and invokes do-work to produce
a passing differential test for cmd/sponge.

<!-- field: flow -->
## Flow

- F1: The operator runs a pipeline that pipes file content through the Go sponge binary back to the same file. Example: cat data.txt | ./bin/sponge data.txt
- F2: cmd/sponge reads all bytes from stdin into an in-memory buffer. The output file is not opened during this phase (soak-before-write contract). If the buffer exceeds the memory threshold, sponge spills to a temp file and continues reading.
- F3: After stdin reaches EOF (requires F2 completion), cmd/sponge opens the output file. If it exists, sponge reads its permissions for restoration. In append mode (-a), sponge prepends the original file content to the buffered stdin content.
- F4: cmd/sponge writes the buffered content to a temp file, then atomically renames it to the output path. Requires F3 (output path and permissions must be resolved). If rename fails (cross-device), sponge falls back to a byte-for-byte copy.
- F5: The differential testing harness (pkg/testutils) executes both ./bin/sponge and the reference binary in isolated temp directories, then compares output file contents byte-for-byte using file-state comparison (srd001-testutils R5).

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/sponge | soak-before-write contract, atomic rename, append mode, passthrough (srd007-sponge R1, R2, R3, R4, R5) |
| T2 | pkg/testutils | RunDiffTests, file-state comparison |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The soak-before-write contract holds: "cat file | ./bin/sponge file" produces a file
containing the original content (not empty or truncated), confirming sponge did not
open the output file until stdin was fully consumed. This is the defining integration
property that distinguishes sponge from simple redirection.

<!-- field: traces -->
#### Traces

- [srd007-sponge](../software-requirements/srd007-sponge.md) [AC1](../software-requirements/srd007-sponge.md#ac1)
- [srd007-sponge](../software-requirements/srd007-sponge.md) [AC2](../software-requirements/srd007-sponge.md#ac2)

<!-- sc: S2 -->
### S2

The differential test passes for all modes: small stdin, large stdin (spill path),
append (-a), passthrough (no file argument), and soak-before-write contract. This
validates the full implementation against the reference binary.

<!-- field: traces -->
#### Traces

- [srd007-sponge](../software-requirements/srd007-sponge.md) [AC1](../software-requirements/srd007-sponge.md#ac1)
- [srd007-sponge](../software-requirements/srd007-sponge.md) [AC2](../software-requirements/srd007-sponge.md#ac2)
- [srd007-sponge](../software-requirements/srd007-sponge.md) [AC3](../software-requirements/srd007-sponge.md#ac3)
- [srd007-sponge](../software-requirements/srd007-sponge.md) [AC4](../software-requirements/srd007-sponge.md#ac4)
- [srd007-sponge](../software-requirements/srd007-sponge.md) [AC5](../software-requirements/srd007-sponge.md#ac5)
- [srd007-sponge](../software-requirements/srd007-sponge.md) [AC6](../software-requirements/srd007-sponge.md#ac6)

<!-- field: out_of_scope -->
## Out of scope

- Cross-device rename fallback is covered in the test suite but is not the primary flow.
- SIGINT/SIGTERM cleanup behavior is specified in the PRD but is not directly testable in the differential harness; it is verified by manual inspection.
- Memory threshold tuning is not tested; the spill path is exercised by the large-input test.
