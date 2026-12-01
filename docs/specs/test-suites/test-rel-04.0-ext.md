---
id: test-rel-04.0-ext
title: "Test Suite: rel04.0 extended — ls extended flag listing"
release: rel04.0
---

<!-- field: traces -->
## Traces

- [rel04.0-uc002-ls-extended](../use-cases/rel04.0-uc002-ls-extended.md)
- [srd008-ls](../software-requirements/srd008-ls.md) [R1](../software-requirements/srd008-ls.md#r1---output-formats-and-layout-default--1--l--c--x)
- [srd008-ls](../software-requirements/srd008-ls.md) [R2](../software-requirements/srd008-ls.md#r2---filtering-sorting-and-metadata-display--a--a--d--t--s--r--u--v--i--s--n)
- [srd008-ls](../software-requirements/srd008-ls.md) [R3](../software-requirements/srd008-ls.md#r3---display-features---color--h--f--r)
- [srd008-ls](../software-requirements/srd008-ls.md) [R4](../software-requirements/srd008-ls.md#r4---exit-codes-signal-handling-and-flag-interactions)

<!-- field: preconditions -->
## Preconditions

- ./bin/ls exists (built via mage build).
- The reference binary gls is installed (brew install coreutils) and on PATH.
- Tests are run via go test ./cmd/ls/... which invokes RunDiffTests from pkg/testutils.
- All tests use LC_ALL=C and --color=never to eliminate locale and ANSI variance.
- The LsExtendedNormalizer replaces mtime columns with MTIME in all output including recursive subdirectory listings.
- Both binaries run on the same fixture directory on the same filesystem, ensuring inode numbers and block counts are identical.
- Fixture directory (testdata/ls-extended-fixture/) contains files with distinct known sizes, files with distinct mtimes set via os.Chtimes, subdirectories with nested files for -R testing, a symbolic link, an executable file (mode 0755), a named pipe (FIFO), files named file1/file2/file10/file20 for -v version sort testing, and dotfiles for filter interaction with -R.

<!-- field: test_cases -->
## Test cases

<!-- case: multi_col_forced -->
### multi_col_forced

-C forces multi-column output even when stdout is piped. stdout is a pipe; -C overrides single-column default

<!-- field: family -->
#### Family

uc001-ls-extended: ls extended flag listing

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -C
  1. --color=never
  1. -w
  1. "80"
  1. testdata/ls-extended-fixture/
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout_structure: entries in columns, fitting within 80 characters
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd008-ls](../software-requirements/srd008-ls.md) [R1.11](../software-requirements/srd008-ls.md#r111)
- [srd008-ls](../software-requirements/srd008-ls.md) [R1.12](../software-requirements/srd008-ls.md#r112)

<!-- case: horizontal_layout -->
### horizontal_layout

-x sorts entries horizontally (across, then down).

<!-- field: family -->
#### Family

uc001-ls-extended: ls extended flag listing

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -x
  1. --color=never
  1. -w
  1. "80"
  1. testdata/ls-extended-fixture/
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout_structure: entries arranged across rows first, then down
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd008-ls](../software-requirements/srd008-ls.md) [R1.13](../software-requirements/srd008-ls.md#r113)

<!-- case: sort_by_mtime -->
### sort_by_mtime

-t sorts by modification time, newest first. Fixture files have distinct mtimes set via os.Chtimes: newest_file (mtime = now), middle_file (mtime = now - 1h), oldest_file (mtime = now - 2h)

<!-- field: family -->
#### Family

uc001-ls-extended: ls extended flag listing

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -1t
  1. --color=never
  1. testdata/ls-extended-fixture/
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout_structure: entries ordered newest to oldest
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd008-ls](../software-requirements/srd008-ls.md) [R2.5](../software-requirements/srd008-ls.md#r25)

<!-- case: sort_by_size -->
### sort_by_size

-S sorts by size, largest first.

<!-- field: family -->
#### Family

uc001-ls-extended: ls extended flag listing

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -1S
  1. --color=never
  1. testdata/ls-extended-fixture/
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout_structure: entries ordered largest to smallest by file size
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd008-ls](../software-requirements/srd008-ls.md) [R2.6](../software-requirements/srd008-ls.md#r26)

<!-- case: sort_reverse -->
### sort_reverse

-r reverses the default alphabetical sort order.

<!-- field: family -->
#### Family

uc001-ls-extended: ls extended flag listing

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -1r
  1. --color=never
  1. testdata/ls-extended-fixture/
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout_structure: entries in reverse C locale alphabetical order
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd008-ls](../software-requirements/srd008-ls.md) [R2.7](../software-requirements/srd008-ls.md#r27)

<!-- case: sort_reverse_time -->
### sort_reverse_time

-tr reverses time sort (oldest first).

<!-- field: family -->
#### Family

uc001-ls-extended: ls extended flag listing

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -1tr
  1. --color=never
  1. testdata/ls-extended-fixture/
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout_structure: entries ordered oldest to newest
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd008-ls](../software-requirements/srd008-ls.md) [R2.7](../software-requirements/srd008-ls.md#r27)
- [srd008-ls](../software-requirements/srd008-ls.md) [R2.5](../software-requirements/srd008-ls.md#r25)

<!-- case: sort_unsorted -->
### sort_unsorted

-U disables sorting; entries in directory order.

<!-- field: family -->
#### Family

uc001-ls-extended: ls extended flag listing

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -1U
  1. --color=never
  1. testdata/ls-extended-fixture/
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout_structure: entries in directory order (same for both binaries on same filesystem)
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd008-ls](../software-requirements/srd008-ls.md) [R2.8](../software-requirements/srd008-ls.md#r28)

<!-- case: version_sort -->
### version_sort

-v sorts with numeric-aware version sort (file2 before file10).

<!-- field: family -->
#### Family

uc001-ls-extended: ls extended flag listing

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -1v
  1. --color=never
  1. testdata/ls-extended-fixture/
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout_structure: file1, file2, file10, file20 (numeric sort, not lexicographic)
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd008-ls](../software-requirements/srd008-ls.md) [R2.9](../software-requirements/srd008-ls.md#r29)

<!-- case: inode_display -->
### inode_display

-i prepends inode number to each entry.

<!-- field: family -->
#### Family

uc001-ls-extended: ls extended flag listing

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -1i
  1. --color=never
  1. testdata/ls-extended-fixture/
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout_structure: each line has right-aligned inode number followed by entry name
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd008-ls](../software-requirements/srd008-ls.md) [R2.11](../software-requirements/srd008-ls.md#r211)

<!-- case: block_display -->
### block_display

-s prepends block count to each entry.

<!-- field: family -->
#### Family

uc001-ls-extended: ls extended flag listing

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -1s
  1. --color=never
  1. testdata/ls-extended-fixture/
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout_structure: each line has right-aligned block count followed by entry name
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd008-ls](../software-requirements/srd008-ls.md) [R2.12](../software-requirements/srd008-ls.md#r212)

<!-- case: numeric_ids -->
### numeric_ids

-n activates long format with numeric UID/GID instead of names.

<!-- field: family -->
#### Family

uc001-ls-extended: ls extended flag listing

<!-- field: expected_note -->
#### Expected note

Normalization: LsExtendedNormalizer replaces mtime with MTIME.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -n
  1. --color=never
  1. testdata/ls-extended-fixture/
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout_structure: long format with numeric owner and group IDs
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd008-ls](../software-requirements/srd008-ls.md) [R2.14](../software-requirements/srd008-ls.md#r214)
- [srd008-ls](../software-requirements/srd008-ls.md) [R4.6](../software-requirements/srd008-ls.md#r46)

<!-- case: classify_indicator -->
### classify_indicator

-F appends type indicators to entry names. Fixture contains: a directory (gets /), an executable (gets *), a symlink (gets @), a named pipe (gets |), a regular file (no indicator).

<!-- field: family -->
#### Family

uc001-ls-extended: ls extended flag listing

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -1F
  1. --color=never
  1. testdata/ls-extended-fixture/
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout_structure: output contains "/", "*", and "@"
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd008-ls](../software-requirements/srd008-ls.md) [R3.8](../software-requirements/srd008-ls.md#r38)
- [srd008-ls](../software-requirements/srd008-ls.md) [R3.9](../software-requirements/srd008-ls.md#r39)

<!-- case: recursive -->
### recursive

-R recursively lists subdirectories with "path:" headers.

<!-- field: family -->
#### Family

uc001-ls-extended: ls extended flag listing

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -1R
  1. --color=never
  1. testdata/ls-extended-fixture/
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout_structure:
  Root listing followed by subdirectory listings, each with "path:" header
  and blank-line separators.
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd008-ls](../software-requirements/srd008-ls.md) [R3.11](../software-requirements/srd008-ls.md#r311)
- [srd008-ls](../software-requirements/srd008-ls.md) [R3.13](../software-requirements/srd008-ls.md#r313)
- [srd008-ls](../software-requirements/srd008-ls.md) [R3.14](../software-requirements/srd008-ls.md#r314)

<!-- case: recursive_long -->
### recursive_long

-Rl lists all subdirectories in long format with "total N" per directory.

<!-- field: family -->
#### Family

uc001-ls-extended: ls extended flag listing

<!-- field: expected_note -->
#### Expected note

Normalization: LsExtendedNormalizer replaces all mtime columns with MTIME.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -Rl
  1. --color=never
  1. testdata/ls-extended-fixture/
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout_structure:
  Each subdirectory block has "path:" header, "total N" line, and long-format entries
  with MTIME placeholder.
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd008-ls](../software-requirements/srd008-ls.md) [R3.12](../software-requirements/srd008-ls.md#r312)
- [srd008-ls](../software-requirements/srd008-ls.md) [R4.8](../software-requirements/srd008-ls.md#r48)
