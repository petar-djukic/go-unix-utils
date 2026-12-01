---
id: srd088-encutil
title: "pkg/encutil: Shared Encoding and Decoding Library"
---

<!-- field: problem -->
## Problem

Three cmd/ utilities (base32, base64, basenc) share identical logic for encoding stdin
or file input, decoding with whitespace and garbage tolerance, and wrapping output at
a configurable column width. Without a shared package, each utility reimplements the
read-encode-wrap-write pipeline and the decode-ignore-garbage pipeline.

pkg/encutil provides the shared encoding/decoding pipeline. Each cmd/ utility imports
this package and supplies the encoding scheme; all I/O, wrapping, and error handling
is delegated to pkg/encutil.

<!-- field: goals -->
## Goals

- G1: Provide a generic encode pipeline that reads input, encodes it, and writes wrapped output.
- G2: Provide a generic decode pipeline that reads encoded input, optionally ignores garbage, and writes decoded output.
- G3: Support configurable wrap width and encoding schemes.

<!-- req: R1 -->
## R1 - Encoding pipeline

<!-- req: R1.1 -->
### R1.1

Must provide an EncoderConfig struct:

  type EncoderConfig struct {
      Encode   func(src []byte) string  // encoding function
      WrapCol  int                       // wrap column (0 = no wrap, default 76)
  }

<!-- req: R1.2 -->
### R1.2

Must provide func Encode(r io.Reader, w io.Writer, cfg EncoderConfig) error that reads all input from r, encodes it using cfg.Encode, wraps the output at cfg.WrapCol characters per line, and writes to w.

<!-- req: R1.3 -->
### R1.3

When WrapCol is 0, must write the entire encoded output as a single line followed by a newline.

<!-- req: R2 -->
## R2 - Decoding pipeline

<!-- req: R2.1 -->
### R2.1

Must provide a DecoderConfig struct:

  type DecoderConfig struct {
      Decode        func(src string) ([]byte, error) // decoding function
      IgnoreGarbage bool                              // ignore non-alphabet characters
  }

<!-- req: R2.2 -->
### R2.2

Must provide func Decode(r io.Reader, w io.Writer, cfg DecoderConfig) error that reads all encoded input from r, strips whitespace, optionally strips non-alphabet characters (when IgnoreGarbage is true), decodes, and writes the binary result to w.

<!-- req: R2.3 -->
### R2.3

Must return an error when the input contains invalid characters and IgnoreGarbage is false.

<!-- req: R3 -->
## R3 - File handling

<!-- req: R3.1 -->
### R3.1

Must provide func OpenInput(filename string) (io.ReadCloser, error) that opens the named file, or returns os.Stdin when filename is empty or "-".

<!-- req: R3.2 -->
### R3.2

Must exit 1 when the input file cannot be opened, printing an error to stderr.

<!-- field: non_goals -->
## Non-goals

- pkg/encutil does not implement any specific encoding scheme; callers provide encode/decode functions.
- pkg/encutil does not handle SIGPIPE; each cmd/ utility calls pkg/sys.InstallSIGPIPEHandler independently.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

Encode with Base64 encoder wraps at 76 characters by default.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)

<!-- ac: AC2 -->
### AC2

Encode with WrapCol=0 produces single-line output.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- ac: AC3 -->
### AC3

Decode with Base64 decoder and IgnoreGarbage=true ignores non-alphabet characters.

<!-- field: traces -->
#### Traces

- [R2.1](#r21)
- [R2.2](#r22)
- [R2.3](#r23)

<!-- ac: AC4 -->
### AC4

Decode with IgnoreGarbage=false returns error on invalid input.

<!-- field: traces -->
#### Traces

- [R2.3](#r23)

<!-- ac: AC5 -->
### AC5

OpenInput('-') returns os.Stdin.

<!-- field: traces -->
#### Traces

- [R3.1](#r31)

<!-- ac: AC6 -->
### AC6

pkg/encutil compiles with no warnings under golangci-lint.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R2.1](#r21)
- [R2.2](#r22)
- [R2.3](#r23)
- [R3.1](#r31)
- [R3.2](#r32)

<!-- field: external_contracts | form: "tree" -->
## External contracts

- exports:
  1. - name: EncoderConfig
     - signature: type EncoderConfig struct { Encode func([]byte) string; WrapCol int }
  1. - name: DecoderConfig
     - signature: type DecoderConfig struct { Decode func(string) ([]byte, error); IgnoreGarbage bool }
  1. - name: Encode
     - signature: func Encode(r io.Reader, w io.Writer, cfg EncoderConfig) error
  1. - name: Decode
     - signature: func Decode(r io.Reader, w io.Writer, cfg DecoderConfig) error
  1. - name: OpenInput
     - signature: func OpenInput(filename string) (io.ReadCloser, error)
- imports:
  1. io
  1. os
  1. bufio
  1. strings
- import_constraints:
  1. Must not import any cmd/ package.
  1. Must not import any other pkg/ package.
