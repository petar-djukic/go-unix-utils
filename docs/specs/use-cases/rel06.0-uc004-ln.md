---
id: rel06.0-uc004-ln
title: "Create links between files via ln"
test_suite: test-rel06.0
---

<!-- field: summary -->
## Summary

The operator invokes the Go ln binary to create hard links or symbolic links
between files. The differential testing harness runs both the Go binary and
the Homebrew reference binary (gln from coreutils) with the same arguments
and compares stderr, exit codes, and resulting filesystem state.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd037-ln.yaml) and invokes do-work to
produce a passing differential test for cmd/ln.

<!-- field: flow -->
## Flow

- F1: The operator exercises ln with hard links, symbolic links (-s), force overwrite (-f), no-dereference (-n), verbose output (-v), backup creation (-b), relative symlinks (-r), multiple targets into a directory, and error cases. The -s flag changes the link type from hard to symbolic, which also permits linking to directories and non-existent targets.
- F2: The differential testing harness (pkg/testutils) executes both ./bin/ln and gln with the same arguments and environment. Requires F1 (binary must be built). The harness compares stdout, stderr, exit codes, and verifies that resulting links have identical type and target.

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/ln | hard link creation, symbolic link (-s), force overwrite (-f) (srd037-ln R1, R2, R3) |
| T2 | pkg/testutils | RunDiffTests, stdout comparison |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for hard links, symbolic links (-s), force
overwrite (-f), no-dereference (-n), verbose output (-v), backup creation
(-b), relative symlinks (-r), multiple targets into a directory, and error
cases, confirming full parity with gln.

<!-- field: traces -->
#### Traces

- [srd037-ln](../software-requirements/srd037-ln.md) [AC1](../software-requirements/srd037-ln.md#ac1)
- [srd037-ln](../software-requirements/srd037-ln.md) [AC2](../software-requirements/srd037-ln.md#ac2)
- [srd037-ln](../software-requirements/srd037-ln.md) [AC3](../software-requirements/srd037-ln.md#ac3)
- [srd037-ln](../software-requirements/srd037-ln.md) [AC4](../software-requirements/srd037-ln.md#ac4)
- [srd037-ln](../software-requirements/srd037-ln.md) [AC5](../software-requirements/srd037-ln.md#ac5)
- [srd037-ln](../software-requirements/srd037-ln.md) [AC6](../software-requirements/srd037-ln.md#ac6)

<!-- field: out_of_scope -->
## Out of scope

- Cross-filesystem hard link restrictions; tests run within a single filesystem.
- Linking to directories (hard links to directories are disallowed on most systems).
