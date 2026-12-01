---
id: test-rel-12.0
title: "Test Suite: rel12.0 — shred, chroot, install"
release: rel12.0
---

<!-- field: traces -->
## Traces

- [rel12.0-uc001-shred](../use-cases/rel12.0-uc001-shred.md)
- [rel12.0-uc002-chroot](../use-cases/rel12.0-uc002-chroot.md)
- [rel12.0-uc003-install](../use-cases/rel12.0-uc003-install.md)
- [srd099-shred](../software-requirements/srd099-shred.md) [R1](../software-requirements/srd099-shred.md#r1---overwrite-behavior)
- [srd099-shred](../software-requirements/srd099-shred.md) [R2](../software-requirements/srd099-shred.md#r2---output-and-size-control)
- [srd099-shred](../software-requirements/srd099-shred.md) [R3](../software-requirements/srd099-shred.md#r3---exit-codes-and-sigpipe)
- [srd100-chroot](../software-requirements/srd100-chroot.md) [R1](../software-requirements/srd100-chroot.md#r1---chroot-execution)
- [srd100-chroot](../software-requirements/srd100-chroot.md) [R2](../software-requirements/srd100-chroot.md#r2---exit-codes)
- [srd101-install](../software-requirements/srd101-install.md) [R1](../software-requirements/srd101-install.md#r1---file-installation)
- [srd101-install](../software-requirements/srd101-install.md) [R2](../software-requirements/srd101-install.md#r2---directory-creation-and-backup)
- [srd101-install](../software-requirements/srd101-install.md) [R3](../software-requirements/srd101-install.md#r3---comparison-and-exit-codes)

<!-- field: preconditions -->
## Preconditions

- Go binary for each utility is built via go build -o bin/<name> ./cmd/<name>/
- Reference binaries installed via Homebrew: gshred, gchroot, ginstall (coreutils package)
- Tests use LC_ALL=C for deterministic output

<!-- field: test_cases -->
## Test cases

<!-- case: shred_default -->
### shred_default

shred overwrites file with 3 passes of random data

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

- [srd099-shred](../software-requirements/srd099-shred.md) [R1.1](../software-requirements/srd099-shred.md#r11)

<!-- case: shred_zero_remove -->
### shred_zero_remove

shred -n 1 -z -u overwrites, zeros, and removes

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -n
  1. "1"
  1. -z
  1. -u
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

- [srd099-shred](../software-requirements/srd099-shred.md) [R1.2](../software-requirements/srd099-shred.md#r12)
- [srd099-shred](../software-requirements/srd099-shred.md) [R1.3](../software-requirements/srd099-shred.md#r13)
- [srd099-shred](../software-requirements/srd099-shred.md) [R1.4](../software-requirements/srd099-shred.md#r14)

<!-- case: install_copy -->
### install_copy

install copies file with default permissions

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. src
  1. dest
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

- [srd101-install](../software-requirements/srd101-install.md) [R1.1](../software-requirements/srd101-install.md#r11)

<!-- case: install_directory -->
### install_directory

install -d creates directories

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -d
  1. dir1/dir2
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

- [srd101-install](../software-requirements/srd101-install.md) [R2.1](../software-requirements/srd101-install.md#r21)

<!-- case: install_mode -->
### install_mode

install -m 644 sets specific permissions

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -m
  1. "644"
  1. src
  1. dest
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

- [srd101-install](../software-requirements/srd101-install.md) [R1.2](../software-requirements/srd101-install.md#r12)
