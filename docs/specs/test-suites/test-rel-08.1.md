---
id: test-rel-08.1
title: "Test Suite: rel08.1 — split, csplit, join, fmt, numfmt, od, printf"
release: rel08.1
---

<!-- field: traces -->
## Traces

- [rel08.1-uc001-split](../use-cases/rel08.1-uc001-split.md)
- [rel08.1-uc002-csplit](../use-cases/rel08.1-uc002-csplit.md)
- [rel08.1-uc003-join](../use-cases/rel08.1-uc003-join.md)
- [rel08.1-uc004-fmt](../use-cases/rel08.1-uc004-fmt.md)
- [rel08.1-uc005-numfmt](../use-cases/rel08.1-uc005-numfmt.md)
- [rel08.1-uc006-od](../use-cases/rel08.1-uc006-od.md)
- [rel08.1-uc007-printf](../use-cases/rel08.1-uc007-printf.md)
- [srd067-split](../software-requirements/srd067-split.md) [R1](../software-requirements/srd067-split.md#r1---default-behavior-and-line-based-splitting)
- [srd067-split](../software-requirements/srd067-split.md) [R2](../software-requirements/srd067-split.md#r2---byte-based-and-chunk-based-splitting)
- [srd067-split](../software-requirements/srd067-split.md) [R3](../software-requirements/srd067-split.md#r3---suffix-control-and-additional-options)
- [srd067-split](../software-requirements/srd067-split.md) [R4](../software-requirements/srd067-split.md#r4---exit-codes-and-differential-testing)
- [srd068-csplit](../software-requirements/srd068-csplit.md) [R1](../software-requirements/srd068-csplit.md#r1---pattern-based-splitting)
- [srd068-csplit](../software-requirements/srd068-csplit.md) [R2](../software-requirements/srd068-csplit.md#r2---repeat-counts-and-offset)
- [srd068-csplit](../software-requirements/srd068-csplit.md) [R3](../software-requirements/srd068-csplit.md#r3---output-control-and-prefix-options)
- [srd068-csplit](../software-requirements/srd068-csplit.md) [R4](../software-requirements/srd068-csplit.md#r4---exit-codes-and-differential-testing)
- [srd069-join](../software-requirements/srd069-join.md) [R1](../software-requirements/srd069-join.md#r1---default-join-behavior)
- [srd069-join](../software-requirements/srd069-join.md) [R2](../software-requirements/srd069-join.md#r2---field-selection-and-output-format)
- [srd069-join](../software-requirements/srd069-join.md) [R3](../software-requirements/srd069-join.md#r3---unpairable-lines-and-header-mode)
- [srd069-join](../software-requirements/srd069-join.md) [R4](../software-requirements/srd069-join.md#r4---exit-codes-and-differential-testing)
- [srd070-fmt](../software-requirements/srd070-fmt.md) [R1](../software-requirements/srd070-fmt.md#r1---default-formatting)
- [srd070-fmt](../software-requirements/srd070-fmt.md) [R2](../software-requirements/srd070-fmt.md#r2---blank-line-handling)
- [srd070-fmt](../software-requirements/srd070-fmt.md) [R3](../software-requirements/srd070-fmt.md#r3---indentation-preservation)
- [srd070-fmt](../software-requirements/srd070-fmt.md) [R4](../software-requirements/srd070-fmt.md#r4---file-and-stdin-input)
- [srd070-fmt](../software-requirements/srd070-fmt.md) [R5](../software-requirements/srd070-fmt.md#r5---width-control)
- [srd071-numfmt](../software-requirements/srd071-numfmt.md) [R1](../software-requirements/srd071-numfmt.md#r1---default-behavior-and-output-conversion)
- [srd071-numfmt](../software-requirements/srd071-numfmt.md) [R2](../software-requirements/srd071-numfmt.md#r2---format-control)
- [srd071-numfmt](../software-requirements/srd071-numfmt.md) [R3](../software-requirements/srd071-numfmt.md#r3---field-selection-and-header)
- [srd071-numfmt](../software-requirements/srd071-numfmt.md) [R4](../software-requirements/srd071-numfmt.md#r4---exit-codes-and-differential-testing)
- [srd072-od](../software-requirements/srd072-od.md) [R1](../software-requirements/srd072-od.md#r1---default-behavior-and-type-specifiers)
- [srd072-od](../software-requirements/srd072-od.md) [R2](../software-requirements/srd072-od.md#r2---address-format-and-byte-range)
- [srd072-od](../software-requirements/srd072-od.md) [R3](../software-requirements/srd072-od.md#r3---output-width-and-traditional-options)
- [srd072-od](../software-requirements/srd072-od.md) [R4](../software-requirements/srd072-od.md#r4---exit-codes-and-differential-testing)
- [srd073-printf](../software-requirements/srd073-printf.md) [R1](../software-requirements/srd073-printf.md#r1---format-string-and-conversion-specifiers)
- [srd073-printf](../software-requirements/srd073-printf.md) [R2](../software-requirements/srd073-printf.md#r2---width-precision-and-flags)
- [srd073-printf](../software-requirements/srd073-printf.md) [R3](../software-requirements/srd073-printf.md#r3---escape-sequences-and-argument-handling)
- [srd073-printf](../software-requirements/srd073-printf.md) [R4](../software-requirements/srd073-printf.md#r4---exit-codes-and-differential-testing)

<!-- field: preconditions -->
## Preconditions

- ./bin/split, ./bin/csplit, ./bin/join, ./bin/fmt, ./bin/numfmt, ./bin/od, and ./bin/printf exist (built via mage build).
- Reference binaries gsplit, gcsplit, gjoin, gfmt, gnumfmt, god, and gprintf are installed via Homebrew (coreutils) and on PATH.
- Tests are run via go test ./cmd/<utility>/... which invokes RunDiffTests from pkg/testutils.
- All tests use LC_ALL=C to eliminate locale-dependent divergence.
- split and csplit tests compare output file contents and exit codes.
- join tests use pre-sorted input files for deterministic comparison.
- fmt tests use fixed input text for deterministic paragraph formatting comparison.
- numfmt tests use fixed numeric inputs for deterministic conversion comparison.
- od tests use fixed binary inputs for deterministic dump comparison.
- printf tests use fixed format strings and arguments for deterministic output comparison.

<!-- field: test_cases -->
## Test cases

<!-- case: split_default_lines -->
### split_default_lines

seq 1 2500 | split; expect xaa (1000 lines), xab (1000 lines), xac (500 lines).

<!-- field: family -->
#### Family

split

<!-- field: expected_note -->
#### Expected note

Normalization: compare output file contents.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args: []
- stdin: seq 1 2500 output
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: ""
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd067-split](../software-requirements/srd067-split.md) [R1.1](../software-requirements/srd067-split.md#r11)
- [srd067-split](../software-requirements/srd067-split.md) [R1.4](../software-requirements/srd067-split.md#r14)

<!-- case: split_custom_lines -->
### split_custom_lines

seq 1 10 | split -l 3; expect 4 files (3+3+3+1 lines).

<!-- field: family -->
#### Family

split

<!-- field: expected_note -->
#### Expected note

Normalization: compare output file contents.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -l
  1. "3"
- stdin: seq 1 10 output
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: ""
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd067-split](../software-requirements/srd067-split.md) [R1.3](../software-requirements/srd067-split.md#r13)

<!-- case: split_bytes -->
### split_bytes

split -b 10 testfile; expect pieces of 10 bytes each.

<!-- field: family -->
#### Family

split

<!-- field: expected_note -->
#### Expected note

Normalization: compare output file contents.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -b
  1. "10"
- stdin: 20 bytes of input
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: ""
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd067-split](../software-requirements/srd067-split.md) [R2.1](../software-requirements/srd067-split.md#r21)

<!-- case: split_numeric_suffix -->
### split_numeric_suffix

split -d -a 3 input prefix_; expect prefix_000, prefix_001, etc.

<!-- field: family -->
#### Family

split

<!-- field: expected_note -->
#### Expected note

Normalization: compare output filenames and contents.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -d
  1. -a
  1. "3"
- stdin: multi-line input
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: ""
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd067-split](../software-requirements/srd067-split.md) [R3.1](../software-requirements/srd067-split.md#r31)
- [srd067-split](../software-requirements/srd067-split.md) [R3.2](../software-requirements/srd067-split.md#r32)

<!-- case: split_chunks -->
### split_chunks

split -n 3 testfile; expect 3 roughly equal pieces.

<!-- field: family -->
#### Family

split

<!-- field: expected_note -->
#### Expected note

Normalization: compare output file contents.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -n
  1. "3"
- stdin: input data for chunking
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: ""
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd067-split](../software-requirements/srd067-split.md) [R2.3](../software-requirements/srd067-split.md#r23)

<!-- case: csplit_regex_split -->
### csplit_regex_split

printf 'a\nb\nc\nd\n' | csplit - /c/; expect xx00 (a,b) and xx01 (c,d).

<!-- field: family -->
#### Family

csplit

<!-- field: expected_note -->
#### Expected note

Normalization: compare output file contents.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. "-"
  1. /c/
- stdin:
  a
  b
  c
  d
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: byte counts per piece
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd068-csplit](../software-requirements/srd068-csplit.md) [R1.2](../software-requirements/srd068-csplit.md#r12)
- [srd068-csplit](../software-requirements/srd068-csplit.md) [R3.1](../software-requirements/srd068-csplit.md#r31)

<!-- case: csplit_line_number -->
### csplit_line_number

seq 1 10 | csplit - 4 7; expect xx00 (1-3), xx01 (4-6), xx02 (7-10).

<!-- field: family -->
#### Family

csplit

<!-- field: expected_note -->
#### Expected note

Normalization: compare output file contents.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. "-"
  1. "4"
  1. "7"
- stdin: seq 1 10 output
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: byte counts per piece
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd068-csplit](../software-requirements/srd068-csplit.md) [R1.4](../software-requirements/srd068-csplit.md#r14)
- [srd068-csplit](../software-requirements/srd068-csplit.md) [R4.1](../software-requirements/srd068-csplit.md#r41)

<!-- case: csplit_repeat_star -->
### csplit_repeat_star

csplit input '/pattern/' '{*}'; repeat pattern to end of file.

<!-- field: family -->
#### Family

csplit

<!-- field: expected_note -->
#### Expected note

Normalization: compare output file contents.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. "-"
  1. /pattern/
  1. "{*}"
- stdin:
  line1
  pattern
  line2
  pattern
  line3
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: byte counts per piece
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd068-csplit](../software-requirements/srd068-csplit.md) [R2.2](../software-requirements/srd068-csplit.md#r22)

<!-- case: csplit_no_match -->
### csplit_no_match

csplit input '/nomatch/'; expect exit 1 with error.

<!-- field: family -->
#### Family

csplit

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. "-"
  1. /nomatch/
- stdin:
  a
  b
  c
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 1
- stdout: ""
- stderr: non-empty error message

<!-- field: traces -->
#### Traces

- [srd068-csplit](../software-requirements/srd068-csplit.md) [R2.4](../software-requirements/srd068-csplit.md#r24)
- [srd068-csplit](../software-requirements/srd068-csplit.md) [R4.2](../software-requirements/srd068-csplit.md#r42)

<!-- case: join_default -->
### join_default

join on default first field; matching lines joined.

<!-- field: family -->
#### Family

join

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
- stdout: joined lines
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd069-join](../software-requirements/srd069-join.md) [R1.1](../software-requirements/srd069-join.md#r11)
- [srd069-join](../software-requirements/srd069-join.md) [R1.2](../software-requirements/srd069-join.md#r12)

<!-- case: join_custom_field -->
### join_custom_field

join -t ',' -1 2 -2 1 file1 file2; join on specified fields with comma separator.

<!-- field: family -->
#### Family

join

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -t
  1. ","
  1. "-1"
  1. "2"
  1. "-2"
  1. "1"
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: joined lines with comma separator
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd069-join](../software-requirements/srd069-join.md) [R2.1](../software-requirements/srd069-join.md#r21)
- [srd069-join](../software-requirements/srd069-join.md) [R2.4](../software-requirements/srd069-join.md#r24)

<!-- case: join_unpairable -->
### join_unpairable

join -a 1 -e EMPTY -o 0,1.2,2.2 file1 file2; unpairable lines from file 1.

<!-- field: family -->
#### Family

join

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -a
  1. "1"
  1. -e
  1. EMPTY
  1. -o
  1. 0,1.2,2.2
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: joined and unpairable lines with EMPTY replacement
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd069-join](../software-requirements/srd069-join.md) [R2.3](../software-requirements/srd069-join.md#r23)
- [srd069-join](../software-requirements/srd069-join.md) [R3.1](../software-requirements/srd069-join.md#r31)
- [srd069-join](../software-requirements/srd069-join.md) [R3.3](../software-requirements/srd069-join.md#r33)

<!-- case: join_header -->
### join_header

join --header file1 file2; first line treated as header.

<!-- field: family -->
#### Family

join

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. --header
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: header line followed by joined data lines
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd069-join](../software-requirements/srd069-join.md) [R3.4](../software-requirements/srd069-join.md#r34)

<!-- case: fmt_default_width -->
### fmt_default_width

fmt on long paragraph; expect lines wrapped at 75 characters.

<!-- field: family -->
#### Family

fmt

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args: []
- stdin: a long paragraph of text that exceeds 75 characters in a single line and needs reformatting to fit within the default width
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: reformatted paragraph within 75 chars
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd070-fmt](../software-requirements/srd070-fmt.md) [R1.1](../software-requirements/srd070-fmt.md#r11)
- [srd070-fmt](../software-requirements/srd070-fmt.md) R1.4

<!-- case: fmt_custom_width -->
### fmt_custom_width

fmt -w 30 on text; expect lines wrapped at 30 characters.

<!-- field: family -->
#### Family

fmt

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -w
  1. "30"
- stdin: a line of text that exceeds thirty characters
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: reformatted text within 30 chars
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd070-fmt](../software-requirements/srd070-fmt.md) [R2.1](../software-requirements/srd070-fmt.md#r21)
- [srd070-fmt](../software-requirements/srd070-fmt.md) R2.3

<!-- case: fmt_split_only -->
### fmt_split_only

fmt -s on text with long and short lines; long lines split, short lines unchanged.

<!-- field: family -->
#### Family

fmt

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -s
- stdin:
  short
  a very long line that exceeds the default width and should be split into multiple lines
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: short line unchanged, long line split
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd070-fmt](../software-requirements/srd070-fmt.md) [R3.1](../software-requirements/srd070-fmt.md#r31)

<!-- case: fmt_paragraph_boundary -->
### fmt_paragraph_boundary

fmt on text with blank line; paragraphs formatted independently.

<!-- field: family -->
#### Family

fmt

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -w
  1. "40"
- stdin:
  first paragraph text

  second paragraph text
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: two paragraphs separated by blank line
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd070-fmt](../software-requirements/srd070-fmt.md) R1.2
- [srd070-fmt](../software-requirements/srd070-fmt.md) R1.3

<!-- case: numfmt_to_iec -->
### numfmt_to_iec

echo 1048576 | numfmt --to=iec; expect '1.0M'.

<!-- field: family -->
#### Family

numfmt

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. --to=iec
- stdin: "1048576"
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: 1.0M
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd071-numfmt](../software-requirements/srd071-numfmt.md) [R1.1](../software-requirements/srd071-numfmt.md#r11)
- [srd071-numfmt](../software-requirements/srd071-numfmt.md) [R1.4](../software-requirements/srd071-numfmt.md#r14)

<!-- case: numfmt_from_si -->
### numfmt_from_si

echo 1K | numfmt --from=si; expect '1000'.

<!-- field: family -->
#### Family

numfmt

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. --from=si
- stdin: 1K
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: "1000"
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd071-numfmt](../software-requirements/srd071-numfmt.md) [R1.2](../software-requirements/srd071-numfmt.md#r12)

<!-- case: numfmt_format_padding -->
### numfmt_format_padding

echo 1500000 | numfmt --to=si --padding=10; expect right-aligned output.

<!-- field: family -->
#### Family

numfmt

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. --to=si
  1. --padding=10
- stdin: "1500000"
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: right-aligned human-readable value
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd071-numfmt](../software-requirements/srd071-numfmt.md) [R1.1](../software-requirements/srd071-numfmt.md#r11)
- [srd071-numfmt](../software-requirements/srd071-numfmt.md) [R2.2](../software-requirements/srd071-numfmt.md#r22)

<!-- case: numfmt_header_field -->
### numfmt_header_field

numfmt --to=iec --header --field=2 on tabular input; header unchanged, field 2 converted.

<!-- field: family -->
#### Family

numfmt

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. --to=iec
  1. --header
  1. --field=2
- stdin:
  name size
  foo 1048576
  bar 2097152
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout:
  name size
  foo 1.0M
  bar 2.0M
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd071-numfmt](../software-requirements/srd071-numfmt.md) [R3.1](../software-requirements/srd071-numfmt.md#r31)
- [srd071-numfmt](../software-requirements/srd071-numfmt.md) [R3.3](../software-requirements/srd071-numfmt.md#r33)

<!-- case: numfmt_invalid_number -->
### numfmt_invalid_number

echo abc | numfmt --to=iec; expect exit 2 with error.

<!-- field: family -->
#### Family

numfmt

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. --to=iec
- stdin: abc
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 2
- stdout: ""
- stderr: non-empty error message

<!-- field: traces -->
#### Traces

- [srd071-numfmt](../software-requirements/srd071-numfmt.md) [R4.2](../software-requirements/srd071-numfmt.md#r42)

<!-- case: od_default_octal -->
### od_default_octal

printf '\x01\x02\x03\x04' | od; expect default octal 2-byte dump.

<!-- field: family -->
#### Family

od

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args: []
- stdin: \x01\x02\x03\x04
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: octal dump with offset
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd072-od](../software-requirements/srd072-od.md) [R1.1](../software-requirements/srd072-od.md#r11)
- [srd072-od](../software-requirements/srd072-od.md) [R1.4](../software-requirements/srd072-od.md#r14)
- [srd072-od](../software-requirements/srd072-od.md) [R2.4](../software-requirements/srd072-od.md#r24)

<!-- case: od_hex_format -->
### od_hex_format

printf 'hello' | od -A x -t x1; expect hex dump with hex addresses.

<!-- field: family -->
#### Family

od

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -A
  1. x
  1. -t
  1. x1
- stdin: hello
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: hex dump with hex address prefix
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd072-od](../software-requirements/srd072-od.md) [R1.2](../software-requirements/srd072-od.md#r12)
- [srd072-od](../software-requirements/srd072-od.md) [R2.1](../software-requirements/srd072-od.md#r21)

<!-- case: od_skip_and_limit -->
### od_skip_and_limit

printf 'hello world' | od -j 6 -N 5 -t c; dump only 'world'.

<!-- field: family -->
#### Family

od

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -j
  1. "6"
  1. -N
  1. "5"
  1. -t
  1. c
- stdin: hello world
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: character dump of 'world'
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd072-od](../software-requirements/srd072-od.md) [R1.2](../software-requirements/srd072-od.md#r12)
- [srd072-od](../software-requirements/srd072-od.md) [R2.2](../software-requirements/srd072-od.md#r22)
- [srd072-od](../software-requirements/srd072-od.md) [R2.3](../software-requirements/srd072-od.md#r23)

<!-- case: od_multiple_types -->
### od_multiple_types

od -t x1 -t c testfile; two format lines per block.

<!-- field: family -->
#### Family

od

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -t
  1. x1
  1. -t
  1. c
- stdin: abcd
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: hex line and char line per block
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd072-od](../software-requirements/srd072-od.md) [R1.3](../software-requirements/srd072-od.md#r13)

<!-- case: od_traditional_options -->
### od_traditional_options

printf 'AB' | od -x; expect hex 2-byte dump (traditional).

<!-- field: family -->
#### Family

od

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -x
- stdin: AB
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: hex 2-byte dump
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd072-od](../software-requirements/srd072-od.md) [R3.2](../software-requirements/srd072-od.md#r32)

<!-- case: printf_string_int -->
### printf_string_int

printf '%d %s\n' 42 hello; expect '42 hello'.

<!-- field: family -->
#### Family

printf

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. "%d %s\\n"
  1. "42"
  1. hello
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: 42 hello
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd073-printf](../software-requirements/srd073-printf.md) [R1.1](../software-requirements/srd073-printf.md#r11)
- [srd073-printf](../software-requirements/srd073-printf.md) [R1.2](../software-requirements/srd073-printf.md#r12)
- [srd073-printf](../software-requirements/srd073-printf.md) [R1.4](../software-requirements/srd073-printf.md#r14)

<!-- case: printf_float_format -->
### printf_float_format

printf '%010.2f\n' 3.14159; expect '0000003.14'.

<!-- field: family -->
#### Family

printf

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. "%010.2f\\n"
  1. "3.14159"
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: "0000003.14"
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd073-printf](../software-requirements/srd073-printf.md) [R1.3](../software-requirements/srd073-printf.md#r13)
- [srd073-printf](../software-requirements/srd073-printf.md) [R2.1](../software-requirements/srd073-printf.md#r21)
- [srd073-printf](../software-requirements/srd073-printf.md) [R2.2](../software-requirements/srd073-printf.md#r22)

<!-- case: printf_argument_recycling -->
### printf_argument_recycling

printf '%s\n' a b c; expect three lines by recycling format.

<!-- field: family -->
#### Family

printf

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. "%s\\n"
  1. a
  1. b
  1. c
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout:
  a
  b
  c
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd073-printf](../software-requirements/srd073-printf.md) [R1.4](../software-requirements/srd073-printf.md#r14)
- [srd073-printf](../software-requirements/srd073-printf.md) [R3.2](../software-requirements/srd073-printf.md#r32)

<!-- case: printf_char_value -->
### printf_char_value

printf '%d\n' '"A'; expect '65' (ASCII value of A).

<!-- field: family -->
#### Family

printf

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. "%d\\n"
  1. "\"A"
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: "65"
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd073-printf](../software-requirements/srd073-printf.md) [R1.2](../software-requirements/srd073-printf.md#r12)
- [srd073-printf](../software-requirements/srd073-printf.md) [R3.4](../software-requirements/srd073-printf.md#r34)

<!-- case: printf_hex_octal -->
### printf_hex_octal

printf '%x %o\n' 255 255; expect 'ff 377'.

<!-- field: family -->
#### Family

printf

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. "%x %o\\n"
  1. "255"
  1. "255"
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: ff 377
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd073-printf](../software-requirements/srd073-printf.md) [R1.2](../software-requirements/srd073-printf.md#r12)

<!-- case: printf_escape_sequences -->
### printf_escape_sequences

printf 'a\tb\n'; expect 'a<TAB>b<NEWLINE>'.

<!-- field: family -->
#### Family

printf

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. a\tb\n
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: a	b
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd073-printf](../software-requirements/srd073-printf.md) [R3.1](../software-requirements/srd073-printf.md#r31)
