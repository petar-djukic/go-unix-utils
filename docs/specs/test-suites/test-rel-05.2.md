---
id: test-rel-05.2
title: "Test Suite: rel05.2 — cut, paste"
release: rel05.2
---

<!-- field: traces -->
## Traces

- [rel05.2-uc001-cut](../use-cases/rel05.2-uc001-cut.md)
- [rel05.2-uc002-paste](../use-cases/rel05.2-uc002-paste.md)
- [srd026-cut](../software-requirements/srd026-cut.md) [R1](../software-requirements/srd026-cut.md#r1---byte-and-character-selection--b--c)
- [srd026-cut](../software-requirements/srd026-cut.md) [R2](../software-requirements/srd026-cut.md#r2---field-selection--f--d--s)
- [srd026-cut](../software-requirements/srd026-cut.md) [R3](../software-requirements/srd026-cut.md#r3---complement-mode---complement)
- [srd027-paste](../software-requirements/srd027-paste.md) [R1](../software-requirements/srd027-paste.md#r1---default-parallel-merge)
- [srd027-paste](../software-requirements/srd027-paste.md) [R2](../software-requirements/srd027-paste.md#r2---delimiter-configuration--d)
- [srd027-paste](../software-requirements/srd027-paste.md) [R3](../software-requirements/srd027-paste.md#r3---serial-mode--s)

<!-- field: preconditions -->
## Preconditions

- ./bin/cut and ./bin/paste exist (built via mage build).
- Reference binaries gcut and gpaste are installed via Homebrew (coreutils) and on PATH.
- Tests are run via go test ./cmd/cut/... ./cmd/paste/... which invoke RunDiffTests from pkg/testutils.
- All tests use LC_ALL=C to eliminate locale-dependent divergence.
- No normalization is applied; all outputs are compared byte-for-byte.
- paste tests that use two files: setup creates two temporary files with known content.

<!-- field: test_cases -->
## Test cases

<!-- case: cut_byte_range -->
### cut_byte_range

-b 2-4 extracts bytes 2 through 4 from each line.

<!-- field: family -->
#### Family

cut

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -b
  1. 2-4
- stdin: abcdef
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: bcd
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd026-cut](../software-requirements/srd026-cut.md) [R1.1](../software-requirements/srd026-cut.md#r11)

<!-- case: cut_byte_open_range -->
### cut_byte_open_range

-b 3- extracts from byte 3 to end of line.

<!-- field: family -->
#### Family

cut

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -b
  1. 3-
- stdin: abcdef
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: cdef
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd026-cut](../software-requirements/srd026-cut.md) [R1.1](../software-requirements/srd026-cut.md#r11)

<!-- case: cut_field_with_delimiter -->
### cut_field_with_delimiter

-d: -f2 extracts the second colon-delimited field.

<!-- field: family -->
#### Family

cut

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. "-d:"
  1. -f2
- stdin: a:b:c
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: b
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd026-cut](../software-requirements/srd026-cut.md) [R2.1](../software-requirements/srd026-cut.md#r21)
- [srd026-cut](../software-requirements/srd026-cut.md) [R2.2](../software-requirements/srd026-cut.md#r22)

<!-- case: cut_field_multiple -->
### cut_field_multiple

-d: -f1,3 extracts fields 1 and 3.

<!-- field: family -->
#### Family

cut

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. "-d:"
  1. -f1,3
- stdin: a:b:c
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: a:c
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd026-cut](../software-requirements/srd026-cut.md) [R2.1](../software-requirements/srd026-cut.md#r21)

<!-- case: cut_suppress_no_delimiter -->
### cut_suppress_no_delimiter

-s suppresses lines that contain no delimiter.

<!-- field: family -->
#### Family

cut

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. "-d:"
  1. -f2
  1. -s
- stdin:
  no-delimiter
  a:b
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: b
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd026-cut](../software-requirements/srd026-cut.md) [R2.3](../software-requirements/srd026-cut.md#r23)

<!-- case: cut_no_delimiter_passthrough -->
### cut_no_delimiter_passthrough

Without -s, lines with no delimiter are printed unchanged.

<!-- field: family -->
#### Family

cut

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. "-d:"
  1. -f2
- stdin: no-delimiter
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: no-delimiter
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd026-cut](../software-requirements/srd026-cut.md) [R2.3](../software-requirements/srd026-cut.md#r23)

<!-- case: cut_output_delimiter -->
### cut_output_delimiter

--output-delimiter uses a different separator in the output.

<!-- field: family -->
#### Family

cut

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. "-d:"
  1. -f1,3
  1. --output-delimiter=|
- stdin: a:b:c
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: a|c
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd026-cut](../software-requirements/srd026-cut.md) [R2.4](../software-requirements/srd026-cut.md#r24)

<!-- case: cut_complement -->
### cut_complement

--complement with -f inverts the field selection.

<!-- field: family -->
#### Family

cut

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. "-d:"
  1. --complement
  1. -f2
- stdin: a:b:c
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: a:c
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd026-cut](../software-requirements/srd026-cut.md) [R3.1](../software-requirements/srd026-cut.md#r31)

<!-- case: paste_two_files_default -->
### paste_two_files_default

Two files merged with tab delimiter. Setup: file1 has 'a\nb\n', file2 has '1\n2\n'.

<!-- field: family -->
#### Family

paste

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
  a	1
  b	2
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd027-paste](../software-requirements/srd027-paste.md) [R1.1](../software-requirements/srd027-paste.md#r11)

<!-- case: paste_custom_delimiter -->
### paste_custom_delimiter

-d: merges with colon as delimiter.

<!-- field: family -->
#### Family

paste

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. "-d:"
  1. file1.txt
  1. file2.txt
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout:
  a:1
  b:2
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd027-paste](../software-requirements/srd027-paste.md) [R2.1](../software-requirements/srd027-paste.md#r21)

<!-- case: paste_serial_mode -->
### paste_serial_mode

-s produces one output line per file with all lines joined.

<!-- field: family -->
#### Family

paste

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -s
  1. file1.txt
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: a	b
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd027-paste](../software-requirements/srd027-paste.md) [R3.1](../software-requirements/srd027-paste.md#r31)

<!-- case: paste_unequal_length -->
### paste_unequal_length

Shorter file contributes empty fields until both are exhausted. Setup: file1 has 'a\nb\nc\n', file2 has '1\n'.

<!-- field: family -->
#### Family

paste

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
  a	1
  b	
  c	
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd027-paste](../software-requirements/srd027-paste.md) [R1.2](../software-requirements/srd027-paste.md#r12)

<!-- case: paste_stdin_dash -->
### paste_stdin_dash

-  reads from stdin for that column.

<!-- field: family -->
#### Family

paste

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. "-d:"
  1. "-"
  1. file2.txt
- stdin:
  x
  y
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout:
  x:1
  y:2
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd027-paste](../software-requirements/srd027-paste.md) [R1.3](../software-requirements/srd027-paste.md#r13)

<!-- case: paste_delimiter_cycling -->
### paste_delimiter_cycling

-d,: cycles through comma then colon for successive field separators.

<!-- field: family -->
#### Family

paste

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. "-d,:"
  1. file1.txt
  1. file2.txt
  1. file1.txt
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout:
  a,1:a
  b,2:b
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd027-paste](../software-requirements/srd027-paste.md) [R2.1](../software-requirements/srd027-paste.md#r21)
- [srd027-paste](../software-requirements/srd027-paste.md) [R2.3](../software-requirements/srd027-paste.md#r23)
