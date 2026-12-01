---
id: rel06.0-uc003-mktemp
title: "Create temporary files and directories via mktemp"
test_suite: test-rel06.0
---

<!-- field: summary -->
## Summary

The operator invokes the Go mktemp binary to create uniquely named temporary
files or directories. mktemp generates a name from a template (defaulting to
tmp.XXXXXXXXXX), creates the entry, and prints the resulting path to stdout.
The differential testing harness runs both the Go binary and the Homebrew
reference binary (gmktemp from coreutils) with the same arguments. Because
the generated names are random, the harness compares structural properties
(exit code, output line count, path prefix, template pattern) rather than
byte-for-byte stdout.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd036-mktemp.yaml) and invokes do-work to
produce a passing differential test for cmd/mktemp.

<!-- field: flow -->
## Flow

- F1: The operator exercises mktemp with default file creation, -d directory creation, explicit templates, --tmpdir directory placement, --suffix, -t legacy mode, and -u dry-run. The -d flag changes the created entry from a file (mode 0600) to a directory (mode 0700).
- F2: The differential testing harness (pkg/testutils) executes both ./bin/mktemp and gmktemp with the same arguments and environment. Requires F1 (binary must be built). Because generated names are random, the harness compares exit codes and structural properties (path prefix, template pattern, permissions) rather than byte-for-byte stdout.

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/mktemp | default temp file, temp directory (-d), explicit template (srd036-mktemp R1, R2, R3) |
| T2 | pkg/testutils | RunDiffTests, stdout comparison |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for default file creation, -d directory
creation, explicit templates, --tmpdir directory placement, --suffix, -t
legacy mode, and error cases, comparing exit codes and structural output
properties to confirm parity with gmktemp.

<!-- field: traces -->
#### Traces

- [srd036-mktemp](../software-requirements/srd036-mktemp.md) [AC1](../software-requirements/srd036-mktemp.md#ac1)
- [srd036-mktemp](../software-requirements/srd036-mktemp.md) [AC2](../software-requirements/srd036-mktemp.md#ac2)
- [srd036-mktemp](../software-requirements/srd036-mktemp.md) [AC3](../software-requirements/srd036-mktemp.md#ac3)
- [srd036-mktemp](../software-requirements/srd036-mktemp.md) [AC4](../software-requirements/srd036-mktemp.md#ac4)
- [srd036-mktemp](../software-requirements/srd036-mktemp.md) [AC5](../software-requirements/srd036-mktemp.md#ac5)
- [srd036-mktemp](../software-requirements/srd036-mktemp.md) [AC6](../software-requirements/srd036-mktemp.md#ac6)

<!-- field: out_of_scope -->
## Out of scope

- Byte-for-byte stdout comparison; random suffixes make exact matching impossible.
- Security properties of the random name generation beyond what the OS provides.
