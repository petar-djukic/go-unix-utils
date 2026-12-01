---
id: test-rel-05.0
title: "Test Suite: rel05.0 — echo, tac, nl, fold"
release: rel05.0
---

<!-- field: traces -->
## Traces

- [rel05.0-uc001-echo](../use-cases/rel05.0-uc001-echo.md)
- [rel05.0-uc002-tac](../use-cases/rel05.0-uc002-tac.md)
- [rel05.0-uc003-nl](../use-cases/rel05.0-uc003-nl.md)
- [rel05.0-uc004-fold](../use-cases/rel05.0-uc004-fold.md)
- [srd020-echo](../software-requirements/srd020-echo.md) [R1](../software-requirements/srd020-echo.md#r1---core-output-behavior)
- [srd020-echo](../software-requirements/srd020-echo.md) [R2](../software-requirements/srd020-echo.md#r2---escape-sequence-interpretation--e--e)
- [srd020-echo](../software-requirements/srd020-echo.md) [R3](../software-requirements/srd020-echo.md#r3---exit-codes-and-sigpipe)
- [srd021-tac](../software-requirements/srd021-tac.md) [R1](../software-requirements/srd021-tac.md#r1---core-reversal-behavior)
- [srd021-tac](../software-requirements/srd021-tac.md) [R2](../software-requirements/srd021-tac.md#r2---separator-options--s--b--r)
- [srd021-tac](../software-requirements/srd021-tac.md) [R3](../software-requirements/srd021-tac.md#r3---exit-codes-and-sigpipe)
- [srd022-nl](../software-requirements/srd022-nl.md) [R1](../software-requirements/srd022-nl.md#r1---default-line-numbering)
- [srd022-nl](../software-requirements/srd022-nl.md) [R2](../software-requirements/srd022-nl.md#r2---numbering-style-flags--b--h--f)
- [srd022-nl](../software-requirements/srd022-nl.md) [R3](../software-requirements/srd022-nl.md#r3---format-and-numbering-options--n--w--s--v--i--l)
- [srd022-nl](../software-requirements/srd022-nl.md) [R4](../software-requirements/srd022-nl.md#r4---section-delimiters-and-page-reset--d--p--l)
- [srd023-fold](../software-requirements/srd023-fold.md) [R1](../software-requirements/srd023-fold.md#r1---core-line-wrapping)
- [srd023-fold](../software-requirements/srd023-fold.md) [R2](../software-requirements/srd023-fold.md#r2---width-and-byte-mode-flags--w--b)
- [srd023-fold](../software-requirements/srd023-fold.md) [R3](../software-requirements/srd023-fold.md#r3---space-break-mode--s)

<!-- field: preconditions -->
## Preconditions

- ./bin/echo, ./bin/tac, ./bin/nl, and ./bin/fold exist (built via mage build).
- Reference binaries gecho, gtac, gnl, and gfold are installed via Homebrew (coreutils) and on PATH.
- Tests are run via go test ./cmd/echo/... ./cmd/tac/... ./cmd/nl/... ./cmd/fold/... which invoke RunDiffTests from pkg/testutils.
- All tests use LC_ALL=C to eliminate locale-dependent divergence.
- No normalization is applied; all outputs are compared byte-for-byte.

<!-- field: test_cases -->
## Test cases

<!-- case: echo_default_output -->
### echo_default_output

No flags; arguments joined with spaces, followed by newline.

<!-- field: family -->
#### Family

echo

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. hello
  1. world
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: hello world
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd020-echo](../software-requirements/srd020-echo.md) [R1.1](../software-requirements/srd020-echo.md#r11)

<!-- case: echo_no_args -->
### echo_no_args

No arguments; outputs only a newline.

<!-- field: family -->
#### Family

echo

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args: []
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: ""
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd020-echo](../software-requirements/srd020-echo.md) [R1.2](../software-requirements/srd020-echo.md#r12)

<!-- case: echo_suppress_newline -->
### echo_suppress_newline

-n flag suppresses trailing newline.

<!-- field: family -->
#### Family

echo

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -n
  1. hello
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: hello
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd020-echo](../software-requirements/srd020-echo.md) [R1.3](../software-requirements/srd020-echo.md#r13)

<!-- case: echo_escape_tab -->
### echo_escape_tab

-e interprets \\t as a horizontal tab.

<!-- field: family -->
#### Family

echo

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -e
  1. col1\tcol2
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: col1	col2
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd020-echo](../software-requirements/srd020-echo.md) [R2.1](../software-requirements/srd020-echo.md#r21)

<!-- case: echo_escape_newline -->
### echo_escape_newline

-e interprets \\n as an embedded newline.

<!-- field: family -->
#### Family

echo

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -e
  1. line1\nline2
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout:
  line1
  line2
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd020-echo](../software-requirements/srd020-echo.md) [R2.1](../software-requirements/srd020-echo.md#r21)

<!-- case: echo_escape_c_terminates -->
### echo_escape_c_terminates

-e with \\c terminates output at that point; no trailing newline.

<!-- field: family -->
#### Family

echo

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -e
  1. before\cafter
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: before
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd020-echo](../software-requirements/srd020-echo.md) [R2.2](../software-requirements/srd020-echo.md#r22)

<!-- case: echo_no_escape_default -->
### echo_no_escape_default

Without -e, backslash sequences are literal.

<!-- field: family -->
#### Family

echo

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. a\tb
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: a\tb
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd020-echo](../software-requirements/srd020-echo.md) [R2.3](../software-requirements/srd020-echo.md#r23)

<!-- case: echo_combined_n_e -->
### echo_combined_n_e

-n -e combined; escape sequences processed and no trailing newline.

<!-- field: family -->
#### Family

echo

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -n
  1. -e
  1. x\ty
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: x	y
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd020-echo](../software-requirements/srd020-echo.md) [R1.3](../software-requirements/srd020-echo.md#r13)
- [srd020-echo](../software-requirements/srd020-echo.md) [R2.1](../software-requirements/srd020-echo.md#r21)

<!-- case: tac_default_reversal -->
### tac_default_reversal

Lines reversed; trailing newline preserved.

<!-- field: family -->
#### Family

tac

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args: []
- stdin:
  alpha
  beta
  gamma
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout:
  gamma
  beta
  alpha
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd021-tac](../software-requirements/srd021-tac.md) [R1.1](../software-requirements/srd021-tac.md#r11)
- [srd021-tac](../software-requirements/srd021-tac.md) [R1.2](../software-requirements/srd021-tac.md#r12)

<!-- case: tac_no_trailing_newline -->
### tac_no_trailing_newline

Input without trailing newline; last line (now first) has no newline.

<!-- field: family -->
#### Family

tac

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args: []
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
  c
  b
  a
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd021-tac](../software-requirements/srd021-tac.md) [R1.2](../software-requirements/srd021-tac.md#r12)

<!-- case: tac_custom_separator -->
### tac_custom_separator

-s ':' splits on colon; records reversed with colon separator after each.

<!-- field: family -->
#### Family

tac

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -s
  1. ":"
- stdin: "a:b:c:"
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: "c:b:a:"
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd021-tac](../software-requirements/srd021-tac.md) [R2.1](../software-requirements/srd021-tac.md#r21)

<!-- case: tac_before_flag -->
### tac_before_flag

-b places separator before each record.

<!-- field: family -->
#### Family

tac

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -b
  1. -s
  1. ":"
- stdin: :a:b:c
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: :c:b:a
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd021-tac](../software-requirements/srd021-tac.md) [R2.2](../software-requirements/srd021-tac.md#r22)

<!-- case: tac_single_line -->
### tac_single_line

Single line input reverses to itself.

<!-- field: family -->
#### Family

tac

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

- [srd021-tac](../software-requirements/srd021-tac.md) [R1.1](../software-requirements/srd021-tac.md#r11)

<!-- case: nl_default_body_numbering -->
### nl_default_body_numbering

Default mode numbers non-empty body lines only; empty lines pass through unnumbered.

<!-- field: family -->
#### Family

nl

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args: []
- stdin:
  first

  second
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: |
       1	first

       2	second
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd022-nl](../software-requirements/srd022-nl.md) [R1.1](../software-requirements/srd022-nl.md#r11)
- [srd022-nl](../software-requirements/srd022-nl.md) [R1.2](../software-requirements/srd022-nl.md#r12)

<!-- case: nl_number_all_lines -->
### nl_number_all_lines

-b a numbers every line including empty lines.

<!-- field: family -->
#### Family

nl

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -b
  1. a
- stdin:
  x

  y
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: |
       1	x
       2	
       3	y
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd022-nl](../software-requirements/srd022-nl.md) [R2.1](../software-requirements/srd022-nl.md#r21)

<!-- case: nl_format_ln_width_3_separator -->
### nl_format_ln_width_3_separator

-n ln -w 3 -s ': ' uses left-justified 3-char field with custom separator.

<!-- field: family -->
#### Family

nl

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -n
  1. ln
  1. -w
  1. "3"
  1. -s
  1. ": "
- stdin:
  a
  b
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout:
  1  : a
  2  : b
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd022-nl](../software-requirements/srd022-nl.md) [R3.1](../software-requirements/srd022-nl.md#r31)
- [srd022-nl](../software-requirements/srd022-nl.md) [R3.2](../software-requirements/srd022-nl.md#r32)
- [srd022-nl](../software-requirements/srd022-nl.md) [R3.3](../software-requirements/srd022-nl.md#r33)

<!-- case: nl_start_and_increment -->
### nl_start_and_increment

-v 10 -i 5 starts at 10 and increments by 5.

<!-- field: family -->
#### Family

nl

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -v
  1. "10"
  1. -i
  1. "5"
- stdin:
  p
  q
  r
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: |
      10	p
      15	q
      20	r
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd022-nl](../software-requirements/srd022-nl.md) [R3.4](../software-requirements/srd022-nl.md#r34)

<!-- case: nl_section_delimiters -->
### nl_section_delimiters

Section delimiter lines consumed; header numbered with -h a.

<!-- field: family -->
#### Family

nl

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -h
  1. a
- stdin:
  \:\:\:
  header line
  \:\:
  body line
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: |
       1	header line
       1	body line
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd022-nl](../software-requirements/srd022-nl.md) [R4.1](../software-requirements/srd022-nl.md#r41)
- [srd022-nl](../software-requirements/srd022-nl.md) [R4.2](../software-requirements/srd022-nl.md#r42)

<!-- case: fold_default_width_80 -->
### fold_default_width_80

Lines up to 80 characters pass through unchanged.

<!-- field: family -->
#### Family

fold

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args: []
- stdin: short line
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: short line
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd023-fold](../software-requirements/srd023-fold.md) [R1.2](../software-requirements/srd023-fold.md#r12)

<!-- case: fold_wrap_at_width -->
### fold_wrap_at_width

-w 4 wraps a 10-character string into segments of 4, 4, 2.

<!-- field: family -->
#### Family

fold

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -w
  1. "4"
- stdin: abcdefghij
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout:
  abcd
  efgh
  ij
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd023-fold](../software-requirements/srd023-fold.md) [R1.1](../software-requirements/srd023-fold.md#r11)
- [srd023-fold](../software-requirements/srd023-fold.md) [R1.3](../software-requirements/srd023-fold.md#r13)
- [srd023-fold](../software-requirements/srd023-fold.md) [R1.4](../software-requirements/srd023-fold.md#r14)

<!-- case: fold_space_break -->
### fold_space_break

-w 11 -s breaks at the last space within 11 columns.

<!-- field: family -->
#### Family

fold

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -w
  1. "11"
  1. -s
- stdin: hello world foo
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout:
  hello world
  foo
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd023-fold](../software-requirements/srd023-fold.md) [R3.1](../software-requirements/srd023-fold.md#r31)

<!-- case: fold_byte_mode -->
### fold_byte_mode

-b measures width in bytes; no tab-stop expansion.

<!-- field: family -->
#### Family

fold

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -b
  1. -w
  1. "4"
- stdin: abcde
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout:
  abcd
  e
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd023-fold](../software-requirements/srd023-fold.md) [R2.3](../software-requirements/srd023-fold.md#r23)

<!-- case: fold_tab_columns -->
### fold_tab_columns

Tab expands to tab stops for column counting; wrap accounts for tab width.

<!-- field: family -->
#### Family

fold

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -w
  1. "9"
- stdin: a	bcde
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout:
  a	bcd
  e
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd023-fold](../software-requirements/srd023-fold.md) [R2.2](../software-requirements/srd023-fold.md#r22)

<!-- case: fold_space_break_no_space -->
### fold_space_break_no_space

-s with no space in first W columns falls back to hard wrap.

<!-- field: family -->
#### Family

fold

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -w
  1. "4"
  1. -s
- stdin: abcdefgh
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout:
  abcd
  efgh
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd023-fold](../software-requirements/srd023-fold.md) [R3.2](../software-requirements/srd023-fold.md#r32)
