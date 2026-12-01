---
id: test-rel05.3
title: "Test Suite: rel05.3 — uniq, comm"
release: rel05.3
---

<!-- field: traces -->
## Traces

- [rel05.3-uc001-uniq](../use-cases/rel05.3-uc001-uniq.md)
- [rel05.3-uc002-comm](../use-cases/rel05.3-uc002-comm.md)
- [srd028-uniq](../software-requirements/srd028-uniq.md) [R1](../software-requirements/srd028-uniq.md#r1---default-deduplication)
- [srd028-uniq](../software-requirements/srd028-uniq.md) [R2](../software-requirements/srd028-uniq.md#r2---output-selection--d--d--u--c)
- [srd028-uniq](../software-requirements/srd028-uniq.md) [R3](../software-requirements/srd028-uniq.md#r3---comparison-options--i--f--s--w)
- [srd029-comm](../software-requirements/srd029-comm.md) [R1](../software-requirements/srd029-comm.md#r1---three-column-comparison-output)
- [srd029-comm](../software-requirements/srd029-comm.md) [R2](../software-requirements/srd029-comm.md#r2---column-suppression-flags--1--2--3)
- [srd029-comm](../software-requirements/srd029-comm.md) [R3](../software-requirements/srd029-comm.md#r3---order-checking-and-output-delimiter)

<!-- field: preconditions -->
## Preconditions

- ./bin/uniq and ./bin/comm exist (built via mage build).
- Reference binaries guniq and gcomm are installed via Homebrew (coreutils) and on PATH.
- Tests are run via go test ./cmd/uniq/... ./cmd/comm/... which invoke RunDiffTests from pkg/testutils.
- All tests use LC_ALL=C to eliminate locale-dependent divergence.
- No normalization is applied; all outputs are compared byte-for-byte.
- comm tests that use two files: setup creates two temporary files with known sorted content.

<!-- field: test_cases -->
## Test cases

<!-- case: uniq_default_dedup -->
### uniq_default_dedup

Adjacent duplicates suppressed; non-adjacent duplicates kept.

<!-- field: family -->
#### Family

uniq

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args: []
- stdin:
  a
  a
  b
  a
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout:
  a
  b
  a
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd028-uniq](../software-requirements/srd028-uniq.md) [R1.1](../software-requirements/srd028-uniq.md#r11)
- [srd028-uniq](../software-requirements/srd028-uniq.md) [R1.2](../software-requirements/srd028-uniq.md#r12)

<!-- case: uniq_count -->
### uniq_count

-c prefixes each line with its run count.

<!-- field: family -->
#### Family

uniq

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -c
- stdin:
  a
  a
  b
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: |
        2 a
        1 b
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd028-uniq](../software-requirements/srd028-uniq.md) [R2.4](../software-requirements/srd028-uniq.md#r24)

<!-- case: uniq_duplicates_only -->
### uniq_duplicates_only

-d outputs only lines with run length > 1 (one copy per run).

<!-- field: family -->
#### Family

uniq

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -d
- stdin:
  a
  a
  b
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: a
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd028-uniq](../software-requirements/srd028-uniq.md) [R2.1](../software-requirements/srd028-uniq.md#r21)

<!-- case: uniq_all_duplicates -->
### uniq_all_duplicates

-D outputs every line of duplicate runs.

<!-- field: family -->
#### Family

uniq

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -D
- stdin:
  a
  a
  b
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout:
  a
  a
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd028-uniq](../software-requirements/srd028-uniq.md) [R2.2](../software-requirements/srd028-uniq.md#r22)

<!-- case: uniq_unique_only -->
### uniq_unique_only

-u outputs only lines that appear exactly once.

<!-- field: family -->
#### Family

uniq

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -u
- stdin:
  a
  a
  b
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: b
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd028-uniq](../software-requirements/srd028-uniq.md) [R2.3](../software-requirements/srd028-uniq.md#r23)

<!-- case: uniq_case_insensitive -->
### uniq_case_insensitive

-i treats upper and lower case as equal.

<!-- field: family -->
#### Family

uniq

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -i
- stdin:
  A
  a
  b
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout:
  A
  b
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd028-uniq](../software-requirements/srd028-uniq.md) [R3.1](../software-requirements/srd028-uniq.md#r31)

<!-- case: uniq_skip_fields -->
### uniq_skip_fields

-f 1 skips the first field when comparing lines.

<!-- field: family -->
#### Family

uniq

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -f
  1. "1"
- stdin:
  key1 val
  key2 val
  key3 other
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout:
  key1 val
  key3 other
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd028-uniq](../software-requirements/srd028-uniq.md) [R3.2](../software-requirements/srd028-uniq.md#r32)

<!-- case: uniq_single_line -->
### uniq_single_line

Single input line produces that line unchanged.

<!-- field: family -->
#### Family

uniq

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args: []
- stdin: only
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: only
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd028-uniq](../software-requirements/srd028-uniq.md) [R1.1](../software-requirements/srd028-uniq.md#r11)

<!-- case: comm_three_column_output -->
### comm_three_column_output

Full three-column output. Setup: file1 has 'a\nb\nc\n', file2 has 'b\nc\nd\n'.

<!-- field: family -->
#### Family

comm

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. file1.txt
  1. file2.txt
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout:
  a
  	b
  		c
  		c
  	d
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd029-comm](../software-requirements/srd029-comm.md) [R1.1](../software-requirements/srd029-comm.md#r11)
- [srd029-comm](../software-requirements/srd029-comm.md) [R1.2](../software-requirements/srd029-comm.md#r12)

<!-- case: comm_suppress_col1 -->
### comm_suppress_col1

-1 suppresses lines unique to file1.

<!-- field: family -->
#### Family

comm

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. "-1"
  1. file1.txt
  1. file2.txt
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout:
  b
  	c
  	c
  d
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd029-comm](../software-requirements/srd029-comm.md) [R2.1](../software-requirements/srd029-comm.md#r21)

<!-- case: comm_common_only -->
### comm_common_only

-12 outputs only lines common to both files.

<!-- field: family -->
#### Family

comm

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. "-12"
  1. file1.txt
  1. file2.txt
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout:
  b
  c
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd029-comm](../software-requirements/srd029-comm.md) [R2.1](../software-requirements/srd029-comm.md#r21)
- [srd029-comm](../software-requirements/srd029-comm.md) [R2.2](../software-requirements/srd029-comm.md#r22)

<!-- case: comm_unique_only -->
### comm_unique_only

-3 outputs only lines unique to each file.

<!-- field: family -->
#### Family

comm

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. "-3"
  1. file1.txt
  1. file2.txt
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout:
  a
  	d
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd029-comm](../software-requirements/srd029-comm.md) [R2.3](../software-requirements/srd029-comm.md#r23)

<!-- case: comm_output_delimiter -->
### comm_output_delimiter

--output-delimiter=| uses pipe as column separator.

<!-- field: family -->
#### Family

comm

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. --output-delimiter=|
  1. file1.txt
  1. file2.txt
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout:
  a
  |b
  ||c
  ||c
  |d
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd029-comm](../software-requirements/srd029-comm.md) [R3.4](../software-requirements/srd029-comm.md#r34)

<!-- case: comm_file1_exhausted_first -->
### comm_file1_exhausted_first

When file1 is shorter, remaining file2 lines go to column 2. Setup: file1='a\n', file2='a\nb\n'.

<!-- field: family -->
#### Family

comm

<!-- field: expected_note -->
#### Expected note

Normalization: none. A value whose text opens with a tab is written with Go escapes, \t for a tab and \n for a newline, and the test feeds or expects the bytes they denote, as the YAML round trip of the Markdown corpus cannot reload such text (GH-5693).

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. file1.txt
  1. file2.txt
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: \t\ta\n\tb\n
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd029-comm](../software-requirements/srd029-comm.md) [R1.3](../software-requirements/srd029-comm.md#r13)
