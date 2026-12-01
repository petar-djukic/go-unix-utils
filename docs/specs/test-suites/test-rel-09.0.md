---
id: test-rel-09.0
title: "Test Suite: rel09.0 — sha224sum, sha384sum, b2sum, cksum, sum"
release: rel09.0
---

<!-- field: traces -->
## Traces

- [rel09.0-uc001-sha224sum](../use-cases/rel09.0-uc001-sha224sum.md)
- [rel09.0-uc002-sha384sum](../use-cases/rel09.0-uc002-sha384sum.md)
- [rel09.0-uc003-b2sum](../use-cases/rel09.0-uc003-b2sum.md)
- [rel09.0-uc004-cksum](../use-cases/rel09.0-uc004-cksum.md)
- [rel09.0-uc005-sum](../use-cases/rel09.0-uc005-sum.md)
- [srd074-sha224sum](../software-requirements/srd074-sha224sum.md) [R1](../software-requirements/srd074-sha224sum.md#r1---digest-computation)
- [srd074-sha224sum](../software-requirements/srd074-sha224sum.md) [R2](../software-requirements/srd074-sha224sum.md#r2---checksum-verification---check--c)
- [srd074-sha224sum](../software-requirements/srd074-sha224sum.md) [R3](../software-requirements/srd074-sha224sum.md#r3---binary-and-text-mode-flags)
- [srd074-sha224sum](../software-requirements/srd074-sha224sum.md) [R4](../software-requirements/srd074-sha224sum.md#r4---exit-codes-and-sigpipe)
- [srd075-sha384sum](../software-requirements/srd075-sha384sum.md) [R1](../software-requirements/srd075-sha384sum.md#r1---digest-computation)
- [srd075-sha384sum](../software-requirements/srd075-sha384sum.md) [R2](../software-requirements/srd075-sha384sum.md#r2---checksum-verification---check--c)
- [srd075-sha384sum](../software-requirements/srd075-sha384sum.md) [R3](../software-requirements/srd075-sha384sum.md#r3---binary-and-text-mode-flags)
- [srd075-sha384sum](../software-requirements/srd075-sha384sum.md) [R4](../software-requirements/srd075-sha384sum.md#r4---exit-codes-and-sigpipe)
- [srd076-b2sum](../software-requirements/srd076-b2sum.md) [R1](../software-requirements/srd076-b2sum.md#r1---digest-computation)
- [srd076-b2sum](../software-requirements/srd076-b2sum.md) [R2](../software-requirements/srd076-b2sum.md#r2---checksum-verification---check--c)
- [srd076-b2sum](../software-requirements/srd076-b2sum.md) [R3](../software-requirements/srd076-b2sum.md#r3---output-format-and-digest-length)
- [srd076-b2sum](../software-requirements/srd076-b2sum.md) [R4](../software-requirements/srd076-b2sum.md#r4---exit-codes-and-sigpipe)
- [srd077-cksum](../software-requirements/srd077-cksum.md) [R1](../software-requirements/srd077-cksum.md#r1---default-crc-checksum)
- [srd077-cksum](../software-requirements/srd077-cksum.md) [R2](../software-requirements/srd077-cksum.md#r2---algorithm-selection-and-output-format)
- [srd077-cksum](../software-requirements/srd077-cksum.md) [R3](../software-requirements/srd077-cksum.md#r3---exit-codes-and-sigpipe)
- [srd078-sum](../software-requirements/srd078-sum.md) [R1](../software-requirements/srd078-sum.md#r1---default-checksum-computation)
- [srd078-sum](../software-requirements/srd078-sum.md) [R2](../software-requirements/srd078-sum.md#r2---algorithm-selection)
- [srd078-sum](../software-requirements/srd078-sum.md) [R3](../software-requirements/srd078-sum.md#r3---exit-codes-and-sigpipe)

<!-- field: preconditions -->
## Preconditions

- Go binary for each utility is built via go build -o bin/<name> ./cmd/<name>/
- Reference binaries installed via Homebrew: gsha224sum, gsha384sum, gb2sum, gcksum, gsum (coreutils package)
- Tests use LC_ALL=C for deterministic output

<!-- field: test_cases -->
## Test cases

<!-- case: sha224sum_compute_stdin -->
### sha224sum_compute_stdin

sha224sum on stdin produces SHA-224 hash in GNU text format

<!-- field: family -->
#### Family

sha224sum

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args: []
- stdin: hello
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: ""
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd074-sha224sum](../software-requirements/srd074-sha224sum.md) [R1.1](../software-requirements/srd074-sha224sum.md#r11)
- [srd074-sha224sum](../software-requirements/srd074-sha224sum.md) [R1.2](../software-requirements/srd074-sha224sum.md#r12)

<!-- case: sha224sum_compute_file -->
### sha224sum_compute_file

sha224sum on a named file produces correct hash and filename

<!-- field: family -->
#### Family

sha224sum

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

- [srd074-sha224sum](../software-requirements/srd074-sha224sum.md) [R1.1](../software-requirements/srd074-sha224sum.md#r11)

<!-- case: sha224sum_check_valid -->
### sha224sum_check_valid

sha224sum --check with correct checksums exits 0 and prints OK

<!-- field: family -->
#### Family

sha224sum

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. --check
  1. sums.txt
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

- [srd074-sha224sum](../software-requirements/srd074-sha224sum.md) [R2.1](../software-requirements/srd074-sha224sum.md#r21)
- [srd074-sha224sum](../software-requirements/srd074-sha224sum.md) [R2.2](../software-requirements/srd074-sha224sum.md#r22)

<!-- case: sha224sum_tag_format -->
### sha224sum_tag_format

sha224sum --tag produces BSD-style tagged output

<!-- field: family -->
#### Family

sha224sum

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. --tag
- stdin: hello
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: ""
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd074-sha224sum](../software-requirements/srd074-sha224sum.md) [R1.3](../software-requirements/srd074-sha224sum.md#r13)

<!-- case: sha384sum_compute_stdin -->
### sha384sum_compute_stdin

sha384sum on stdin produces SHA-384 hash in GNU text format

<!-- field: family -->
#### Family

sha384sum

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args: []
- stdin: hello
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: ""
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd075-sha384sum](../software-requirements/srd075-sha384sum.md) [R1.1](../software-requirements/srd075-sha384sum.md#r11)
- [srd075-sha384sum](../software-requirements/srd075-sha384sum.md) [R1.2](../software-requirements/srd075-sha384sum.md#r12)

<!-- case: sha384sum_compute_file -->
### sha384sum_compute_file

sha384sum on a named file produces correct hash and filename

<!-- field: family -->
#### Family

sha384sum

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

- [srd075-sha384sum](../software-requirements/srd075-sha384sum.md) [R1.1](../software-requirements/srd075-sha384sum.md#r11)

<!-- case: sha384sum_check_valid -->
### sha384sum_check_valid

sha384sum --check with correct checksums exits 0 and prints OK

<!-- field: family -->
#### Family

sha384sum

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. --check
  1. sums.txt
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

- [srd075-sha384sum](../software-requirements/srd075-sha384sum.md) [R2.1](../software-requirements/srd075-sha384sum.md#r21)
- [srd075-sha384sum](../software-requirements/srd075-sha384sum.md) [R2.2](../software-requirements/srd075-sha384sum.md#r22)

<!-- case: sha384sum_tag_format -->
### sha384sum_tag_format

sha384sum --tag produces BSD-style tagged output

<!-- field: family -->
#### Family

sha384sum

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. --tag
- stdin: hello
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: ""
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd075-sha384sum](../software-requirements/srd075-sha384sum.md) [R1.3](../software-requirements/srd075-sha384sum.md#r13)

<!-- case: b2sum_compute_stdin -->
### b2sum_compute_stdin

b2sum on stdin produces BLAKE2b-512 hash in GNU text format

<!-- field: family -->
#### Family

b2sum

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args: []
- stdin: hello
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: ""
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd076-b2sum](../software-requirements/srd076-b2sum.md) [R1.1](../software-requirements/srd076-b2sum.md#r11)
- [srd076-b2sum](../software-requirements/srd076-b2sum.md) [R1.2](../software-requirements/srd076-b2sum.md#r12)

<!-- case: b2sum_compute_file -->
### b2sum_compute_file

b2sum on a named file produces correct hash and filename

<!-- field: family -->
#### Family

b2sum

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

- [srd076-b2sum](../software-requirements/srd076-b2sum.md) [R1.1](../software-requirements/srd076-b2sum.md#r11)

<!-- case: b2sum_length_256 -->
### b2sum_length_256

b2sum --length=256 produces a shorter hex digest

<!-- field: family -->
#### Family

b2sum

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. --length=256
- stdin: hello
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: ""
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd076-b2sum](../software-requirements/srd076-b2sum.md) [R3.3](../software-requirements/srd076-b2sum.md#r33)

<!-- case: b2sum_check_valid -->
### b2sum_check_valid

b2sum --check with correct checksums exits 0 and prints OK

<!-- field: family -->
#### Family

b2sum

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. --check
  1. sums.txt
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

- [srd076-b2sum](../software-requirements/srd076-b2sum.md) [R2.1](../software-requirements/srd076-b2sum.md#r21)
- [srd076-b2sum](../software-requirements/srd076-b2sum.md) [R2.2](../software-requirements/srd076-b2sum.md#r22)

<!-- case: cksum_default_crc -->
### cksum_default_crc

cksum on stdin produces CRC checksum and byte count

<!-- field: family -->
#### Family

cksum

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args: []
- stdin: hello
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: ""
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd077-cksum](../software-requirements/srd077-cksum.md) [R1.1](../software-requirements/srd077-cksum.md#r11)
- [srd077-cksum](../software-requirements/srd077-cksum.md) [R1.2](../software-requirements/srd077-cksum.md#r12)

<!-- case: cksum_file -->
### cksum_file

cksum on a named file produces checksum, byte count, and filename

<!-- field: family -->
#### Family

cksum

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

- [srd077-cksum](../software-requirements/srd077-cksum.md) [R1.1](../software-requirements/srd077-cksum.md#r11)
- [srd077-cksum](../software-requirements/srd077-cksum.md) [R1.3](../software-requirements/srd077-cksum.md#r13)

<!-- case: cksum_algorithm_sha256 -->
### cksum_algorithm_sha256

cksum --algorithm=sha256 produces tagged SHA-256 output

<!-- field: family -->
#### Family

cksum

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. --algorithm=sha256
- stdin: hello
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: ""
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd077-cksum](../software-requirements/srd077-cksum.md) [R2.1](../software-requirements/srd077-cksum.md#r21)

<!-- case: sum_default_bsd -->
### sum_default_bsd

sum on stdin produces BSD checksum and block count

<!-- field: family -->
#### Family

sum

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args: []
- stdin: hello
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: ""
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd078-sum](../software-requirements/srd078-sum.md) [R1.1](../software-requirements/srd078-sum.md#r11)
- [srd078-sum](../software-requirements/srd078-sum.md) [R1.2](../software-requirements/srd078-sum.md#r12)

<!-- case: sum_file -->
### sum_file

sum on a named file produces checksum, block count, and filename

<!-- field: family -->
#### Family

sum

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

- [srd078-sum](../software-requirements/srd078-sum.md) [R1.1](../software-requirements/srd078-sum.md#r11)
- [srd078-sum](../software-requirements/srd078-sum.md) [R1.3](../software-requirements/srd078-sum.md#r13)

<!-- case: sum_sysv -->
### sum_sysv

sum -s produces System V checksum with 512-byte block count

<!-- field: family -->
#### Family

sum

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -s
- stdin: hello
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: ""
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd078-sum](../software-requirements/srd078-sum.md) [R2.2](../software-requirements/srd078-sum.md#r22)
