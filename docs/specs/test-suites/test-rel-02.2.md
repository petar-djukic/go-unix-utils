---
id: test-rel-02.2
title: "Test Suite: rel02.2 — head and seq"
release: rel02.2
---

<!-- field: traces -->
## Traces

- [rel02.2-uc001-head](../use-cases/rel02.2-uc001-head.md)
- [rel02.2-uc002-seq](../use-cases/rel02.2-uc002-seq.md)
- [srd018-head](../software-requirements/srd018-head.md) [R1](../software-requirements/srd018-head.md#r1---line-count-mode-default-and--n)
- [srd018-head](../software-requirements/srd018-head.md) [R2](../software-requirements/srd018-head.md#r2---byte-count-mode--c)
- [srd018-head](../software-requirements/srd018-head.md) [R3](../software-requirements/srd018-head.md#r3---multi-file-output-and-headers)
- [srd018-head](../software-requirements/srd018-head.md) [R4](../software-requirements/srd018-head.md#r4---exit-codes-and-differential-testing)
- [srd019-seq](../software-requirements/srd019-seq.md) [R1](../software-requirements/srd019-seq.md#r1---argument-forms-and-sequence-generation)
- [srd019-seq](../software-requirements/srd019-seq.md) [R2](../software-requirements/srd019-seq.md#r2---output-formatting)
- [srd019-seq](../software-requirements/srd019-seq.md) [R3](../software-requirements/srd019-seq.md#r3---format-string--f-and-equal-width--w)
- [srd019-seq](../software-requirements/srd019-seq.md) [R4](../software-requirements/srd019-seq.md#r4---exit-codes-and-differential-testing)

<!-- field: preconditions -->
## Preconditions

- ./bin/head and ./bin/seq exist (built via mage build).
- Reference binaries ghead and gseq are installed via Homebrew (coreutils) and on PATH.
- Tests are run via go test ./cmd/<utility>/... which invokes RunDiffTests from pkg/testutils.
- All tests use LC_ALL=C to eliminate locale-dependent divergence.
- head: no output normalization is needed; head output is deterministic.
- seq: no output normalization is needed; seq output is deterministic.

<!-- field: test_cases -->
## Test cases

<!-- case: head_default_10_lines -->
### head_default_10_lines

head with no flags prints the first 10 lines of stdin.

<!-- field: family -->
#### Family

default line count

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args: []
- stdin:
  1
  2
  3
  4
  5
  6
  7
  8
  9
  10
  11
  12
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout:
  1
  2
  3
  4
  5
  6
  7
  8
  9
  10
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd018-head](../software-requirements/srd018-head.md) [R1.1](../software-requirements/srd018-head.md#r11)

<!-- case: head_n_5 -->
### head_n_5

head -n 5 prints the first 5 lines.

<!-- field: family -->
#### Family

explicit line count

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -n
  1. "5"
- stdin:
  1
  2
  3
  4
  5
  6
  7
  8
  9
  10
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout:
  1
  2
  3
  4
  5
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd018-head](../software-requirements/srd018-head.md) [R1.2](../software-requirements/srd018-head.md#r12)

<!-- case: head_n_negative_5 -->
### head_n_negative_5

head -n -5 prints all lines except the last 5.

<!-- field: family -->
#### Family

negative line count

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -n
  1. "-5"
- stdin:
  1
  2
  3
  4
  5
  6
  7
  8
  9
  10
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout:
  1
  2
  3
  4
  5
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd018-head](../software-requirements/srd018-head.md) [R1.3](../software-requirements/srd018-head.md#r13)

<!-- case: head_c_5 -->
### head_c_5

head -c 5 prints the first 5 bytes.

<!-- field: family -->
#### Family

byte count

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -c
  1. "5"
- stdin: abcdefghij
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: abcde
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd018-head](../software-requirements/srd018-head.md) [R2.1](../software-requirements/srd018-head.md#r21)

<!-- case: head_c_negative_100 -->
### head_c_negative_100

head -c -100 on short input produces no output (all bytes are within the last 100).

<!-- field: family -->
#### Family

negative byte count

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -c
  1. "-100"
- stdin: short
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: ""
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd018-head](../software-requirements/srd018-head.md) [R2.2](../software-requirements/srd018-head.md#r22)

<!-- case: head_c_negative_3 -->
### head_c_negative_3

head -c -3 prints all bytes except the last 3.

<!-- field: family -->
#### Family

negative byte count with sufficient input

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -c
  1. "-3"
- stdin: abcdefgh
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: abcde
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd018-head](../software-requirements/srd018-head.md) [R2.2](../software-requirements/srd018-head.md#r22)

<!-- case: head_stdin_dash -->
### head_stdin_dash

head with '-' as file argument reads from stdin.

<!-- field: family -->
#### Family

stdin with dash

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -n
  1. "2"
  1. "-"
- stdin:
  a
  b
  c
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout:
  a
  b
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd018-head](../software-requirements/srd018-head.md) [R1.4](../software-requirements/srd018-head.md#r14)

<!-- case: head_multi_file_headers -->
### head_multi_file_headers

head with two files prints headers '==> FILENAME <==' before each file's output. Setup: file1.txt contains '1\n2\n', file2.txt contains '3\n4\n'.

<!-- field: family -->
#### Family

multi-file headers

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
  ==> file1.txt <==
  1
  2

  ==> file2.txt <==
  3
  4
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd018-head](../software-requirements/srd018-head.md) [R3.1](../software-requirements/srd018-head.md#r31)

<!-- case: head_single_file_no_header -->
### head_single_file_no_header

head with a single file does not print a header. Setup: file.txt contains '1\n2\n3\n'.

<!-- field: family -->
#### Family

single file no header

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. file.txt
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout:
  1
  2
  3
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd018-head](../software-requirements/srd018-head.md) [R3.2](../software-requirements/srd018-head.md#r32)

<!-- case: head_quiet_multi_file -->
### head_quiet_multi_file

head -q suppresses headers even with multiple files. Setup: file1.txt contains '1\n', file2.txt contains '2\n'.

<!-- field: family -->
#### Family

quiet mode

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -q
  1. file1.txt
  1. file2.txt
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout:
  1
  2
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd018-head](../software-requirements/srd018-head.md) [R3.3](../software-requirements/srd018-head.md#r33)

<!-- case: head_verbose_single_file -->
### head_verbose_single_file

head -v prints a header even for a single file. Setup: file.txt contains 'data\n'.

<!-- field: family -->
#### Family

verbose mode

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -v
  1. file.txt
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout:
  ==> file.txt <==
  data
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd018-head](../software-requirements/srd018-head.md) [R3.4](../software-requirements/srd018-head.md#r34)

<!-- case: head_missing_file -->
### head_missing_file

head with a non-existent file prints error to stderr and exits 1. Setup: real.txt contains 'data\n', missing.txt does not exist.

<!-- field: family -->
#### Family

non-existent file error

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. missing.txt
  1. real.txt
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 1
- stdout_contains: data
- stderr_contains: missing.txt

<!-- field: traces -->
#### Traces

- [srd018-head](../software-requirements/srd018-head.md) [R3.5](../software-requirements/srd018-head.md#r35)
- [srd018-head](../software-requirements/srd018-head.md) [R4.2](../software-requirements/srd018-head.md#r42)

<!-- case: head_fewer_lines_than_n -->
### head_fewer_lines_than_n

head -n 100 on short input prints all available lines.

<!-- field: family -->
#### Family

fewer lines than requested

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -n
  1. "100"
- stdin:
  a
  b
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout:
  a
  b
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd018-head](../software-requirements/srd018-head.md) [R1.2](../software-requirements/srd018-head.md#r12)

<!-- case: head_empty_stdin -->
### head_empty_stdin

head on empty stdin produces no output.

<!-- field: family -->
#### Family

empty stdin

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args: []
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: ""
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd018-head](../software-requirements/srd018-head.md) [R1.1](../software-requirements/srd018-head.md#r11)

<!-- case: head_no_trailing_newline -->
### head_no_trailing_newline

head counts a final line without a trailing newline as a line.

<!-- field: family -->
#### Family

no trailing newline

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -n
  1. "2"
- stdin:
  a
  b
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout:
  a
  b
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd018-head](../software-requirements/srd018-head.md) [R1.5](../software-requirements/srd018-head.md#r15)

<!-- case: head_c_1K -->
### head_c_1K

head -c 1K prints the first 1024 bytes. Input is 2048 bytes of 'a'.

<!-- field: family -->
#### Family

byte count with suffix

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -c
  1. 1K
- stdin: 2048 bytes of 'a'
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: first 1024 bytes
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd018-head](../software-requirements/srd018-head.md) [R2.3](../software-requirements/srd018-head.md#r23)

<!-- case: seq_single_arg -->
### seq_single_arg

seq 5 prints lines 1 through 5.

<!-- field: family -->
#### Family

seq: single argument

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. "5"
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout:
  1
  2
  3
  4
  5
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd019-seq](../software-requirements/srd019-seq.md) [R1.1](../software-requirements/srd019-seq.md#r11)

<!-- case: seq_two_args -->
### seq_two_args

seq 2 5 prints lines 2 through 5.

<!-- field: family -->
#### Family

seq: two arguments

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. "2"
  1. "5"
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout:
  2
  3
  4
  5
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd019-seq](../software-requirements/srd019-seq.md) [R1.1](../software-requirements/srd019-seq.md#r11)

<!-- case: seq_three_args -->
### seq_three_args

seq 1 2 10 prints odd numbers 1 through 9.

<!-- field: family -->
#### Family

seq: three arguments

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. "1"
  1. "2"
  1. "10"
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout:
  1
  3
  5
  7
  9
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd019-seq](../software-requirements/srd019-seq.md) [R1.1](../software-requirements/srd019-seq.md#r11)
- [srd019-seq](../software-requirements/srd019-seq.md) [R1.2](../software-requirements/srd019-seq.md#r12)

<!-- case: seq_descending -->
### seq_descending

seq 5 -1 1 prints 5, 4, 3, 2, 1.

<!-- field: family -->
#### Family

seq: descending

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. "5"
  1. "-1"
  1. "1"
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout:
  5
  4
  3
  2
  1
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd019-seq](../software-requirements/srd019-seq.md) [R1.2](../software-requirements/srd019-seq.md#r12)

<!-- case: seq_first_equals_last -->
### seq_first_equals_last

seq 3 3 prints exactly one number.

<!-- field: family -->
#### Family

seq: first equals last

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. "3"
  1. "3"
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: "3"
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd019-seq](../software-requirements/srd019-seq.md) [R1.3](../software-requirements/srd019-seq.md#r13)

<!-- case: seq_empty_ascending -->
### seq_empty_ascending

seq 5 1 with default step 1 produces no output (FIRST > LAST).

<!-- field: family -->
#### Family

seq: empty sequence

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. "5"
  1. "1"
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: ""
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd019-seq](../software-requirements/srd019-seq.md) [R1.4](../software-requirements/srd019-seq.md#r14)
- [srd019-seq](../software-requirements/srd019-seq.md) [R4.1](../software-requirements/srd019-seq.md#r41)

<!-- case: seq_floating_point -->
### seq_floating_point

seq 0.1 0.1 0.5 prints floating-point sequence.

<!-- field: family -->
#### Family

seq: floating point

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. "0.1"
  1. "0.1"
  1. "0.5"
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout:
  0.1
  0.2
  0.3
  0.4
  0.5
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd019-seq](../software-requirements/srd019-seq.md) [R1.1](../software-requirements/srd019-seq.md#r11)
- [srd019-seq](../software-requirements/srd019-seq.md) [R2.3](../software-requirements/srd019-seq.md#r23)

<!-- case: seq_custom_separator -->
### seq_custom_separator

seq -s ', ' 1 3 prints '1, 2, 3' on one line.

<!-- field: family -->
#### Family

seq: custom separator

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -s
  1. ", "
  1. "1"
  1. "3"
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: 1, 2, 3
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd019-seq](../software-requirements/srd019-seq.md) [R2.2](../software-requirements/srd019-seq.md#r22)

<!-- case: seq_equal_width -->
### seq_equal_width

seq -w 8 12 prints zero-padded numbers 08 through 12.

<!-- field: family -->
#### Family

seq: equal width

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -w
  1. "8"
  1. "12"
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout:
  08
  09
  10
  11
  12
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd019-seq](../software-requirements/srd019-seq.md) [R3.3](../software-requirements/srd019-seq.md#r33)

<!-- case: seq_format_string -->
### seq_format_string

seq -f '%.2f' 1 3 prints numbers with two decimal places.

<!-- field: family -->
#### Family

seq: format string

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -f
  1. "%.2f"
  1. "1"
  1. "3"
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout:
  1.00
  2.00
  3.00
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd019-seq](../software-requirements/srd019-seq.md) [R3.1](../software-requirements/srd019-seq.md#r31)

<!-- case: seq_zero_step_error -->
### seq_zero_step_error

seq 1 0 5 exits 1 with error for zero step.

<!-- field: family -->
#### Family

seq: zero step error

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. "1"
  1. "0"
  1. "5"
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 1
- stdout: ""
- stderr_contains: zero

<!-- field: traces -->
#### Traces

- [srd019-seq](../software-requirements/srd019-seq.md) [R1.5](../software-requirements/srd019-seq.md#r15)
- [srd019-seq](../software-requirements/srd019-seq.md) [R4.2](../software-requirements/srd019-seq.md#r42)

<!-- case: seq_invalid_format_error -->
### seq_invalid_format_error

seq -f '%s' 1 3 exits 1 for invalid format specifier.

<!-- field: family -->
#### Family

seq: invalid format error

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -f
  1. "%s"
  1. "1"
  1. "3"
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 1
- stdout: ""
- stderr_contains: format

<!-- field: traces -->
#### Traces

- [srd019-seq](../software-requirements/srd019-seq.md) [R3.2](../software-requirements/srd019-seq.md#r32)
- [srd019-seq](../software-requirements/srd019-seq.md) [R4.2](../software-requirements/srd019-seq.md#r42)
