---
id: test-rel-01.1
title: "Test Suite: rel01.1 — cat specification and differential test"
release: rel01.1
---

<!-- field: traces -->
## Traces

- [rel01.1-uc001-cat](../use-cases/rel01.1-uc001-cat.md)
- [srd006-cat](../software-requirements/srd006-cat.md) [R1](../software-requirements/srd006-cat.md#r1---default-behavior-no-flags)
- [srd006-cat](../software-requirements/srd006-cat.md) [R2](../software-requirements/srd006-cat.md#r2---line-numbering--n--b)
- [srd006-cat](../software-requirements/srd006-cat.md) [R3](../software-requirements/srd006-cat.md#r3---blank-line-squeezing--s)
- [srd006-cat](../software-requirements/srd006-cat.md) [R4](../software-requirements/srd006-cat.md#r4---non-printing-display--v--e--t--a--e--t)
- [srd006-cat](../software-requirements/srd006-cat.md) [R5](../software-requirements/srd006-cat.md#r5---error-handling-and-exit-codes)

<!-- field: preconditions -->
## Preconditions

- ./bin/cat exists (built via mage build).
- Reference binary gcat is installed via Homebrew (coreutils) and on PATH.
- Tests are run via go test ./cmd/cat/... which invokes RunDiffTests from pkg/testutils.
- All tests use LC_ALL=C to eliminate locale-dependent divergence.
- cat: no normalization is applied; cat output is deterministic. Binary test inputs are specified as hex escape sequences.

<!-- field: test_cases -->
## Test cases

<!-- case: cat_default_passthrough -->
### cat_default_passthrough

No flags, text file content passes through verbatim. Setup: file1.txt contains "hello\nworld\n"

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. file1.txt
- stdin: null
- env: []

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout:
  hello
  world
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd006-cat](../software-requirements/srd006-cat.md) [R1.1](../software-requirements/srd006-cat.md#r11)
- [srd006-cat](../software-requirements/srd006-cat.md) [R1.5](../software-requirements/srd006-cat.md#r15)

<!-- case: cat_binary_passthrough -->
### cat_binary_passthrough

No flags, binary input (all byte values 0x00-0xFF) passes through without corruption.

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args: []
- stdin: \x00\x01\x02...\xfe\xff (all 256 byte values)
- env: []

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: identical 256 bytes as input
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd006-cat](../software-requirements/srd006-cat.md) [R1.4](../software-requirements/srd006-cat.md#r14)

<!-- case: cat_line_numbering_n -->
### cat_line_numbering_n

-n flag prepends line numbers to all lines including blank lines.

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -n
- stdin:
  alpha

  beta
- env: []

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: |
       1	alpha
       2	
       3	beta
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd006-cat](../software-requirements/srd006-cat.md) [R2.1](../software-requirements/srd006-cat.md#r21)

<!-- case: cat_line_numbering_b -->
### cat_line_numbering_b

-b flag prepends line numbers only to non-blank lines.

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -b
- stdin:
  first


  second
- env: []

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: |
       1	first


       2	second
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd006-cat](../software-requirements/srd006-cat.md) [R2.2](../software-requirements/srd006-cat.md#r22)
- [srd006-cat](../software-requirements/srd006-cat.md) [R2.4](../software-requirements/srd006-cat.md#r24)

<!-- case: cat_squeeze_blanks -->
### cat_squeeze_blanks

-s collapses consecutive blank lines to one.

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -s
- stdin:
  a



  b
- env: []

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout:
  a

  b
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd006-cat](../software-requirements/srd006-cat.md) [R3.1](../software-requirements/srd006-cat.md#r31)

<!-- case: cat_show_nonprinting -->
### cat_show_nonprinting

-v displays non-printing characters with caret and M- notation.

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -v
- stdin: \x01\x09\x1b\x7f\x80\xff
- env: []

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: ^A\x09^[^?M-^@M-^?
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd006-cat](../software-requirements/srd006-cat.md) [R4.1](../software-requirements/srd006-cat.md#r41)
- [srd006-cat](../software-requirements/srd006-cat.md) [R4.2](../software-requirements/srd006-cat.md#r42)

<!-- case: cat_show_ends -->
### cat_show_ends

-E appends "$" before each newline.

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -E
- stdin:
  line one
  line two
- env: []

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout:
  line one$
  line two$
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd006-cat](../software-requirements/srd006-cat.md) [R4.3](../software-requirements/srd006-cat.md#r43)

<!-- case: cat_show_tabs -->
### cat_show_tabs

-T displays tabs as "^I".

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -T
- stdin: col1\tcol2\tcol3
- env: []

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: col1^Icol2^Icol3
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd006-cat](../software-requirements/srd006-cat.md) [R4.4](../software-requirements/srd006-cat.md#r44)

<!-- case: cat_show_all -->
### cat_show_all

-A is equivalent to -vET combined.

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -A
- stdin: \x01\thello
- env: []

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: ^A^Ihello$
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd006-cat](../software-requirements/srd006-cat.md) [R4.5](../software-requirements/srd006-cat.md#r45)

<!-- case: cat_flag_e -->
### cat_flag_e

-e is equivalent to -vE (show non-printing and show ends).

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -e
- stdin: \x01hello
- env: []

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: ^Ahello$
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd006-cat](../software-requirements/srd006-cat.md) [R4.6](../software-requirements/srd006-cat.md#r46)

<!-- case: cat_flag_t -->
### cat_flag_t

-t is equivalent to -vT (show non-printing and show tabs).

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -t
- stdin: \x01\thello
- env: []

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: ^A^Ihello
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd006-cat](../software-requirements/srd006-cat.md) [R4.7](../software-requirements/srd006-cat.md#r47)

<!-- case: cat_flag_u_accepted -->
### cat_flag_u_accepted

-u flag is accepted without error, output unchanged from default.

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -u
- stdin: test
- env: []

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: test
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd006-cat](../software-requirements/srd006-cat.md) [R4.8](../software-requirements/srd006-cat.md#r48)

<!-- case: cat_combined_ns -->
### cat_combined_ns

-n -s combined; squeeze applied before numbering.

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -n
  1. -s
- stdin:
  a



  b
- env: []

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: |
       1	a
       2	
       3	b
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd006-cat](../software-requirements/srd006-cat.md) [R3.3](../software-requirements/srd006-cat.md#r33)
- [srd006-cat](../software-requirements/srd006-cat.md) [R4.9](../software-requirements/srd006-cat.md#r49)

<!-- case: cat_multiple_files -->
### cat_multiple_files

Two files concatenated with no separator between them. Setup: file1.txt contains "aaa\n", file2.txt contains "bbb\n"

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. file1.txt
  1. file2.txt
- stdin: null
- env: []

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout:
  aaa
  bbb
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd006-cat](../software-requirements/srd006-cat.md) [R1.1](../software-requirements/srd006-cat.md#r11)
- [srd006-cat](../software-requirements/srd006-cat.md) [R1.3](../software-requirements/srd006-cat.md#r13)

<!-- case: cat_stdin_dash -->
### cat_stdin_dash

"-" as a filename argument reads from stdin.

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. "-"
- stdin: from stdin
- env: []

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: from stdin
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd006-cat](../software-requirements/srd006-cat.md) [R1.2](../software-requirements/srd006-cat.md#r12)

<!-- case: cat_missing_file -->
### cat_missing_file

Non-existent file prints error to stderr, exits 1, continues processing. Setup: real.txt contains "data\n", nonexistent.txt does not exist

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. nonexistent.txt
  1. real.txt
- stdin: null
- env: []

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 1
- stdout: data
- stderr_contains: nonexistent.txt

<!-- field: traces -->
#### Traces

- [srd006-cat](../software-requirements/srd006-cat.md) [R5.2](../software-requirements/srd006-cat.md#r52)
