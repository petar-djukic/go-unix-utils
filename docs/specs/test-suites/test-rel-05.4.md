---
id: test-rel-05.4
title: "Test Suite: rel05.4 — md5sum, sha1sum, sha256sum, sha512sum"
release: rel05.4
---

<!-- field: traces -->
## Traces

- [rel05.4-uc001-md5sum](../use-cases/rel05.4-uc001-md5sum.md)
- [rel05.4-uc002-sha1sum](../use-cases/rel05.4-uc002-sha1sum.md)
- [rel05.4-uc003-sha256sum](../use-cases/rel05.4-uc003-sha256sum.md)
- [rel05.4-uc004-sha512sum](../use-cases/rel05.4-uc004-sha512sum.md)
- [srd030-md5sum](../software-requirements/srd030-md5sum.md) [R1](../software-requirements/srd030-md5sum.md#r1---digest-computation)
- [srd030-md5sum](../software-requirements/srd030-md5sum.md) [R2](../software-requirements/srd030-md5sum.md#r2---checksum-verification---check--c)
- [srd031-sha1sum](../software-requirements/srd031-sha1sum.md) [R1](../software-requirements/srd031-sha1sum.md#r1---digest-computation)
- [srd031-sha1sum](../software-requirements/srd031-sha1sum.md) [R2](../software-requirements/srd031-sha1sum.md#r2---checksum-verification---check--c)
- [srd032-sha256sum](../software-requirements/srd032-sha256sum.md) [R1](../software-requirements/srd032-sha256sum.md#r1---digest-computation)
- [srd032-sha256sum](../software-requirements/srd032-sha256sum.md) [R2](../software-requirements/srd032-sha256sum.md#r2---checksum-verification---check--c)
- [srd033-sha512sum](../software-requirements/srd033-sha512sum.md) [R1](../software-requirements/srd033-sha512sum.md#r1---digest-computation)
- [srd033-sha512sum](../software-requirements/srd033-sha512sum.md) [R2](../software-requirements/srd033-sha512sum.md#r2---checksum-verification---check--c)

<!-- field: preconditions -->
## Preconditions

- ./bin/md5sum, ./bin/sha1sum, ./bin/sha256sum, and ./bin/sha512sum exist (built via mage build).
- Reference binaries gmd5sum, gsha1sum, gsha256sum, and gsha512sum are installed via Homebrew (coreutils) and on PATH.
- Tests are run via go test ./cmd/md5sum/... ./cmd/sha1sum/... ./cmd/sha256sum/... ./cmd/sha512sum/... which invoke RunDiffTests from pkg/testutils.
- All tests use LC_ALL=C to eliminate locale-dependent divergence.
- No normalization is applied; all outputs are compared byte-for-byte.
- Test setup creates a known file (e.g. containing "hello\n") and a pre-computed checksum file for check-mode tests.

<!-- field: test_cases -->
## Test cases

<!-- case: md5sum_compute_stdin -->
### md5sum_compute_stdin

Compute MD5 of stdin; output is "HASH  -" in GNU text format.

<!-- field: family -->
#### Family

md5sum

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
- stdout: b1946ac92492d2347c6235b4d2611184  -
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd030-md5sum](../software-requirements/srd030-md5sum.md) [R1.1](../software-requirements/srd030-md5sum.md#r11)
- [srd030-md5sum](../software-requirements/srd030-md5sum.md) [R1.2](../software-requirements/srd030-md5sum.md#r12)

<!-- case: md5sum_compute_file -->
### md5sum_compute_file

Compute MD5 of a named file. Setup: hello.txt contains 'hello\n'.

<!-- field: family -->
#### Family

md5sum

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
- stdout: b1946ac92492d2347c6235b4d2611184  hello.txt
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd030-md5sum](../software-requirements/srd030-md5sum.md) [R1.1](../software-requirements/srd030-md5sum.md#r11)

<!-- case: md5sum_binary_mode -->
### md5sum_binary_mode

-b uses asterisk format: 'HASH *FILENAME'.

<!-- field: family -->
#### Family

md5sum

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -b
  1. hello.txt
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: b1946ac92492d2347c6235b4d2611184 *hello.txt
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd030-md5sum](../software-requirements/srd030-md5sum.md) [R3.1](../software-requirements/srd030-md5sum.md#r31)

<!-- case: md5sum_tag_format -->
### md5sum_tag_format

--tag uses BSD format: 'MD5 (FILENAME) = HASH'.

<!-- field: family -->
#### Family

md5sum

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. --tag
  1. hello.txt
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: MD5 (hello.txt) = b1946ac92492d2347c6235b4d2611184
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd030-md5sum](../software-requirements/srd030-md5sum.md) [R1.3](../software-requirements/srd030-md5sum.md#r13)

<!-- case: md5sum_check_valid -->
### md5sum_check_valid

--check on a valid checksum file exits 0 and prints OK. Setup: checksums.md5 contains the correct hash for hello.txt.

<!-- field: family -->
#### Family

md5sum

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. --check
  1. checksums.md5
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: "hello.txt: OK"
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd030-md5sum](../software-requirements/srd030-md5sum.md) [R2.1](../software-requirements/srd030-md5sum.md#r21)
- [srd030-md5sum](../software-requirements/srd030-md5sum.md) [R2.2](../software-requirements/srd030-md5sum.md#r22)

<!-- case: md5sum_check_failure -->
### md5sum_check_failure

--check on a file with wrong hash exits 1 and prints FAILED. Setup: bad.md5 contains an incorrect hash for hello.txt.

<!-- field: family -->
#### Family

md5sum

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. --check
  1. bad.md5
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 1
- stdout: "hello.txt: FAILED"
- stderr_contains: WARNING

<!-- field: traces -->
#### Traces

- [srd030-md5sum](../software-requirements/srd030-md5sum.md) [R2.2](../software-requirements/srd030-md5sum.md#r22)

<!-- case: sha1sum_compute_stdin -->
### sha1sum_compute_stdin

Compute SHA-1 of stdin.

<!-- field: family -->
#### Family

sha1sum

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
- stdout: f572d396fae9206628714fb2ce00f72e94f2258f  -
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd031-sha1sum](../software-requirements/srd031-sha1sum.md) [R1.1](../software-requirements/srd031-sha1sum.md#r11)
- [srd031-sha1sum](../software-requirements/srd031-sha1sum.md) [R1.2](../software-requirements/srd031-sha1sum.md#r12)

<!-- case: sha1sum_check_valid -->
### sha1sum_check_valid

--check on a valid SHA-1 checksum file exits 0.

<!-- field: family -->
#### Family

sha1sum

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. --check
  1. checksums.sha1
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: "hello.txt: OK"
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd031-sha1sum](../software-requirements/srd031-sha1sum.md) [R2.1](../software-requirements/srd031-sha1sum.md#r21)
- [srd031-sha1sum](../software-requirements/srd031-sha1sum.md) [R2.2](../software-requirements/srd031-sha1sum.md#r22)

<!-- case: sha1sum_tag_format -->
### sha1sum_tag_format

--tag uses BSD format: 'SHA1 (FILENAME) = HASH'.

<!-- field: family -->
#### Family

sha1sum

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. --tag
  1. hello.txt
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: SHA1 (hello.txt) = f572d396fae9206628714fb2ce00f72e94f2258f
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd031-sha1sum](../software-requirements/srd031-sha1sum.md) [R1.3](../software-requirements/srd031-sha1sum.md#r13)

<!-- case: sha256sum_compute_stdin -->
### sha256sum_compute_stdin

Compute SHA-256 of stdin.

<!-- field: family -->
#### Family

sha256sum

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
- stdout: 5891b5b522d5df086d0ff0b110fbd9d21bb4fc7163af34d08286a2e846f6be03  -
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd032-sha256sum](../software-requirements/srd032-sha256sum.md) [R1.1](../software-requirements/srd032-sha256sum.md#r11)
- [srd032-sha256sum](../software-requirements/srd032-sha256sum.md) [R1.2](../software-requirements/srd032-sha256sum.md#r12)

<!-- case: sha256sum_check_valid -->
### sha256sum_check_valid

--check on a valid SHA-256 checksum file exits 0.

<!-- field: family -->
#### Family

sha256sum

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. --check
  1. checksums.sha256
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: "hello.txt: OK"
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd032-sha256sum](../software-requirements/srd032-sha256sum.md) [R2.1](../software-requirements/srd032-sha256sum.md#r21)
- [srd032-sha256sum](../software-requirements/srd032-sha256sum.md) [R2.2](../software-requirements/srd032-sha256sum.md#r22)

<!-- case: sha256sum_tag_format -->
### sha256sum_tag_format

--tag uses BSD format: 'SHA256 (FILENAME) = HASH'.

<!-- field: family -->
#### Family

sha256sum

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. --tag
  1. hello.txt
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: SHA256 (hello.txt) = 5891b5b522d5df086d0ff0b110fbd9d21bb4fc7163af34d08286a2e846f6be03
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd032-sha256sum](../software-requirements/srd032-sha256sum.md) [R1.3](../software-requirements/srd032-sha256sum.md#r13)

<!-- case: sha512sum_compute_stdin -->
### sha512sum_compute_stdin

Compute SHA-512 of stdin.

<!-- field: family -->
#### Family

sha512sum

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
- stdout: e7c22b994c59d9cf2b48e549b1e24666636045930d3da7c1acb299d1c3b7f931f94aae41edda2c2b207a36e10f8bcb8d45223e54878f5b316e7ce3b6bc019629  -
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd033-sha512sum](../software-requirements/srd033-sha512sum.md) [R1.1](../software-requirements/srd033-sha512sum.md#r11)
- [srd033-sha512sum](../software-requirements/srd033-sha512sum.md) [R1.2](../software-requirements/srd033-sha512sum.md#r12)

<!-- case: sha512sum_check_valid -->
### sha512sum_check_valid

--check on a valid SHA-512 checksum file exits 0.

<!-- field: family -->
#### Family

sha512sum

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. --check
  1. checksums.sha512
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: "hello.txt: OK"
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd033-sha512sum](../software-requirements/srd033-sha512sum.md) [R2.1](../software-requirements/srd033-sha512sum.md#r21)
- [srd033-sha512sum](../software-requirements/srd033-sha512sum.md) [R2.2](../software-requirements/srd033-sha512sum.md#r22)

<!-- case: sha512sum_tag_format -->
### sha512sum_tag_format

--tag uses BSD format: 'SHA512 (FILENAME) = HASH'.

<!-- field: family -->
#### Family

sha512sum

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. --tag
  1. hello.txt
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: SHA512 (hello.txt) = e7c22b994c59d9cf2b48e549b1e24666636045930d3da7c1acb299d1c3b7f931f94aae41edda2c2b207a36e10f8bcb8d45223e54878f5b316e7ce3b6bc019629
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd033-sha512sum](../software-requirements/srd033-sha512sum.md) [R1.3](../software-requirements/srd033-sha512sum.md#r13)
