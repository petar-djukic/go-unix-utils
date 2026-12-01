---
id: rel10.0-uc004-sync
title: "Synchronize cached writes to storage via sync"
test_suite: test-rel10.0
---

<!-- field: summary -->
## Summary

The operator runs the Go sync binary to flush filesystem caches to persistent storage.
The binary supports per-file sync, data-only sync, and filesystem-level sync. The
differential testing harness runs both the Go binary and the Homebrew reference binary
(gsync from coreutils) with identical inputs and confirms behavior parity.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd085-sync.yaml) and invokes do-work to
produce a passing differential test for cmd/sync.

<!-- field: flow -->
## Flow

- F1: The operator exercises sync with no arguments (global sync), with file arguments (per-file fsync), with -d (fdatasync), and with -f (filesystem sync).
- F2: The operator tests error cases: -d without files, -f without files, non-existent file arguments.
- F3: The differential testing harness (pkg/testutils) executes both ./bin/sync and gsync with the same inputs and compares exit codes.

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/sync | global sync, per-file fsync, fdatasync, filesystem sync (srd085-sync R1, R2) |
| T2 | pkg/testutils | RunDiffTests, binary execution and exit code comparison |
| T3 | pkg/sys | InstallSIGPIPEHandler for graceful SIGPIPE handling |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for global sync, per-file sync, data-only sync,
filesystem sync, and error cases, confirming full parity with gsync.

<!-- field: traces -->
#### Traces

- [srd085-sync](../software-requirements/srd085-sync.md) [AC1](../software-requirements/srd085-sync.md#ac1)
- [srd085-sync](../software-requirements/srd085-sync.md) [AC2](../software-requirements/srd085-sync.md#ac2)
- [srd085-sync](../software-requirements/srd085-sync.md) [AC3](../software-requirements/srd085-sync.md#ac3)
- [srd085-sync](../software-requirements/srd085-sync.md) [AC4](../software-requirements/srd085-sync.md#ac4)

<!-- field: out_of_scope -->
## Out of scope

- Filesystem-type-specific sync semantics beyond OS-provided behavior.
