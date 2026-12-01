---
id: test-rel-02.0
title: "Test Suite: rel02.0 — trivial utilities (true, false, yes, basename, dirname)"
release: rel02.0
---

<!-- field: traces -->
## Traces

- [rel02.0-uc001-true](../use-cases/rel02.0-uc001-true.md)
- [rel02.0-uc002-false](../use-cases/rel02.0-uc002-false.md)
- [rel02.0-uc003-yes](../use-cases/rel02.0-uc003-yes.md)
- [rel02.0-uc004-basename](../use-cases/rel02.0-uc004-basename.md)
- [rel02.0-uc005-dirname](../use-cases/rel02.0-uc005-dirname.md)
- [srd013-true](../software-requirements/srd013-true.md) [R1](../software-requirements/srd013-true.md#r1---core-behavior)
- [srd013-true](../software-requirements/srd013-true.md) [R2](../software-requirements/srd013-true.md#r2---help-and-version-output)
- [srd013-true](../software-requirements/srd013-true.md) [R3](../software-requirements/srd013-true.md#r3---exit-codes)
- [srd013-true](../software-requirements/srd013-true.md) [R4](../software-requirements/srd013-true.md#r4---differential-testing)
- [srd014-false](../software-requirements/srd014-false.md) [R1](../software-requirements/srd014-false.md#r1---core-behavior)
- [srd014-false](../software-requirements/srd014-false.md) [R2](../software-requirements/srd014-false.md#r2---help-and-version-output)
- [srd014-false](../software-requirements/srd014-false.md) [R3](../software-requirements/srd014-false.md#r3---exit-codes)
- [srd014-false](../software-requirements/srd014-false.md) [R4](../software-requirements/srd014-false.md#r4---differential-testing)
- [srd012-yes](../software-requirements/srd012-yes.md) [R1](../software-requirements/srd012-yes.md#r1---core-output-behavior)
- [srd012-yes](../software-requirements/srd012-yes.md) [R2](../software-requirements/srd012-yes.md#r2---output-buffering-and-performance)
- [srd012-yes](../software-requirements/srd012-yes.md) [R3](../software-requirements/srd012-yes.md#r3---exit-codes-and-signal-handling)
- [srd012-yes](../software-requirements/srd012-yes.md) [R4](../software-requirements/srd012-yes.md#r4---differential-testing)
- [srd015-basename](../software-requirements/srd015-basename.md) [R1](../software-requirements/srd015-basename.md#r1---single-argument-mode-default)
- [srd015-basename](../software-requirements/srd015-basename.md) [R2](../software-requirements/srd015-basename.md#r2---multi-argument-mode--a---multiple)
- [srd015-basename](../software-requirements/srd015-basename.md) [R3](../software-requirements/srd015-basename.md#r3---output-formatting-and-exit-codes)
- [srd015-basename](../software-requirements/srd015-basename.md) [R4](../software-requirements/srd015-basename.md#r4---differential-testing)
- [srd016-dirname](../software-requirements/srd016-dirname.md) [R1](../software-requirements/srd016-dirname.md#r1---core-path-stripping-behavior)
- [srd016-dirname](../software-requirements/srd016-dirname.md) [R2](../software-requirements/srd016-dirname.md#r2---output-formatting)
- [srd016-dirname](../software-requirements/srd016-dirname.md) [R3](../software-requirements/srd016-dirname.md#r3---exit-codes-and-error-handling)
- [srd016-dirname](../software-requirements/srd016-dirname.md) [R4](../software-requirements/srd016-dirname.md#r4---differential-testing)

<!-- field: preconditions -->
## Preconditions

- All binaries exist in ./bin/ (built via mage build).
- Reference binaries gtrue, gfalse, gyes, gbasename, gdirname are installed via Homebrew (coreutils) and on PATH.
- Tests are run via go test ./cmd/<utility>/... which invokes RunDiffTests from pkg/testutils.
- All tests use LC_ALL=C to eliminate locale-dependent divergence.
- yes tests pipe output through 'head -n N' to capture a finite number of lines.

<!-- field: test_cases -->
## Test cases

<!-- case: true_no_args -->
### true_no_args

Invoke true with no arguments; expect exit 0, no output.

<!-- field: family -->
#### Family

true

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

- [srd013-true](../software-requirements/srd013-true.md) [R1.1](../software-requirements/srd013-true.md#r11)

<!-- case: true_arbitrary_args -->
### true_arbitrary_args

Invoke true with arbitrary arguments; expect exit 0, no output.

<!-- field: family -->
#### Family

true

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. foo
  1. bar
  1. --baz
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

- [srd013-true](../software-requirements/srd013-true.md) [R1.2](../software-requirements/srd013-true.md#r12)

<!-- case: false_no_args -->
### false_no_args

Invoke false with no arguments; expect exit 1, no output.

<!-- field: family -->
#### Family

false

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

- exit_code: 1
- stdout: ""
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd014-false](../software-requirements/srd014-false.md) [R1.1](../software-requirements/srd014-false.md#r11)

<!-- case: false_arbitrary_args -->
### false_arbitrary_args

Invoke false with arbitrary arguments; expect exit 1, no output.

<!-- field: family -->
#### Family

false

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. foo
  1. bar
  1. --baz
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 1
- stdout: ""
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd014-false](../software-requirements/srd014-false.md) [R1.2](../software-requirements/srd014-false.md#r12)

<!-- case: yes_default_output -->
### yes_default_output

yes with no arguments piped through head -n 5; expect 5 lines of 'y'.

<!-- field: family -->
#### Family

yes

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args: []
- stdin: ""
- env:
  1. LC_ALL=C
- pipe_through: head -n 5

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout:
  y
  y
  y
  y
  y
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd012-yes](../software-requirements/srd012-yes.md) [R1.1](../software-requirements/srd012-yes.md#r11)

<!-- case: yes_single_arg -->
### yes_single_arg

yes hello piped through head -n 3; expect 3 lines of 'hello'.

<!-- field: family -->
#### Family

yes

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. hello
- stdin: ""
- env:
  1. LC_ALL=C
- pipe_through: head -n 3

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout:
  hello
  hello
  hello
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd012-yes](../software-requirements/srd012-yes.md) [R1.2](../software-requirements/srd012-yes.md#r12)

<!-- case: yes_multi_arg -->
### yes_multi_arg

yes hello world piped through head -n 2; expect 2 lines of 'hello world'.

<!-- field: family -->
#### Family

yes

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. hello
  1. world
- stdin: ""
- env:
  1. LC_ALL=C
- pipe_through: head -n 2

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout:
  hello world
  hello world
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd012-yes](../software-requirements/srd012-yes.md) [R1.2](../software-requirements/srd012-yes.md#r12)

<!-- case: yes_double_dash_separator -->
### yes_double_dash_separator

yes -- --help piped through head -n 1; expect '--help'.

<!-- field: family -->
#### Family

yes

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. --
  1. --help
- stdin: ""
- env:
  1. LC_ALL=C
- pipe_through: head -n 1

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: --help
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd012-yes](../software-requirements/srd012-yes.md) [R1.3](../software-requirements/srd012-yes.md#r13)

<!-- case: basename_simple_path -->
### basename_simple_path

basename /usr/bin/sort; expect 'sort'.

<!-- field: family -->
#### Family

basename

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. /usr/bin/sort
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: sort
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd015-basename](../software-requirements/srd015-basename.md) [R1.1](../software-requirements/srd015-basename.md#r11)

<!-- case: basename_suffix_removal -->
### basename_suffix_removal

basename include/stdio.h .h; expect 'stdio'.

<!-- field: family -->
#### Family

basename

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. include/stdio.h
  1. .h
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: stdio
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd015-basename](../software-requirements/srd015-basename.md) [R1.2](../software-requirements/srd015-basename.md#r12)

<!-- case: basename_trailing_slashes -->
### basename_trailing_slashes

basename /usr/bin/sort///; expect 'sort' (trailing slashes stripped).

<!-- field: family -->
#### Family

basename

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. /usr/bin/sort///
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: sort
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd015-basename](../software-requirements/srd015-basename.md) [R1.3](../software-requirements/srd015-basename.md#r13)

<!-- case: basename_root_path -->
### basename_root_path

basename /; expect '/'.

<!-- field: family -->
#### Family

basename

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. /
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: /
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd015-basename](../software-requirements/srd015-basename.md) [R1.4](../software-requirements/srd015-basename.md#r14)

<!-- case: basename_empty_string -->
### basename_empty_string

basename ''; expect empty line.

<!-- field: family -->
#### Family

basename

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. ""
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

- [srd015-basename](../software-requirements/srd015-basename.md) [R1.5](../software-requirements/srd015-basename.md#r15)

<!-- case: basename_multi_argument_mode -->
### basename_multi_argument_mode

basename -a /usr/bin/sort /usr/bin/cat; expect 'sort' and 'cat' on separate lines.

<!-- field: family -->
#### Family

basename

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -a
  1. /usr/bin/sort
  1. /usr/bin/cat
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout:
  sort
  cat
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd015-basename](../software-requirements/srd015-basename.md) [R2.1](../software-requirements/srd015-basename.md#r21)

<!-- case: basename_suffix_mode -->
### basename_suffix_mode

basename -s .h include/stdio.h include/stdlib.h; expect 'stdio' and 'stdlib'.

<!-- field: family -->
#### Family

basename

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -s
  1. .h
  1. include/stdio.h
  1. include/stdlib.h
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout:
  stdio
  stdlib
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd015-basename](../software-requirements/srd015-basename.md) [R2.2](../software-requirements/srd015-basename.md#r22)

<!-- case: basename_nul_delimited -->
### basename_nul_delimited

basename -z /usr/bin/sort; expect 'sort' followed by NUL byte instead of newline.

<!-- field: family -->
#### Family

basename

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -z
  1. /usr/bin/sort
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: "sort\u0000"
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd015-basename](../software-requirements/srd015-basename.md) [R3.1](../software-requirements/srd015-basename.md#r31)

<!-- case: dirname_simple_path -->
### dirname_simple_path

dirname /usr/bin/sort; expect '/usr/bin'.

<!-- field: family -->
#### Family

dirname

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. /usr/bin/sort
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: /usr/bin
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd016-dirname](../software-requirements/srd016-dirname.md) [R1.1](../software-requirements/srd016-dirname.md#r11)

<!-- case: dirname_no_directory -->
### dirname_no_directory

dirname stdio.h; expect '.' (current directory).

<!-- field: family -->
#### Family

dirname

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. stdio.h
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: .
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd016-dirname](../software-requirements/srd016-dirname.md) [R1.2](../software-requirements/srd016-dirname.md#r12)

<!-- case: dirname_root_path -->
### dirname_root_path

dirname /; expect '/'.

<!-- field: family -->
#### Family

dirname

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. /
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: /
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd016-dirname](../software-requirements/srd016-dirname.md) [R1.3](../software-requirements/srd016-dirname.md#r13)

<!-- case: dirname_trailing_slashes -->
### dirname_trailing_slashes

dirname /usr/bin/; expect '/usr' (trailing slash stripped before processing).

<!-- field: family -->
#### Family

dirname

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. /usr/bin/
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: /usr
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd016-dirname](../software-requirements/srd016-dirname.md) [R1.1](../software-requirements/srd016-dirname.md#r11)
- [srd016-dirname](../software-requirements/srd016-dirname.md) [R1.4](../software-requirements/srd016-dirname.md#r14)

<!-- case: dirname_dot_path -->
### dirname_dot_path

dirname .; expect '.'.

<!-- field: family -->
#### Family

dirname

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. .
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: .
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd016-dirname](../software-requirements/srd016-dirname.md) [R1.2](../software-requirements/srd016-dirname.md#r12)

<!-- case: dirname_dotdot_path -->
### dirname_dotdot_path

dirname ..; expect '.'.

<!-- field: family -->
#### Family

dirname

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. ..
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: .
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd016-dirname](../software-requirements/srd016-dirname.md) [R1.2](../software-requirements/srd016-dirname.md#r12)

<!-- case: dirname_multiple_args -->
### dirname_multiple_args

dirname dir1/file dir2/file; expect 'dir1' and 'dir2' on separate lines.

<!-- field: family -->
#### Family

dirname

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. dir1/file
  1. dir2/file
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout:
  dir1
  dir2
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd016-dirname](../software-requirements/srd016-dirname.md) [R1.5](../software-requirements/srd016-dirname.md#r15)

<!-- case: dirname_nul_delimited -->
### dirname_nul_delimited

dirname -z /usr/bin/sort; expect '/usr/bin' followed by NUL byte.

<!-- field: family -->
#### Family

dirname

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -z
  1. /usr/bin/sort
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: "/usr/bin\u0000"
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd016-dirname](../software-requirements/srd016-dirname.md) [R2.1](../software-requirements/srd016-dirname.md#r21)

<!-- case: dirname_no_args_error -->
### dirname_no_args_error

dirname with no arguments; expect exit 1 and error message on stderr.

<!-- field: family -->
#### Family

dirname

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

- exit_code: 1
- stdout: ""
- stderr: non-empty error message

<!-- field: traces -->
#### Traces

- [srd016-dirname](../software-requirements/srd016-dirname.md) [R3.2](../software-requirements/srd016-dirname.md#r32)
