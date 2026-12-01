---
id: test-rel-09.1
title: "Test Suite: rel09.1 — base32, base64, basenc"
release: rel09.1
---

<!-- field: traces -->
## Traces

- [rel09.1-uc001-base32](../use-cases/rel09.1-uc001-base32.md)
- [rel09.1-uc002-base64](../use-cases/rel09.1-uc002-base64.md)
- [rel09.1-uc003-basenc](../use-cases/rel09.1-uc003-basenc.md)
- [srd079-base32](../software-requirements/srd079-base32.md) [R1](../software-requirements/srd079-base32.md#r1---encoding)
- [srd079-base32](../software-requirements/srd079-base32.md) [R2](../software-requirements/srd079-base32.md#r2---decoding)
- [srd079-base32](../software-requirements/srd079-base32.md) [R3](../software-requirements/srd079-base32.md#r3---exit-codes-and-sigpipe)
- [srd080-base64](../software-requirements/srd080-base64.md) [R1](../software-requirements/srd080-base64.md#r1---encoding)
- [srd080-base64](../software-requirements/srd080-base64.md) [R2](../software-requirements/srd080-base64.md#r2---decoding)
- [srd080-base64](../software-requirements/srd080-base64.md) [R3](../software-requirements/srd080-base64.md#r3---exit-codes-and-sigpipe)
- [srd081-basenc](../software-requirements/srd081-basenc.md) [R1](../software-requirements/srd081-basenc.md#r1---encoding-schemes)
- [srd081-basenc](../software-requirements/srd081-basenc.md) [R2](../software-requirements/srd081-basenc.md#r2---additional-encodings-and-options)
- [srd081-basenc](../software-requirements/srd081-basenc.md) [R3](../software-requirements/srd081-basenc.md#r3---input-handling-and-error-cases)

<!-- field: preconditions -->
## Preconditions

- Go binary for each utility is built via go build -o bin/<name> ./cmd/<name>/
- Reference binaries installed via Homebrew: gbase32, gbase64, gbasenc (coreutils package)
- Tests use LC_ALL=C for deterministic output

<!-- field: test_cases -->
## Test cases

<!-- case: base32_encode_stdin -->
### base32_encode_stdin

base32 encodes stdin to Base32

<!-- field: family -->
#### Family

base32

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

- [srd079-base32](../software-requirements/srd079-base32.md) [R1.1](../software-requirements/srd079-base32.md#r11)
- [srd079-base32](../software-requirements/srd079-base32.md) [R1.2](../software-requirements/srd079-base32.md#r12)

<!-- case: base32_decode -->
### base32_decode

base32 -d decodes Base32 input

<!-- field: family -->
#### Family

base32

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -d
- stdin: NBSWY3DPEB3W64TMMQ======
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: ""
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd079-base32](../software-requirements/srd079-base32.md) [R2.1](../software-requirements/srd079-base32.md#r21)
- [srd079-base32](../software-requirements/srd079-base32.md) [R2.2](../software-requirements/srd079-base32.md#r22)

<!-- case: base32_wrap_zero -->
### base32_wrap_zero

base32 -w 0 disables line wrapping

<!-- field: family -->
#### Family

base32

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -w
  1. "0"
- stdin: hello world this is a longer string
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: ""
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd079-base32](../software-requirements/srd079-base32.md) [R1.3](../software-requirements/srd079-base32.md#r13)

<!-- case: base64_encode_stdin -->
### base64_encode_stdin

base64 encodes stdin to Base64

<!-- field: family -->
#### Family

base64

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

- [srd080-base64](../software-requirements/srd080-base64.md) [R1.1](../software-requirements/srd080-base64.md#r11)
- [srd080-base64](../software-requirements/srd080-base64.md) [R1.2](../software-requirements/srd080-base64.md#r12)

<!-- case: base64_decode -->
### base64_decode

base64 -d decodes Base64 input

<!-- field: family -->
#### Family

base64

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -d
- stdin: aGVsbG8K
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: ""
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd080-base64](../software-requirements/srd080-base64.md) [R2.1](../software-requirements/srd080-base64.md#r21)
- [srd080-base64](../software-requirements/srd080-base64.md) [R2.2](../software-requirements/srd080-base64.md#r22)

<!-- case: base64_wrap_zero -->
### base64_wrap_zero

base64 -w 0 disables line wrapping

<!-- field: family -->
#### Family

base64

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -w
  1. "0"
- stdin: hello world this is a longer string
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: ""
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd080-base64](../software-requirements/srd080-base64.md) [R1.3](../software-requirements/srd080-base64.md#r13)

<!-- case: basenc_base64 -->
### basenc_base64

basenc --base64 encodes to Base64

<!-- field: family -->
#### Family

basenc

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. --base64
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

- [srd081-basenc](../software-requirements/srd081-basenc.md) [R1.1](../software-requirements/srd081-basenc.md#r11)

<!-- case: basenc_base16 -->
### basenc_base16

basenc --base16 encodes to hex

<!-- field: family -->
#### Family

basenc

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. --base16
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

- [srd081-basenc](../software-requirements/srd081-basenc.md) [R2.1](../software-requirements/srd081-basenc.md#r21)

<!-- case: basenc_base64url -->
### basenc_base64url

basenc --base64url encodes with URL-safe alphabet

<!-- field: family -->
#### Family

basenc

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. --base64url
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

- [srd081-basenc](../software-requirements/srd081-basenc.md) [R1.2](../software-requirements/srd081-basenc.md#r12)

<!-- case: basenc_base32hex -->
### basenc_base32hex

basenc --base32hex encodes with extended hex Base32

<!-- field: family -->
#### Family

basenc

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. --base32hex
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

- [srd081-basenc](../software-requirements/srd081-basenc.md) [R1.4](../software-requirements/srd081-basenc.md#r14)

<!-- case: basenc_decode -->
### basenc_decode

basenc --base64 -d decodes Base64 input

<!-- field: family -->
#### Family

basenc

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. --base64
  1. -d
- stdin: aGVsbG8K
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: ""
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd081-basenc](../software-requirements/srd081-basenc.md) [R2.3](../software-requirements/srd081-basenc.md#r23)
