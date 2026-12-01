---
id: test-rel-07.1
title: "Test Suite: rel07.1 — cp, mv, rm"
release: rel07.1
---

<!-- field: traces -->
## Traces

- [rel07.1-uc001-cp](../use-cases/rel07.1-uc001-cp.md)
- [rel07.1-uc002-mv](../use-cases/rel07.1-uc002-mv.md)
- [rel07.1-uc003-rm](../use-cases/rel07.1-uc003-rm.md)
- [srd056-cp](../software-requirements/srd056-cp.md) [R1](../software-requirements/srd056-cp.md#r1---basic-file-copying)
- [srd056-cp](../software-requirements/srd056-cp.md) [R2](../software-requirements/srd056-cp.md#r2---recursive-copying-and-symlinks)
- [srd056-cp](../software-requirements/srd056-cp.md) [R3](../software-requirements/srd056-cp.md#r3---attribute-preservation)
- [srd056-cp](../software-requirements/srd056-cp.md) [R4](../software-requirements/srd056-cp.md#r4---exit-codes-and-differential-testing)
- [srd057-mv](../software-requirements/srd057-mv.md) [R1](../software-requirements/srd057-mv.md#r1---basic-move-and-rename)
- [srd057-mv](../software-requirements/srd057-mv.md) [R2](../software-requirements/srd057-mv.md#r2---overwrite-control)
- [srd057-mv](../software-requirements/srd057-mv.md) [R3](../software-requirements/srd057-mv.md#r3---output-control-and-target-directory)
- [srd057-mv](../software-requirements/srd057-mv.md) [R4](../software-requirements/srd057-mv.md#r4---exit-codes-and-differential-testing)
- [srd058-rm](../software-requirements/srd058-rm.md) [R1](../software-requirements/srd058-rm.md#r1---basic-file-removal)
- [srd058-rm](../software-requirements/srd058-rm.md) [R2](../software-requirements/srd058-rm.md#r2---recursive-removal-and-force-mode)
- [srd058-rm](../software-requirements/srd058-rm.md) [R3](../software-requirements/srd058-rm.md#r3---interactive-modes-and-verbose-output)
- [srd058-rm](../software-requirements/srd058-rm.md) [R4](../software-requirements/srd058-rm.md#r4---exit-codes-and-differential-testing)

<!-- field: preconditions -->
## Preconditions

- ./bin/cp, ./bin/mv, and ./bin/rm exist (built via mage build).
- Reference binaries gcp, gmv, and grm are installed via Homebrew (coreutils) and on PATH.
- Tests are run via go test ./cmd/<utility>/... which invokes RunDiffTests from pkg/testutils.
- All tests use LC_ALL=C to eliminate locale-dependent divergence.
- All file operation tests create temporary directories to isolate side effects.
- Tests compare exit codes and resulting file system state (file existence, content, permissions).

<!-- field: test_cases -->
## Test cases

<!-- case: cp_single_file -->
### cp_single_file

cp copies a single file to a new destination. Setup: source.txt contains 'hello'.

<!-- field: family -->
#### Family

cp: single file copy

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. source.txt
  1. dest.txt
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- file_exists: dest.txt
- file_content: hello

<!-- field: traces -->
#### Traces

- [srd056-cp](../software-requirements/srd056-cp.md) [R1.1](../software-requirements/srd056-cp.md#r11)

<!-- case: cp_into_directory -->
### cp_into_directory

cp copies a file into an existing directory. Setup: source.txt exists, destdir/ exists.

<!-- field: family -->
#### Family

cp: copy into directory

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. source.txt
  1. destdir/
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- file_exists: destdir/source.txt

<!-- field: traces -->
#### Traces

- [srd056-cp](../software-requirements/srd056-cp.md) [R1.1](../software-requirements/srd056-cp.md#r11)

<!-- case: cp_recursive -->
### cp_recursive

cp -r copies a directory tree recursively. Setup: srcdir/sub/file.txt exists.

<!-- field: family -->
#### Family

cp: recursive directory copy

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -r
  1. srcdir
  1. destdir
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- file_exists: destdir/sub/file.txt

<!-- field: traces -->
#### Traces

- [srd056-cp](../software-requirements/srd056-cp.md) [R2.1](../software-requirements/srd056-cp.md#r21)

<!-- case: cp_no_clobber -->
### cp_no_clobber

cp -n does not overwrite an existing file. Setup: source.txt contains 'new', target.txt contains 'old'.

<!-- field: family -->
#### Family

cp: no-clobber

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -n
  1. source.txt
  1. target.txt
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- file_content_target: old

<!-- field: traces -->
#### Traces

- [srd056-cp](../software-requirements/srd056-cp.md) [R1.4](../software-requirements/srd056-cp.md#r14)

<!-- case: cp_directory_without_recursive -->
### cp_directory_without_recursive

cp without -r on a directory argument prints an error and exits 1.

<!-- field: family -->
#### Family

cp: directory without -r fails

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. srcdir
  1. destdir
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 1
- stderr_contains: directory

<!-- field: traces -->
#### Traces

- [srd056-cp](../software-requirements/srd056-cp.md) [R2.2](../software-requirements/srd056-cp.md#r22)

<!-- case: cp_missing_source -->
### cp_missing_source

cp with a non-existent source exits 1 with error on stderr.

<!-- field: family -->
#### Family

cp: missing source

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. nonexistent.txt
  1. dest.txt
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 1
- stderr_contains: nonexistent.txt

<!-- field: traces -->
#### Traces

- [srd056-cp](../software-requirements/srd056-cp.md) [R4.2](../software-requirements/srd056-cp.md#r42)

<!-- case: mv_rename -->
### mv_rename

mv renames a file. Setup: source.txt exists.

<!-- field: family -->
#### Family

mv: rename file

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. source.txt
  1. dest.txt
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- file_exists: dest.txt
- file_not_exists: source.txt

<!-- field: traces -->
#### Traces

- [srd057-mv](../software-requirements/srd057-mv.md) [R1.1](../software-requirements/srd057-mv.md#r11)

<!-- case: mv_into_directory -->
### mv_into_directory

mv moves a file into an existing directory. Setup: file.txt exists, destdir/ exists.

<!-- field: family -->
#### Family

mv: move into directory

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. file.txt
  1. destdir/
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- file_exists: destdir/file.txt
- file_not_exists: file.txt

<!-- field: traces -->
#### Traces

- [srd057-mv](../software-requirements/srd057-mv.md) [R1.2](../software-requirements/srd057-mv.md#r12)
- [srd057-mv](../software-requirements/srd057-mv.md) [R1.4](../software-requirements/srd057-mv.md#r14)

<!-- case: mv_no_clobber -->
### mv_no_clobber

mv -n does not overwrite an existing file. Setup: source.txt contains 'new', target.txt contains 'old'.

<!-- field: family -->
#### Family

mv: no-clobber

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -n
  1. source.txt
  1. target.txt
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- file_content_target: old

<!-- field: traces -->
#### Traces

- [srd057-mv](../software-requirements/srd057-mv.md) [R2.3](../software-requirements/srd057-mv.md#r23)

<!-- case: mv_missing_source -->
### mv_missing_source

mv with a non-existent source exits 1 with error on stderr.

<!-- field: family -->
#### Family

mv: missing source

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. nonexistent.txt
  1. dest.txt
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 1
- stderr_contains: nonexistent.txt

<!-- field: traces -->
#### Traces

- [srd057-mv](../software-requirements/srd057-mv.md) [R4.2](../software-requirements/srd057-mv.md#r42)

<!-- case: rm_single_file -->
### rm_single_file

rm removes a single file. Setup: target.txt exists.

<!-- field: family -->
#### Family

rm: single file removal

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. target.txt
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- file_not_exists: target.txt

<!-- field: traces -->
#### Traces

- [srd058-rm](../software-requirements/srd058-rm.md) [R1.1](../software-requirements/srd058-rm.md#r11)

<!-- case: rm_recursive -->
### rm_recursive

rm -r removes a directory tree. Setup: dir/sub/file.txt exists.

<!-- field: family -->
#### Family

rm: recursive directory removal

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -r
  1. dir
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- file_not_exists: dir

<!-- field: traces -->
#### Traces

- [srd058-rm](../software-requirements/srd058-rm.md) [R2.1](../software-requirements/srd058-rm.md#r21)

<!-- case: rm_force_nonexistent -->
### rm_force_nonexistent

rm -f on a non-existent file exits 0 silently.

<!-- field: family -->
#### Family

rm: force on non-existent

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -f
  1. nonexistent.txt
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

- [srd058-rm](../software-requirements/srd058-rm.md) [R2.2](../software-requirements/srd058-rm.md#r22)
- [srd058-rm](../software-requirements/srd058-rm.md) [R4.3](../software-requirements/srd058-rm.md#r43)

<!-- case: rm_directory_without_recursive -->
### rm_directory_without_recursive

rm without -r on a directory argument prints an error and exits 1.

<!-- field: family -->
#### Family

rm: directory without -r fails

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. dir
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 1
- stderr_contains: directory

<!-- field: traces -->
#### Traces

- [srd058-rm](../software-requirements/srd058-rm.md) [R1.2](../software-requirements/srd058-rm.md#r12)

<!-- case: rm_refuse_dot -->
### rm_refuse_dot

rm -r refuses to remove '.' and prints an error.

<!-- field: family -->
#### Family

rm: refuse dot and dotdot

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -r
  1. .
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 1
- stderr_contains: .

<!-- field: traces -->
#### Traces

- [srd058-rm](../software-requirements/srd058-rm.md) [R1.3](../software-requirements/srd058-rm.md#r13)
