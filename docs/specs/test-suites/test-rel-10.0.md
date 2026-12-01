---
id: test-rel-10.0
title: "Test Suite: rel10.0 — stat, truncate, link, sync"
release: rel10.0
---

<!-- field: traces -->
## Traces

- [rel10.0-uc001-stat](../use-cases/rel10.0-uc001-stat.md)
- [rel10.0-uc002-truncate](../use-cases/rel10.0-uc002-truncate.md)
- [rel10.0-uc003-link](../use-cases/rel10.0-uc003-link.md)
- [rel10.0-uc004-sync](../use-cases/rel10.0-uc004-sync.md)
- [srd082-stat](../software-requirements/srd082-stat.md) [R1](../software-requirements/srd082-stat.md#r1---default-file-status)
- [srd082-stat](../software-requirements/srd082-stat.md) [R2](../software-requirements/srd082-stat.md#r2---file-listing-options)
- [srd082-stat](../software-requirements/srd082-stat.md) [R3](../software-requirements/srd082-stat.md#r3---format-strings)
- [srd082-stat](../software-requirements/srd082-stat.md) [R4](../software-requirements/srd082-stat.md#r4---printf-and-terse-output)
- [srd083-truncate](../software-requirements/srd083-truncate.md) [R1](../software-requirements/srd083-truncate.md#r1---size-specification)
- [srd083-truncate](../software-requirements/srd083-truncate.md) [R2](../software-requirements/srd083-truncate.md#r2---reference-file)
- [srd083-truncate](../software-requirements/srd083-truncate.md) [R3](../software-requirements/srd083-truncate.md#r3---exit-codes-and-sigpipe)
- [srd084-link](../software-requirements/srd084-link.md) [R1](../software-requirements/srd084-link.md#r1---hard-link-creation)
- [srd084-link](../software-requirements/srd084-link.md) [R2](../software-requirements/srd084-link.md#r2---exit-codes-and-sigpipe)
- [srd085-sync](../software-requirements/srd085-sync.md) [R1](../software-requirements/srd085-sync.md#r1---synchronization-modes)
- [srd085-sync](../software-requirements/srd085-sync.md) [R2](../software-requirements/srd085-sync.md#r2---exit-codes-and-sigpipe)

<!-- field: preconditions -->
## Preconditions

- Go binary for each utility is built via go build -o bin/<name> ./cmd/<name>/
- Reference binaries installed via Homebrew: gstat, gtruncate, glink, gsync (coreutils package)
- Tests use LC_ALL=C for deterministic output

<!-- field: test_cases -->
## Test cases

<!-- case: stat_default_file -->
### stat_default_file

stat on a regular file produces multi-line status output

<!-- field: family -->
#### Family

stat

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. hello.txt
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

- [srd082-stat](../software-requirements/srd082-stat.md) [R1.1](../software-requirements/srd082-stat.md#r11)
- [srd082-stat](../software-requirements/srd082-stat.md) R1.2

<!-- case: stat_format_size_name -->
### stat_format_size_name

stat -c '%s %n' produces size and filename

<!-- field: family -->
#### Family

stat

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -c
  1. "%s %n"
  1. hello.txt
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

- [srd082-stat](../software-requirements/srd082-stat.md) [R2.1](../software-requirements/srd082-stat.md#r21)

<!-- case: stat_terse -->
### stat_terse

stat -t produces single-line terse output

<!-- field: family -->
#### Family

stat

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -t
  1. hello.txt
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

- [srd082-stat](../software-requirements/srd082-stat.md) [R2.3](../software-requirements/srd082-stat.md#r23)

<!-- case: stat_filesystem -->
### stat_filesystem

stat -f displays filesystem status

<!-- field: family -->
#### Family

stat

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -f
  1. /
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

- [srd082-stat](../software-requirements/srd082-stat.md) [R3.1](../software-requirements/srd082-stat.md#r31)

<!-- case: truncate_absolute_size -->
### truncate_absolute_size

truncate -s 100 sets file to 100 bytes

<!-- field: family -->
#### Family

truncate

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -s
  1. "100"
  1. testfile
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

- [srd083-truncate](../software-requirements/srd083-truncate.md) [R1.1](../software-requirements/srd083-truncate.md#r11)
- [srd083-truncate](../software-requirements/srd083-truncate.md) [R1.3](../software-requirements/srd083-truncate.md#r13)

<!-- case: truncate_relative_grow -->
### truncate_relative_grow

truncate -s +50 grows file by 50 bytes

<!-- field: family -->
#### Family

truncate

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -s
  1. "+50"
  1. testfile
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

- [srd083-truncate](../software-requirements/srd083-truncate.md) [R1.2](../software-requirements/srd083-truncate.md#r12)

<!-- case: truncate_reference -->
### truncate_reference

truncate -r ref file sets file to ref's size

<!-- field: family -->
#### Family

truncate

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -r
  1. ref
  1. testfile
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

- [srd083-truncate](../software-requirements/srd083-truncate.md) [R2.1](../software-requirements/srd083-truncate.md#r21)

<!-- case: link_create -->
### link_create

link file1 file2 creates a hard link

<!-- field: family -->
#### Family

link

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. file1
  1. file2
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

- [srd084-link](../software-requirements/srd084-link.md) [R1.1](../software-requirements/srd084-link.md#r11)
- [srd084-link](../software-requirements/srd084-link.md) [R1.2](../software-requirements/srd084-link.md#r12)

<!-- case: link_wrong_args -->
### link_wrong_args

link with one argument exits 1

<!-- field: family -->
#### Family

link

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. file1
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 1
- stdout: ""
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd084-link](../software-requirements/srd084-link.md) [R1.3](../software-requirements/srd084-link.md#r13)

<!-- case: sync_no_args -->
### sync_no_args

sync with no arguments completes without error

<!-- field: family -->
#### Family

sync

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

- [srd085-sync](../software-requirements/srd085-sync.md) [R1.1](../software-requirements/srd085-sync.md#r11)

<!-- case: sync_file -->
### sync_file

sync on a named file completes without error

<!-- field: family -->
#### Family

sync

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. testfile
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

- [srd085-sync](../software-requirements/srd085-sync.md) [R1.2](../software-requirements/srd085-sync.md#r12)
