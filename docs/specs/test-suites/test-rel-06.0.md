---
id: test-rel-06.0
title: "Test Suite: rel06.0 — file/directory creation and removal (mkdir, rmdir, mktemp, ln, unlink)"
release: rel06.0
---

<!-- field: traces -->
## Traces

- [rel06.0-uc001-mkdir](../use-cases/rel06.0-uc001-mkdir.md)
- [rel06.0-uc002-rmdir](../use-cases/rel06.0-uc002-rmdir.md)
- [rel06.0-uc003-mktemp](../use-cases/rel06.0-uc003-mktemp.md)
- [rel06.0-uc004-ln](../use-cases/rel06.0-uc004-ln.md)
- [rel06.0-uc005-unlink](../use-cases/rel06.0-uc005-unlink.md)
- [srd034-mkdir](../software-requirements/srd034-mkdir.md) [R1](../software-requirements/srd034-mkdir.md#r1---basic-directory-creation)
- [srd034-mkdir](../software-requirements/srd034-mkdir.md) [R2](../software-requirements/srd034-mkdir.md#r2---parent-directory-creation--p---parents)
- [srd034-mkdir](../software-requirements/srd034-mkdir.md) [R3](../software-requirements/srd034-mkdir.md#r3---mode-setting--m---mode)
- [srd034-mkdir](../software-requirements/srd034-mkdir.md) [R4](../software-requirements/srd034-mkdir.md#r4---differential-testing)
- [srd035-rmdir](../software-requirements/srd035-rmdir.md) [R1](../software-requirements/srd035-rmdir.md#r1---basic-empty-directory-removal)
- [srd035-rmdir](../software-requirements/srd035-rmdir.md) [R2](../software-requirements/srd035-rmdir.md#r2---parent-removal--p---parents)
- [srd035-rmdir](../software-requirements/srd035-rmdir.md) [R3](../software-requirements/srd035-rmdir.md#r3---error-handling-and-verbosity)
- [srd035-rmdir](../software-requirements/srd035-rmdir.md) [R4](../software-requirements/srd035-rmdir.md#r4---differential-testing)
- [srd036-mktemp](../software-requirements/srd036-mktemp.md) [R1](../software-requirements/srd036-mktemp.md#r1---default-behavior)
- [srd036-mktemp](../software-requirements/srd036-mktemp.md) [R2](../software-requirements/srd036-mktemp.md#r2---directory-mode--d---directory)
- [srd036-mktemp](../software-requirements/srd036-mktemp.md) [R3](../software-requirements/srd036-mktemp.md#r3---template-and-location-control)
- [srd036-mktemp](../software-requirements/srd036-mktemp.md) [R4](../software-requirements/srd036-mktemp.md#r4---differential-testing)
- [srd037-ln](../software-requirements/srd037-ln.md) [R1](../software-requirements/srd037-ln.md#r1---hard-link-creation-default)
- [srd037-ln](../software-requirements/srd037-ln.md) [R2](../software-requirements/srd037-ln.md#r2---symbolic-link-creation--s---symbolic)
- [srd037-ln](../software-requirements/srd037-ln.md) [R3](../software-requirements/srd037-ln.md#r3---force-safety-and-verbosity-flags)
- [srd037-ln](../software-requirements/srd037-ln.md) [R4](../software-requirements/srd037-ln.md#r4---differential-testing)
- [srd038-unlink](../software-requirements/srd038-unlink.md) [R1](../software-requirements/srd038-unlink.md#r1---basic-operation)
- [srd038-unlink](../software-requirements/srd038-unlink.md) [R2](../software-requirements/srd038-unlink.md#r2---error-handling)
- [srd038-unlink](../software-requirements/srd038-unlink.md) [R3](../software-requirements/srd038-unlink.md#r3---differential-testing)

<!-- field: preconditions -->
## Preconditions

- All binaries exist in ./bin/ (built via mage build).
- Reference binaries gmkdir, grmdir, gmktemp, gln, gunlink are installed via Homebrew (coreutils) and on PATH.
- Tests are run via go test ./cmd/<utility>/... which invokes RunDiffTests from pkg/testutils.
- All tests use LC_ALL=C to eliminate locale-dependent divergence.
- Each test case operates inside a dedicated temporary WorkDir created and cleaned up by the test harness.

<!-- field: test_cases -->
## Test cases

<!-- case: mkdir_single_dir -->
### mkdir_single_dir

Create a single directory in the WorkDir; expect exit 0 and the directory to exist.

<!-- field: family -->
#### Family

mkdir

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. newdir
- stdin: ""
- env:
  1. LC_ALL=C
- workdir: true

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: ""
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd034-mkdir](../software-requirements/srd034-mkdir.md) [R1.1](../software-requirements/srd034-mkdir.md#r11)

<!-- case: mkdir_parents -->
### mkdir_parents

-p creates a chain of parent directories; expect exit 0 and all intermediate directories to exist.

<!-- field: family -->
#### Family

mkdir

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -p
  1. a/b/c
- stdin: ""
- env:
  1. LC_ALL=C
- workdir: true

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: ""
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd034-mkdir](../software-requirements/srd034-mkdir.md) [R2.1](../software-requirements/srd034-mkdir.md#r21)

<!-- case: mkdir_exists_error -->
### mkdir_exists_error

Attempt to create a directory that already exists without -p; expect non-zero exit and an error on stderr. The test harness pre-creates the target directory in WorkDir.

<!-- field: family -->
#### Family

mkdir

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. existingdir
- stdin: ""
- env:
  1. LC_ALL=C
- workdir: true
- setup: mkdir existingdir

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 1
- stdout: ""
- stderr: non-empty error message

<!-- field: traces -->
#### Traces

- [srd034-mkdir](../software-requirements/srd034-mkdir.md) [R1.3](../software-requirements/srd034-mkdir.md#r13)

<!-- case: mkdir_parents_exists_ok -->
### mkdir_parents_exists_ok

-p does not report an error when the target directory already exists. The test harness pre-creates the target directory in WorkDir.

<!-- field: family -->
#### Family

mkdir

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -p
  1. existingdir
- stdin: ""
- env:
  1. LC_ALL=C
- workdir: true
- setup: mkdir existingdir

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: ""
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd034-mkdir](../software-requirements/srd034-mkdir.md) [R2.2](../software-requirements/srd034-mkdir.md#r22)

<!-- case: rmdir_single_empty -->
### rmdir_single_empty

Remove a single empty directory. The test harness pre-creates an empty directory in WorkDir.

<!-- field: family -->
#### Family

rmdir

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. emptydir
- stdin: ""
- env:
  1. LC_ALL=C
- workdir: true
- setup: mkdir emptydir

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: ""
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd035-rmdir](../software-requirements/srd035-rmdir.md) [R1.1](../software-requirements/srd035-rmdir.md#r11)

<!-- case: rmdir_non_empty_error -->
### rmdir_non_empty_error

Attempt to remove a non-empty directory; expect non-zero exit and an error on stderr. The test harness pre-creates a directory with a file inside.

<!-- field: family -->
#### Family

rmdir

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. nonempty
- stdin: ""
- env:
  1. LC_ALL=C
- workdir: true
- setup: mkdir nonempty && touch nonempty/file

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 1
- stdout: ""
- stderr: non-empty error message

<!-- field: traces -->
#### Traces

- [srd035-rmdir](../software-requirements/srd035-rmdir.md) [R1.3](../software-requirements/srd035-rmdir.md#r13)

<!-- case: rmdir_parents -->
### rmdir_parents

-p removes the target directory and then each empty ancestor. The test harness pre-creates the nested empty directory chain a/b/c in WorkDir.

<!-- field: family -->
#### Family

rmdir

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -p
  1. a/b/c
- stdin: ""
- env:
  1. LC_ALL=C
- workdir: true
- setup: mkdir -p a/b/c

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: ""
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd035-rmdir](../software-requirements/srd035-rmdir.md) [R2.1](../software-requirements/srd035-rmdir.md#r21)

<!-- case: rmdir_ignore_non_empty -->
### rmdir_ignore_non_empty

--ignore-fail-on-non-empty suppresses the error and exit code when a directory is not empty. The test harness pre-creates a directory with a file inside.

<!-- field: family -->
#### Family

rmdir

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. --ignore-fail-on-non-empty
  1. nonempty
- stdin: ""
- env:
  1. LC_ALL=C
- workdir: true
- setup: mkdir nonempty && touch nonempty/file

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: ""
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd035-rmdir](../software-requirements/srd035-rmdir.md) [R3.1](../software-requirements/srd035-rmdir.md#r31)

<!-- case: mktemp_default -->
### mktemp_default

mktemp with no arguments creates a temporary file and prints its path to stdout. Exact name is non-deterministic; we verify exit 0 and that the printed path exists.

<!-- field: family -->
#### Family

mktemp

<!-- field: expected_note -->
#### Expected note

Normalization: ignore_stdout.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args: []
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: non-deterministic path
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd036-mktemp](../software-requirements/srd036-mktemp.md) [R1.1](../software-requirements/srd036-mktemp.md#r11)

<!-- case: mktemp_directory -->
### mktemp_directory

-d creates a temporary directory instead of a file. Exact name is non-deterministic; we verify exit 0 and that the printed path is a directory.

<!-- field: family -->
#### Family

mktemp

<!-- field: expected_note -->
#### Expected note

Normalization: ignore_stdout.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -d
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: non-deterministic path
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd036-mktemp](../software-requirements/srd036-mktemp.md) [R2.1](../software-requirements/srd036-mktemp.md#r21)

<!-- case: mktemp_custom_template -->
### mktemp_custom_template

mktemp with a template argument containing XXX generates a file whose name matches the template pattern. Exact name is non-deterministic; we verify exit 0.

<!-- field: family -->
#### Family

mktemp

<!-- field: expected_note -->
#### Expected note

Normalization: ignore_stdout.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. myfile.XXXXXX
- stdin: ""
- env:
  1. LC_ALL=C
  1. TMPDIR={workdir}
- workdir: true

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: non-deterministic path
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd036-mktemp](../software-requirements/srd036-mktemp.md) [R1.2](../software-requirements/srd036-mktemp.md#r12)

<!-- case: ln_hard_link -->
### ln_hard_link

Create a hard link to an existing file. The test harness pre-creates a target file in WorkDir.

<!-- field: family -->
#### Family

ln

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. target.txt
  1. hardlink.txt
- stdin: ""
- env:
  1. LC_ALL=C
- workdir: true
- setup: echo content > target.txt

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: ""
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd037-ln](../software-requirements/srd037-ln.md) [R1.1](../software-requirements/srd037-ln.md#r11)

<!-- case: ln_symbolic_link -->
### ln_symbolic_link

-s creates a symbolic link to an existing file. The test harness pre-creates a target file in WorkDir.

<!-- field: family -->
#### Family

ln

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -s
  1. target.txt
  1. symlink.txt
- stdin: ""
- env:
  1. LC_ALL=C
- workdir: true
- setup: echo content > target.txt

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: ""
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd037-ln](../software-requirements/srd037-ln.md) [R2.1](../software-requirements/srd037-ln.md#r21)

<!-- case: ln_force_overwrite -->
### ln_force_overwrite

-f overwrites an existing link. The test harness pre-creates a target file and an existing link in WorkDir.

<!-- field: family -->
#### Family

ln

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -sf
  1. target.txt
  1. existing.txt
- stdin: ""
- env:
  1. LC_ALL=C
- workdir: true
- setup: echo content > target.txt && echo old > existing.txt

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: ""
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd037-ln](../software-requirements/srd037-ln.md) [R3.1](../software-requirements/srd037-ln.md#r31)

<!-- case: ln_missing_target_error -->
### ln_missing_target_error

Attempt to create a hard link to a non-existent file; expect non-zero exit and an error on stderr.

<!-- field: family -->
#### Family

ln

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. nonexistent.txt
  1. link.txt
- stdin: ""
- env:
  1. LC_ALL=C
- workdir: true

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 1
- stdout: ""
- stderr: non-empty error message

<!-- field: traces -->
#### Traces

- [srd037-ln](../software-requirements/srd037-ln.md) [R1.2](../software-requirements/srd037-ln.md#r12)

<!-- case: unlink_file -->
### unlink_file

Remove a regular file via unlink. The test harness pre-creates a file in WorkDir.

<!-- field: family -->
#### Family

unlink

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. target.txt
- stdin: ""
- env:
  1. LC_ALL=C
- workdir: true
- setup: echo content > target.txt

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: ""
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd038-unlink](../software-requirements/srd038-unlink.md) [R1.1](../software-requirements/srd038-unlink.md#r11)

<!-- case: unlink_missing_error -->
### unlink_missing_error

Attempt to unlink a non-existent file; expect non-zero exit and an error on stderr.

<!-- field: family -->
#### Family

unlink

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. nonexistent.txt
- stdin: ""
- env:
  1. LC_ALL=C
- workdir: true

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 1
- stdout: ""
- stderr: non-empty error message

<!-- field: traces -->
#### Traces

- [srd038-unlink](../software-requirements/srd038-unlink.md) [R1.2](../software-requirements/srd038-unlink.md#r12)

<!-- case: unlink_no_args_error -->
### unlink_no_args_error

Invoke unlink with no arguments; expect non-zero exit and an error on stderr.

<!-- field: family -->
#### Family

unlink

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

- [srd038-unlink](../software-requirements/srd038-unlink.md) [R2.1](../software-requirements/srd038-unlink.md#r21)

<!-- case: unlink_directory_error -->
### unlink_directory_error

Attempt to unlink a directory; expect non-zero exit and an error on stderr. The test harness pre-creates a directory in WorkDir.

<!-- field: family -->
#### Family

unlink

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. somedir
- stdin: ""
- env:
  1. LC_ALL=C
- workdir: true
- setup: mkdir somedir

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 1
- stdout: ""
- stderr: non-empty error message

<!-- field: traces -->
#### Traces

- [srd038-unlink](../software-requirements/srd038-unlink.md) [R1.3](../software-requirements/srd038-unlink.md#r13)
