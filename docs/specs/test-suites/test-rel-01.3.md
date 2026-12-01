---
id: test-rel-01.3
title: "Test Suite: rel01.3 — du specification and differential test"
release: rel01.3
---

<!-- field: traces -->
## Traces

- [rel01.3-uc001-du](../use-cases/rel01.3-uc001-du.md)
- [srd009-du](../software-requirements/srd009-du.md) [R1](../software-requirements/srd009-du.md#r1---default-behavior)
- [srd009-du](../software-requirements/srd009-du.md) [R2](../software-requirements/srd009-du.md#r2---flag-behavior)
- [srd009-du](../software-requirements/srd009-du.md) [R3](../software-requirements/srd009-du.md#r3---hard-link-deduplication)
- [srd009-du](../software-requirements/srd009-du.md) [R4](../software-requirements/srd009-du.md#r4---exit-codes)
- [srd009-du](../software-requirements/srd009-du.md) [R5](../software-requirements/srd009-du.md#r5---signal-handling)

<!-- field: preconditions -->
## Preconditions

- Binaries exist under ./bin/ (built via mage build).
- Reference binaries are installed via Homebrew gdu (coreutils).
- Tests are run via go test ./cmd/du/... which invokes RunDiffTests from pkg/testutils.
- All tests use LC_ALL=C to eliminate locale-dependent divergence.
- No normalization is applied; du output is deterministic when both binaries run on the same directory on the same filesystem.
- All block-count tests use -k to pin output to 1024-byte blocks and eliminate platform default divergence.
- Tests use a fixture directory (testdata/du-fixture/) containing nested files of known sizes, a second subdirectory for multi-argument tests, and files of varied sizes.
- Hard-link pairs are created in test setup (not committed) to test dedup. All files in the fixture are on the same filesystem as the test runner.

<!-- field: test_cases -->
## Test cases

<!-- case: du_default_recursive -->
### du_default_recursive

Default flags with -k on fixture directory; one line per subdirectory and root.

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -k
  1. testdata/du-fixture/
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout_structure: one "SIZE\tPATH" line per subdirectory, ending with the root directory total
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd009-du](../software-requirements/srd009-du.md) [R1.1](../software-requirements/srd009-du.md#r11)
- [srd009-du](../software-requirements/srd009-du.md) [R1.2](../software-requirements/srd009-du.md#r12)
- [srd009-du](../software-requirements/srd009-du.md) [R1.3](../software-requirements/srd009-du.md#r13)

<!-- case: du_summary_mode -->
### du_summary_mode

-s prints only the total for each argument.

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -sk
  1. testdata/du-fixture/
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout_structure: one line with total size and path
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd009-du](../software-requirements/srd009-du.md) [R2.2](../software-requirements/srd009-du.md#r22)

<!-- case: du_all_files -->
### du_all_files

-a prints size for every file, not just directories.

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -ak
  1. testdata/du-fixture/
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout_structure: one line per file and directory in the tree
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd009-du](../software-requirements/srd009-du.md) [R2.3](../software-requirements/srd009-du.md#r23)

<!-- case: du_human_readable -->
### du_human_readable

-h displays sizes as human-readable strings (K/M/G).

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -h
  1. testdata/du-fixture/
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout_structure: size values contain unit suffixes (K, M, G)
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd009-du](../software-requirements/srd009-du.md) [R2.1](../software-requirements/srd009-du.md#r21)

<!-- case: du_max_depth_1 -->
### du_max_depth_1

-d 1 limits output to the argument and its immediate children.

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -k
  1. -d
  1. "1"
  1. testdata/du-fixture/
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout_structure: lines for immediate subdirectories and the root; no deeper entries
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd009-du](../software-requirements/srd009-du.md) [R2.4](../software-requirements/srd009-du.md#r24)

<!-- case: du_grand_total -->
### du_grand_total

-c prints a grand total "total" line after all arguments.

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -ck
  1. testdata/du-fixture/subdir1
  1. testdata/du-fixture/subdir2
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout_structure: per-argument lines followed by a "SIZE\ttotal" line
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd009-du](../software-requirements/srd009-du.md) [R2.7](../software-requirements/srd009-du.md#r27)

<!-- case: du_hard_link_dedup -->
### du_hard_link_dedup

A file hard-linked into two directories is counted only once. Setup: create testdata/du-hardlink-fixture/ with dir_a/shared.txt (a regular file) and dir_b/shared.txt (hard link to dir_a/shared.txt, same inode). The hard link is created at test time via os.Link.

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -k
  1. testdata/du-hardlink-fixture/
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout_structure: total for the root counts shared.txt blocks once, not twice
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd009-du](../software-requirements/srd009-du.md) [R3.1](../software-requirements/srd009-du.md#r31)
- [srd009-du](../software-requirements/srd009-du.md) [R3.2](../software-requirements/srd009-du.md#r32)
- [srd009-du](../software-requirements/srd009-du.md) [R3.3](../software-requirements/srd009-du.md#r33)

<!-- case: du_apparent_size -->
### du_apparent_size

--apparent-size reports st_size instead of st_blocks.

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. --apparent-size
  1. -k
  1. testdata/du-fixture/
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout_structure: sizes based on file content length, not block allocation
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd009-du](../software-requirements/srd009-du.md) [R2.8](../software-requirements/srd009-du.md#r28)

<!-- case: du_kilobyte_units -->
### du_kilobyte_units

-k reports in 1024-byte blocks (default, accepted without error).

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -k
  1. testdata/du-fixture/
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout_structure: identical to default_recursive (1K is the default)
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd009-du](../software-requirements/srd009-du.md) [R2.5](../software-requirements/srd009-du.md#r25)

<!-- case: du_megabyte_units -->
### du_megabyte_units

-m reports in 1048576-byte (1M) blocks.

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -m
  1. testdata/du-fixture/
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout_structure: sizes in megabyte units, smaller values show as 1 (rounded up)
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd009-du](../software-requirements/srd009-du.md) [R2.6](../software-requirements/srd009-du.md#r26)

<!-- case: du_missing_path -->
### du_missing_path

Non-existent argument prints error to stderr, exits 1.

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -k
  1. nonexistent_dir
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stderr_contains: nonexistent_dir

<!-- field: traces -->
#### Traces

- [srd009-du](../software-requirements/srd009-du.md) [R4.2](../software-requirements/srd009-du.md#r42)
