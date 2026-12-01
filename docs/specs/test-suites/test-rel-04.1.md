---
id: test-rel-04.1
title: "Test Suite: rel04.1 — path and terminal utilities (realpath, readlink, pwd, tty, logname)"
release: rel04.1
---

<!-- field: traces -->
## Traces

- [rel04.1-uc001-realpath](../use-cases/rel04.1-uc001-realpath.md)
- [rel04.1-uc002-readlink](../use-cases/rel04.1-uc002-readlink.md)
- [rel04.1-uc003-pwd](../use-cases/rel04.1-uc003-pwd.md)
- [rel04.1-uc004-tty](../use-cases/rel04.1-uc004-tty.md)
- [rel04.1-uc005-logname](../use-cases/rel04.1-uc005-logname.md)
- [srd049-realpath](../software-requirements/srd049-realpath.md) [R1](../software-requirements/srd049-realpath.md#r1---default-behavior-and-existence-modes)
- [srd049-realpath](../software-requirements/srd049-realpath.md) [R2](../software-requirements/srd049-realpath.md#r2---relative-path-output)
- [srd049-realpath](../software-requirements/srd049-realpath.md) [R3](../software-requirements/srd049-realpath.md#r3---error-handling)
- [srd049-realpath](../software-requirements/srd049-realpath.md) [R4](../software-requirements/srd049-realpath.md#r4---differential-testing)
- [srd050-readlink](../software-requirements/srd050-readlink.md) [R1](../software-requirements/srd050-readlink.md#r1---default-behavior-and-canonicalization)
- [srd050-readlink](../software-requirements/srd050-readlink.md) [R2](../software-requirements/srd050-readlink.md#r2---multiple-operands)
- [srd050-readlink](../software-requirements/srd050-readlink.md) [R3](../software-requirements/srd050-readlink.md#r3---error-handling)
- [srd050-readlink](../software-requirements/srd050-readlink.md) [R4](../software-requirements/srd050-readlink.md#r4---differential-testing)
- [srd051-pwd](../software-requirements/srd051-pwd.md) [R1](../software-requirements/srd051-pwd.md#r1---default-behavior-and-modes)
- [srd051-pwd](../software-requirements/srd051-pwd.md) [R2](../software-requirements/srd051-pwd.md#r2---error-handling)
- [srd051-pwd](../software-requirements/srd051-pwd.md) [R3](../software-requirements/srd051-pwd.md#r3---differential-testing)
- [srd052-tty](../software-requirements/srd052-tty.md) [R1](../software-requirements/srd052-tty.md#r1---default-behavior-and-silent-mode)
- [srd052-tty](../software-requirements/srd052-tty.md) [R2](../software-requirements/srd052-tty.md#r2---error-handling)
- [srd052-tty](../software-requirements/srd052-tty.md) [R3](../software-requirements/srd052-tty.md#r3---differential-testing)
- [srd053-logname](../software-requirements/srd053-logname.md) [R1](../software-requirements/srd053-logname.md#r1---default-behavior)
- [srd053-logname](../software-requirements/srd053-logname.md) [R2](../software-requirements/srd053-logname.md#r2---error-handling)
- [srd053-logname](../software-requirements/srd053-logname.md) [R3](../software-requirements/srd053-logname.md#r3---differential-testing)

<!-- field: preconditions -->
## Preconditions

- All binaries exist in ./bin/ (built via mage build).
- Reference binaries grealpath, greadlink, gpwd, gtty, glogname are installed via Homebrew (coreutils) and on PATH.
- Tests are run via go test ./cmd/<utility>/... which invokes RunDiffTests from pkg/testutils.
- All tests use LC_ALL=C to eliminate locale-dependent divergence.
- Symlink and path tests create temporary directories and links in the test harness.

<!-- field: test_cases -->
## Test cases

<!-- case: realpath_absolute -->
### realpath_absolute

realpath on an existing absolute path prints the canonical form.

<!-- field: family -->
#### Family

realpath

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. /tmp
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: canonical absolute path of /tmp followed by newline
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd049-realpath](../software-requirements/srd049-realpath.md) [R1.1](../software-requirements/srd049-realpath.md#r11)

<!-- case: realpath_relative -->
### realpath_relative

realpath on a relative path prints the absolute canonical form.

<!-- field: family -->
#### Family

realpath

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
- stdout: absolute path of current directory followed by newline
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd049-realpath](../software-requirements/srd049-realpath.md) [R1.1](../software-requirements/srd049-realpath.md#r11)

<!-- case: realpath_missing_default -->
### realpath_missing_default

realpath on a nonexistent path prints an error by default.

<!-- field: family -->
#### Family

realpath

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. /nonexistent_path_xyz
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 1
- stdout: ""
- stderr: error message about nonexistent path

<!-- field: traces -->
#### Traces

- [srd049-realpath](../software-requirements/srd049-realpath.md) [R1.2](../software-requirements/srd049-realpath.md#r12)

<!-- case: realpath_canonicalize_existing -->
### realpath_canonicalize_existing

realpath -e on a nonexistent path exits 1.

<!-- field: family -->
#### Family

realpath

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -e
  1. /nonexistent_path_xyz
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 1
- stdout: ""
- stderr: error message about nonexistent path

<!-- field: traces -->
#### Traces

- [srd049-realpath](../software-requirements/srd049-realpath.md) [R1.3](../software-requirements/srd049-realpath.md#r13)

<!-- case: realpath_canonicalize_missing -->
### realpath_canonicalize_missing

realpath -m on a nonexistent path prints the constructed canonical path.

<!-- field: family -->
#### Family

realpath

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -m
  1. /nonexistent_path_xyz/subdir
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: /nonexistent_path_xyz/subdir
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd049-realpath](../software-requirements/srd049-realpath.md) [R1.4](../software-requirements/srd049-realpath.md#r14)

<!-- case: realpath_no_symlinks -->
### realpath_no_symlinks

realpath -s cleans path components without resolving symlinks.

<!-- field: family -->
#### Family

realpath

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -s
  1. /tmp/../tmp
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: /tmp
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd049-realpath](../software-requirements/srd049-realpath.md) [R1.5](../software-requirements/srd049-realpath.md#r15)

<!-- case: realpath_relative_to -->
### realpath_relative_to

realpath --relative-to=DIR prints path relative to DIR.

<!-- field: family -->
#### Family

realpath

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. --relative-to=/usr
  1. /usr/bin
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: bin
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd049-realpath](../software-requirements/srd049-realpath.md) [R2.1](../software-requirements/srd049-realpath.md#r21)

<!-- case: realpath_no_operand -->
### realpath_no_operand

realpath with no operand prints a usage error.

<!-- field: family -->
#### Family

realpath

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
- stderr: error message about missing operand

<!-- field: traces -->
#### Traces

- [srd049-realpath](../software-requirements/srd049-realpath.md) [R3.1](../software-requirements/srd049-realpath.md#r31)

<!-- case: readlink_symlink -->
### readlink_symlink

readlink on a symlink prints the immediate target.

<!-- field: family -->
#### Family

readlink

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. test_symlink
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: symlink target followed by newline
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd050-readlink](../software-requirements/srd050-readlink.md) [R1.1](../software-requirements/srd050-readlink.md#r11)

<!-- case: readlink_non_symlink -->
### readlink_non_symlink

readlink on a regular file (not a symlink) exits 1 with no output.

<!-- field: family -->
#### Family

readlink

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. regular_file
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

- [srd050-readlink](../software-requirements/srd050-readlink.md) [R1.2](../software-requirements/srd050-readlink.md#r12)

<!-- case: readlink_canonicalize -->
### readlink_canonicalize

readlink -f resolves the full canonical path through symlinks.

<!-- field: family -->
#### Family

readlink

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -f
  1. test_symlink
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: canonical absolute path followed by newline
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd050-readlink](../software-requirements/srd050-readlink.md) [R1.3](../software-requirements/srd050-readlink.md#r13)

<!-- case: readlink_canonicalize_existing -->
### readlink_canonicalize_existing

readlink -e on a path where all components must exist.

<!-- field: family -->
#### Family

readlink

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -e
  1. /tmp
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: canonical path of /tmp followed by newline
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd050-readlink](../software-requirements/srd050-readlink.md) [R1.4](../software-requirements/srd050-readlink.md#r14)

<!-- case: readlink_canonicalize_missing -->
### readlink_canonicalize_missing

readlink -m on a nonexistent path prints the constructed path.

<!-- field: family -->
#### Family

readlink

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -m
  1. /nonexistent_path_xyz/foo
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: /nonexistent_path_xyz/foo
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd050-readlink](../software-requirements/srd050-readlink.md) [R1.5](../software-requirements/srd050-readlink.md#r15)

<!-- case: readlink_no_newline -->
### readlink_no_newline

readlink -n suppresses the trailing newline.

<!-- field: family -->
#### Family

readlink

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -n
  1. test_symlink
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: symlink target without trailing newline
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd050-readlink](../software-requirements/srd050-readlink.md) [R1.6](../software-requirements/srd050-readlink.md#r16)

<!-- case: readlink_no_operand -->
### readlink_no_operand

readlink with no operand prints a usage error.

<!-- field: family -->
#### Family

readlink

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
- stderr: error message about missing operand

<!-- field: traces -->
#### Traces

- [srd050-readlink](../software-requirements/srd050-readlink.md) [R3.1](../software-requirements/srd050-readlink.md#r31)

<!-- case: pwd_default -->
### pwd_default

pwd with no arguments prints the current working directory.

<!-- field: family -->
#### Family

pwd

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
- stdout: absolute path of current directory followed by newline
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd051-pwd](../software-requirements/srd051-pwd.md) [R1.1](../software-requirements/srd051-pwd.md#r11)

<!-- case: pwd_physical -->
### pwd_physical

pwd -P prints the physical path with symlinks resolved.

<!-- field: family -->
#### Family

pwd

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -P
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: physical absolute path followed by newline
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd051-pwd](../software-requirements/srd051-pwd.md) [R1.3](../software-requirements/srd051-pwd.md#r13)

<!-- case: pwd_logical -->
### pwd_logical

pwd -L prints the logical path from PWD.

<!-- field: family -->
#### Family

pwd

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -L
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: logical path from PWD followed by newline
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd051-pwd](../software-requirements/srd051-pwd.md) [R1.2](../software-requirements/srd051-pwd.md#r12)

<!-- case: pwd_extra_operand -->
### pwd_extra_operand

pwd with a positional operand prints an error.

<!-- field: family -->
#### Family

pwd

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. extraarg
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 1
- stdout: ""
- stderr: error message about extra operand

<!-- field: traces -->
#### Traces

- [srd051-pwd](../software-requirements/srd051-pwd.md) [R2.1](../software-requirements/srd051-pwd.md#r21)

<!-- case: tty_not_a_tty -->
### tty_not_a_tty

tty with stdin from a pipe prints 'not a tty' and exits 1.

<!-- field: family -->
#### Family

tty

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
- stdout: not a tty
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd052-tty](../software-requirements/srd052-tty.md) [R1.2](../software-requirements/srd052-tty.md#r12)

<!-- case: tty_silent_not_a_tty -->
### tty_silent_not_a_tty

tty -s with stdin from a pipe prints nothing and exits 1.

<!-- field: family -->
#### Family

tty

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -s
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

- [srd052-tty](../software-requirements/srd052-tty.md) [R1.3](../software-requirements/srd052-tty.md#r13)

<!-- case: tty_extra_operand -->
### tty_extra_operand

tty with a positional operand prints an error and exits 2.

<!-- field: family -->
#### Family

tty

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. extraarg
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 2
- stdout: ""
- stderr: error message about extra operand

<!-- field: traces -->
#### Traces

- [srd052-tty](../software-requirements/srd052-tty.md) [R2.1](../software-requirements/srd052-tty.md#r21)

<!-- case: logname_default -->
### logname_default

logname prints the login name.

<!-- field: family -->
#### Family

logname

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
- stdout: login name followed by newline
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd053-logname](../software-requirements/srd053-logname.md) [R1.1](../software-requirements/srd053-logname.md#r11)

<!-- case: logname_extra_operand -->
### logname_extra_operand

logname with a positional operand prints an error.

<!-- field: family -->
#### Family

logname

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. extraarg
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 1
- stdout: ""
- stderr: error message about extra operand

<!-- field: traces -->
#### Traces

- [srd053-logname](../software-requirements/srd053-logname.md) [R2.1](../software-requirements/srd053-logname.md#r21)
