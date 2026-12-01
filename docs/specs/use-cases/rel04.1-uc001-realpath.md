---
id: rel04.1-uc001-realpath
title: "Resolve absolute paths via realpath"
test_suite: test-rel04.1
---

<!-- field: summary -->
## Summary

The operator invokes the Go realpath binary to resolve file paths to their canonical
absolute form. realpath follows symlinks, removes . and .. components, and supports
existence modes (-e, -m) and relative output (--relative-to, --relative-base). The
differential testing harness runs both the Go binary and the Homebrew reference binary
(grealpath from coreutils) with the same arguments and compares stdout byte-for-byte.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd049-realpath.yaml) and invokes do-work to
produce a passing differential test for cmd/realpath.

<!-- field: flow -->
## Flow

- F1: Build cmd/realpath via mage build. Requires no prior steps.
- F2: Run ./bin/realpath with each flag combination (default, -e, -m, -s, --relative-to, --relative-base, multiple operands). Requires F1 (binary must be built).
- F3: The differential testing harness (pkg/testutils) executes both ./bin/realpath and grealpath with identical arguments and environment, comparing stdout byte-for-byte and exit codes. Requires F1 (binary must be built).

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/realpath | path resolution output (srd049-realpath R1, R2, R3) |
| T2 | pkg/testutils | RunDiffTests, stdout comparison |
| T3 | pkg/sys | InstallSIGPIPEHandler |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for all flag combinations (default, -e, -m, -s,
--relative-to, --relative-base, multiple operands, and error cases), confirming
full parity with grealpath.

<!-- field: traces -->
#### Traces

- [srd049-realpath](../software-requirements/srd049-realpath.md) [AC1](../software-requirements/srd049-realpath.md#ac1)
- [srd049-realpath](../software-requirements/srd049-realpath.md) [AC2](../software-requirements/srd049-realpath.md#ac2)
- [srd049-realpath](../software-requirements/srd049-realpath.md) [AC3](../software-requirements/srd049-realpath.md#ac3)
- [srd049-realpath](../software-requirements/srd049-realpath.md) [AC4](../software-requirements/srd049-realpath.md#ac4)

<!-- field: out_of_scope -->
## Out of scope

- Creating files or directories is not supported and not tested.
- Behavior on filesystems with unusual symlink configurations is not tested beyond what the test environment provides.
