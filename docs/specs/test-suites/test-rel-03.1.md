---
id: test-rel-03.1
title: "Test Suite: rel03.1 — system information (uname, arch, nproc, hostname, hostid)"
release: rel03.1
---

<!-- field: traces -->
## Traces

- [rel03.1-uc001-uname](../use-cases/rel03.1-uc001-uname.md)
- [rel03.1-uc002-arch](../use-cases/rel03.1-uc002-arch.md)
- [rel03.1-uc003-nproc](../use-cases/rel03.1-uc003-nproc.md)
- [rel03.1-uc004-hostname](../use-cases/rel03.1-uc004-hostname.md)
- [rel03.1-uc005-hostid](../use-cases/rel03.1-uc005-hostid.md)
- [srd044-uname](../software-requirements/srd044-uname.md) [R1](../software-requirements/srd044-uname.md#r1---individual-information-flags)
- [srd044-uname](../software-requirements/srd044-uname.md) [R2](../software-requirements/srd044-uname.md#r2---combined-output)
- [srd044-uname](../software-requirements/srd044-uname.md) [R3](../software-requirements/srd044-uname.md#r3---error-handling)
- [srd044-uname](../software-requirements/srd044-uname.md) [R4](../software-requirements/srd044-uname.md#r4---differential-testing)
- [srd045-arch](../software-requirements/srd045-arch.md) [R1](../software-requirements/srd045-arch.md#r1---default-behavior)
- [srd045-arch](../software-requirements/srd045-arch.md) [R2](../software-requirements/srd045-arch.md#r2---error-handling)
- [srd045-arch](../software-requirements/srd045-arch.md) [R3](../software-requirements/srd045-arch.md#r3---differential-testing)
- [srd046-nproc](../software-requirements/srd046-nproc.md) [R1](../software-requirements/srd046-nproc.md#r1---default-behavior-and-flags)
- [srd046-nproc](../software-requirements/srd046-nproc.md) [R2](../software-requirements/srd046-nproc.md#r2---error-handling)
- [srd046-nproc](../software-requirements/srd046-nproc.md) [R3](../software-requirements/srd046-nproc.md#r3---differential-testing)
- [srd047-hostname](../software-requirements/srd047-hostname.md) [R1](../software-requirements/srd047-hostname.md#r1---default-behavior)
- [srd047-hostname](../software-requirements/srd047-hostname.md) [R2](../software-requirements/srd047-hostname.md#r2---error-handling)
- [srd047-hostname](../software-requirements/srd047-hostname.md) [R3](../software-requirements/srd047-hostname.md#r3---differential-testing)
- [srd048-hostid](../software-requirements/srd048-hostid.md) [R1](../software-requirements/srd048-hostid.md#r1---default-behavior)
- [srd048-hostid](../software-requirements/srd048-hostid.md) [R2](../software-requirements/srd048-hostid.md#r2---error-handling)
- [srd048-hostid](../software-requirements/srd048-hostid.md) [R3](../software-requirements/srd048-hostid.md#r3---differential-testing)

<!-- field: preconditions -->
## Preconditions

- All binaries exist in ./bin/ (built via mage build).
- Reference binaries guname, garch, gnproc, ghostname, ghostid are installed via Homebrew (coreutils) and on PATH.
- Tests are run via go test ./cmd/<utility>/... which invokes RunDiffTests from pkg/testutils.
- All tests use LC_ALL=C to eliminate locale-dependent divergence.

<!-- field: test_cases -->
## Test cases

<!-- case: uname_default -->
### uname_default

uname with no arguments prints the kernel name (same as -s).

<!-- field: family -->
#### Family

uname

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
- stdout: kernel name followed by newline (e.g., Darwin)
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd044-uname](../software-requirements/srd044-uname.md) [R1.1](../software-requirements/srd044-uname.md#r11)

<!-- case: uname_kernel_name -->
### uname_kernel_name

uname -s prints the kernel name.

<!-- field: family -->
#### Family

uname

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

- exit_code: 0
- stdout: kernel name followed by newline
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd044-uname](../software-requirements/srd044-uname.md) [R1.2](../software-requirements/srd044-uname.md#r12)

<!-- case: uname_nodename -->
### uname_nodename

uname -n prints the network node hostname.

<!-- field: family -->
#### Family

uname

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -n
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: hostname followed by newline
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd044-uname](../software-requirements/srd044-uname.md) [R1.3](../software-requirements/srd044-uname.md#r13)

<!-- case: uname_kernel_release -->
### uname_kernel_release

uname -r prints the kernel release string.

<!-- field: family -->
#### Family

uname

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -r
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: kernel release followed by newline
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd044-uname](../software-requirements/srd044-uname.md) [R1.4](../software-requirements/srd044-uname.md#r14)

<!-- case: uname_kernel_version -->
### uname_kernel_version

uname -v prints the kernel version string.

<!-- field: family -->
#### Family

uname

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -v
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: kernel version followed by newline
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd044-uname](../software-requirements/srd044-uname.md) [R1.5](../software-requirements/srd044-uname.md#r15)

<!-- case: uname_machine -->
### uname_machine

uname -m prints the machine hardware name.

<!-- field: family -->
#### Family

uname

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -m
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: machine hardware name followed by newline (e.g., arm64)
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd044-uname](../software-requirements/srd044-uname.md) [R1.6](../software-requirements/srd044-uname.md#r16)

<!-- case: uname_processor -->
### uname_processor

uname -p prints the processor type.

<!-- field: family -->
#### Family

uname

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -p
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: processor type or unknown followed by newline
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd044-uname](../software-requirements/srd044-uname.md) [R1.7](../software-requirements/srd044-uname.md#r17)

<!-- case: uname_hardware_platform -->
### uname_hardware_platform

uname -i prints the hardware platform.

<!-- field: family -->
#### Family

uname

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -i
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: hardware platform or unknown followed by newline
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd044-uname](../software-requirements/srd044-uname.md) [R1.8](../software-requirements/srd044-uname.md#r18)

<!-- case: uname_os -->
### uname_os

uname -o prints the operating system name.

<!-- field: family -->
#### Family

uname

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -o
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: operating system name followed by newline
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd044-uname](../software-requirements/srd044-uname.md) [R1.9](../software-requirements/srd044-uname.md#r19)

<!-- case: uname_all -->
### uname_all

uname -a prints all fields in canonical order.

<!-- field: family -->
#### Family

uname

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -a
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: all fields space-separated followed by newline
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd044-uname](../software-requirements/srd044-uname.md) [R2.1](../software-requirements/srd044-uname.md#r21)

<!-- case: uname_combined_flags -->
### uname_combined_flags

uname -sn prints kernel name and node name, space-separated.

<!-- field: family -->
#### Family

uname

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -sn
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: kernel name and hostname space-separated followed by newline
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd044-uname](../software-requirements/srd044-uname.md) [R2.2](../software-requirements/srd044-uname.md#r22)

<!-- case: uname_extra_operand -->
### uname_extra_operand

uname with a positional operand prints an error.

<!-- field: family -->
#### Family

uname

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

- [srd044-uname](../software-requirements/srd044-uname.md) [R3.1](../software-requirements/srd044-uname.md#r31)

<!-- case: arch_default -->
### arch_default

arch prints the machine hardware name.

<!-- field: family -->
#### Family

arch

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
- stdout: machine hardware name followed by newline (e.g., arm64)
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd045-arch](../software-requirements/srd045-arch.md) [R1.1](../software-requirements/srd045-arch.md#r11)

<!-- case: arch_extra_operand -->
### arch_extra_operand

arch with a positional operand prints an error.

<!-- field: family -->
#### Family

arch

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

- [srd045-arch](../software-requirements/srd045-arch.md) [R2.1](../software-requirements/srd045-arch.md#r21)

<!-- case: nproc_default -->
### nproc_default

nproc prints the available processor count.

<!-- field: family -->
#### Family

nproc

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
- stdout: numeric processor count followed by newline
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd046-nproc](../software-requirements/srd046-nproc.md) [R1.1](../software-requirements/srd046-nproc.md#r11)

<!-- case: nproc_all -->
### nproc_all

nproc --all prints the installed processor count.

<!-- field: family -->
#### Family

nproc

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. --all
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: numeric installed processor count followed by newline
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd046-nproc](../software-requirements/srd046-nproc.md) [R1.2](../software-requirements/srd046-nproc.md#r12)

<!-- case: nproc_ignore -->
### nproc_ignore

nproc --ignore=1 prints one fewer than the available count.

<!-- field: family -->
#### Family

nproc

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. --ignore=1
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: available count minus 1 followed by newline
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd046-nproc](../software-requirements/srd046-nproc.md) [R1.3](../software-requirements/srd046-nproc.md#r13)

<!-- case: nproc_all_ignore -->
### nproc_all_ignore

nproc --all --ignore=1 subtracts from the installed count.

<!-- field: family -->
#### Family

nproc

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. --all
  1. --ignore=1
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: installed count minus 1 followed by newline
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd046-nproc](../software-requirements/srd046-nproc.md) [R1.4](../software-requirements/srd046-nproc.md#r14)

<!-- case: nproc_extra_operand -->
### nproc_extra_operand

nproc with a positional operand prints an error.

<!-- field: family -->
#### Family

nproc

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

- [srd046-nproc](../software-requirements/srd046-nproc.md) [R2.1](../software-requirements/srd046-nproc.md#r21)

<!-- case: hostname_default -->
### hostname_default

hostname prints the system hostname.

<!-- field: family -->
#### Family

hostname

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
- stdout: system hostname followed by newline
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd047-hostname](../software-requirements/srd047-hostname.md) [R1.1](../software-requirements/srd047-hostname.md#r11)

<!-- case: hostname_extra_operand -->
### hostname_extra_operand

hostname with a positional operand prints an error.

<!-- field: family -->
#### Family

hostname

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

- [srd047-hostname](../software-requirements/srd047-hostname.md) [R2.1](../software-requirements/srd047-hostname.md#r21)

<!-- case: hostid_default -->
### hostid_default

hostid prints the 8-digit hexadecimal host identifier.

<!-- field: family -->
#### Family

hostid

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
- stdout: 8-digit lowercase hex number followed by newline
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd048-hostid](../software-requirements/srd048-hostid.md) [R1.1](../software-requirements/srd048-hostid.md#r11)

<!-- case: hostid_extra_operand -->
### hostid_extra_operand

hostid with a positional operand prints an error.

<!-- field: family -->
#### Family

hostid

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

- [srd048-hostid](../software-requirements/srd048-hostid.md) [R2.1](../software-requirements/srd048-hostid.md#r21)
