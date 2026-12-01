---
id: test-rel-03.0
title: "Test Suite: rel03.0 — wc specification and differential test"
release: rel03.0
---

<!-- field: traces -->
## Traces

- [rel03.0-uc001-wc](../use-cases/rel03.0-uc001-wc.md)
- [srd005-wc](../software-requirements/srd005-wc.md) [R1](../software-requirements/srd005-wc.md#r1---default-behavior-no-flags)
- [srd005-wc](../software-requirements/srd005-wc.md) [R2](../software-requirements/srd005-wc.md#r2---flag-behavior)
- [srd005-wc](../software-requirements/srd005-wc.md) [R3](../software-requirements/srd005-wc.md#r3---multi-file-output-and-column-alignment)
- [srd005-wc](../software-requirements/srd005-wc.md) [R4](../software-requirements/srd005-wc.md#r4---stdin-and-special-inputs)
- [srd005-wc](../software-requirements/srd005-wc.md) [R5](../software-requirements/srd005-wc.md#r5---locale-handling)
- [srd005-wc](../software-requirements/srd005-wc.md) [R6](../software-requirements/srd005-wc.md#r6---exit-codes)

<!-- field: preconditions -->
## Preconditions

- ./bin/wc exists (built via mage build).
- Reference binary gwc is installed via Homebrew (coreutils) and on PATH.
- Tests are run via go test ./cmd/wc/... which invokes RunDiffTests from pkg/testutils.
- All tests use LC_ALL=C to eliminate locale-dependent divergence.
- wc: no normalization is applied; wc output is deterministic integer counts.

<!-- field: test_cases -->
## Test cases

<!-- case: wc_default_three_lines -->
### wc_default_three_lines

Default flags (line, word, byte count) with three-line stdin.

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args: []
- stdin:
  foo
  bar baz
  qux
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout_structure: output contains "3"
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd005-wc](../software-requirements/srd005-wc.md) [R1.1](../software-requirements/srd005-wc.md#r11)
- [srd005-wc](../software-requirements/srd005-wc.md) [R1.2](../software-requirements/srd005-wc.md#r12)
- [srd005-wc](../software-requirements/srd005-wc.md) [R1.3](../software-requirements/srd005-wc.md#r13)

<!-- case: wc_lines_only -->
### wc_lines_only

-l flag counts newline characters only.

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -l
- stdin:
  one
  two
  three
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout_structure: output contains "3"
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd005-wc](../software-requirements/srd005-wc.md) [R2.1](../software-requirements/srd005-wc.md#r21)
- [srd005-wc](../software-requirements/srd005-wc.md) [R2.6](../software-requirements/srd005-wc.md#r26)

<!-- case: wc_words_only -->
### wc_words_only

-w flag counts words (maximal sequences of non-whitespace).

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -w
- stdin:
  hello world
  goodbye  cruel   world
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout_structure: output contains "5"
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd005-wc](../software-requirements/srd005-wc.md) [R2.2](../software-requirements/srd005-wc.md#r22)
- [srd005-wc](../software-requirements/srd005-wc.md) [R2.6](../software-requirements/srd005-wc.md#r26)

<!-- case: wc_bytes_only -->
### wc_bytes_only

-c flag counts bytes.

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -c
- stdin: abc
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout_structure: output contains "4"
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd005-wc](../software-requirements/srd005-wc.md) [R2.3](../software-requirements/srd005-wc.md#r23)

<!-- case: wc_chars_lc_c -->
### wc_chars_lc_c

-m with LC_ALL=C; character count equals byte count under C locale.

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -m
- stdin: hello
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout_structure: output contains "6"
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd005-wc](../software-requirements/srd005-wc.md) [R2.4](../software-requirements/srd005-wc.md#r24)
- [srd005-wc](../software-requirements/srd005-wc.md) [R5.1](../software-requirements/srd005-wc.md#r51)
- [srd005-wc](../software-requirements/srd005-wc.md) [R5.2](../software-requirements/srd005-wc.md#r52)

<!-- case: wc_max_line_length -->
### wc_max_line_length

-L flag reports the longest line length with tab expansion.

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -L
- stdin:
  short
  a much longer line here
  med
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout_structure: output contains "22"
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd005-wc](../software-requirements/srd005-wc.md) [R2.5](../software-requirements/srd005-wc.md#r25)

<!-- case: wc_combined_flags_order -->
### wc_combined_flags_order

Combined flags (-l -w -c) produce counts in fixed order (lines, words, bytes).

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -w
  1. -l
  1. -c
- stdin:
  one two
  three
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout_structure: counts in order lines, words, bytes regardless of flag order
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd005-wc](../software-requirements/srd005-wc.md) [R2.6](../software-requirements/srd005-wc.md#r26)

<!-- case: wc_multi_file_total -->
### wc_multi_file_total

Two files produce per-file lines and a total line with right-aligned columns. Setup: file1.txt contains "hello\nworld\n" (2 lines, 2 words, 12 bytes), file2.txt contains "foo bar baz\n" (1 line, 3 words, 12 bytes)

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
- stdout_structure: three lines — file1 counts, file2 counts, total with label "total"; columns right-aligned
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd005-wc](../software-requirements/srd005-wc.md) [R1.4](../software-requirements/srd005-wc.md#r14)
- [srd005-wc](../software-requirements/srd005-wc.md) [R3.1](../software-requirements/srd005-wc.md#r31)
- [srd005-wc](../software-requirements/srd005-wc.md) [R3.2](../software-requirements/srd005-wc.md#r32)

<!-- case: wc_total_only -->
### wc_total_only

--total=only with two files prints only the total line. Setup: file1.txt contains "a\n", file2.txt contains "b\nc\n"

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. --total=only
  1. file1.txt
  1. file2.txt
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout_structure: one line with summed counts and label "total"
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd005-wc](../software-requirements/srd005-wc.md) [R3.3](../software-requirements/srd005-wc.md#r33)

<!-- case: wc_total_never -->
### wc_total_never

--total=never with two files prints no total line. Setup: file1.txt contains "x\n", file2.txt contains "y\n"

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. --total=never
  1. file1.txt
  1. file2.txt
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout_structure: two lines (one per file), no total line
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd005-wc](../software-requirements/srd005-wc.md) [R3.3](../software-requirements/srd005-wc.md#r33)

<!-- case: wc_stdin_dash -->
### wc_stdin_dash

"-" as a filename argument reads from stdin.

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. "-"
- stdin: stdin content
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout_structure: one line of counts (no filename label for stdin dash)
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd005-wc](../software-requirements/srd005-wc.md) [R4.1](../software-requirements/srd005-wc.md#r41)

<!-- case: wc_empty_stdin -->
### wc_empty_stdin

Zero bytes of stdin produces "0 0 0" for default flags.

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
- stdout_structure: output contains "0"
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd005-wc](../software-requirements/srd005-wc.md) [R4.3](../software-requirements/srd005-wc.md#r43)

<!-- case: wc_missing_file -->
### wc_missing_file

Non-existent file prints error to stderr, exits 1, processes remaining files. Setup: real.txt contains "data\n", nonexistent.txt does not exist

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. nonexistent.txt
  1. real.txt
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 1
- stdout_structure: counts for real.txt and a total line are printed
- stderr_contains: nonexistent.txt

<!-- field: traces -->
#### Traces

- [srd005-wc](../software-requirements/srd005-wc.md) [R6.2](../software-requirements/srd005-wc.md#r62)
