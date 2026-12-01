---
id: srd086-hashutil
title: "pkg/hashutil: Shared Hash Output and Verification Library"
---

<!-- field: problem -->
## Problem

Nine cmd/ utilities (md5sum, sha1sum, sha256sum, sha512sum, sha224sum, sha384sum,
b2sum, cksum, sum) share identical logic for formatting hash output in GNU text/binary
format, BSD tag format, and --check verification mode. In run 37, each utility
independently implemented ~300 lines of output formatting, checksum file parsing,
and --check/--warn/--quiet/--status flag handling. This duplication inflates stitch
task complexity and increases the risk of inconsistent behavior across utilities.

pkg/hashutil provides the shared output and verification logic. Each cmd/ utility
imports this package and supplies only the hash function and algorithm name; all
formatting, parsing, and verification behavior is delegated to pkg/hashutil.

<!-- field: goals -->
## Goals

- G1: Provide a generic hash output formatter that produces GNU text, GNU binary, and BSD tag formats for any hash algorithm.
- G2: Provide a checksum file parser and verifier that handles GNU and BSD tag format lines.
- G3: Provide --check mode flag handling (--warn, --quiet, --status) as reusable logic.

<!-- req: R1 -->
## R1 - Hash output formatting

<!-- req: R1.1 -->
### R1.1

Must provide a HashConfig struct that parameterizes the hash utility:

  type HashConfig struct {
      Algorithm   string          // e.g. "MD5", "SHA256", "BLAKE2b"
      NewHash     func() hash.Hash // factory for the hash function
      DigestLen   int             // expected hex digest length (e.g., 32 for MD5, 64 for SHA-256)
  }

<!-- req: R1.2 -->
### R1.2

Must provide func FormatGNU(digest, filename string, binary bool) string that returns "HASH  FILENAME" (text mode) or "HASH *FILENAME" (binary mode).

<!-- req: R1.3 -->
### R1.3

Must provide func FormatBSDTag(algorithm, filename, digest string) string that returns "ALGORITHM (FILENAME) = HASH".

<!-- req: R1.4 -->
### R1.4

Must provide func ComputeDigest(r io.Reader, cfg HashConfig) (string, error) that reads all bytes from r, computes the hash, and returns the lowercase hex-encoded digest string.

<!-- req: R2 -->
## R2 - Checksum verification

<!-- req: R2.1 -->
### R2.1

Must provide func ParseChecksumLine(line string, cfg HashConfig) (filename string, expectedDigest string, binary bool, err error) that parses a single line in GNU format ("HASH [ *]FILENAME") or BSD tag format ("ALGORITHM (FILENAME) = HASH"). Returns an error for malformed lines.

<!-- req: R2.2 -->
### R2.2

Must provide a CheckOptions struct for --check mode behavior:

  type CheckOptions struct {
      Warn   bool // print warning for malformed lines
      Quiet  bool // suppress OK lines
      Status bool // suppress all output, report only via exit code
  }

<!-- req: R2.3 -->
### R2.3

Must provide func VerifyChecksums(checksumFile string, cfg HashConfig, opts CheckOptions, stdout, stderr io.Writer) (ok bool, err error) that reads the checksum file, verifies each entry, prints results according to CheckOptions, and returns whether all checks passed.

<!-- req: R3 -->
## R3 - File processing

<!-- req: R3.1 -->
### R3.1

Must provide func DigestFiles(files []string, cfg HashConfig, binary bool, tag bool, stdout, stderr io.Writer) int that computes and prints digests for each file (or stdin when files is empty or contains "-"), returning the exit code (0 for success, 1 if any file failed).

<!-- req: R3.2 -->
### R3.2

Must continue processing remaining files when one file cannot be opened, printing an error to stderr for each failure.

<!-- field: non_goals -->
## Non-goals

- pkg/hashutil does not implement any specific hash algorithm; callers provide hash.Hash factories.
- pkg/hashutil does not handle SIGPIPE; each cmd/ utility calls pkg/sys.InstallSIGPIPEHandler independently.
- pkg/hashutil does not implement cksum's CRC-32 or sum's BSD/System V algorithms; those utilities use hashutil only for their non-CRC --algorithm modes.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

ComputeDigest with crypto/md5 on 'hello\n' returns the correct MD5 hex digest.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.4](#r14)

<!-- ac: AC2 -->
### AC2

FormatGNU produces 'HASH  file' in text mode and 'HASH *file' in binary mode.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- ac: AC3 -->
### AC3

FormatBSDTag produces 'MD5 (file) = HASH' format.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- ac: AC4 -->
### AC4

ParseChecksumLine correctly parses both GNU and BSD tag format lines.

<!-- field: traces -->
#### Traces

- [R2.1](#r21)

<!-- ac: AC5 -->
### AC5

VerifyChecksums returns false and prints FAILED when a digest mismatches.

<!-- field: traces -->
#### Traces

- [R2.2](#r22)
- [R2.3](#r23)

<!-- ac: AC6 -->
### AC6

DigestFiles processes multiple files, printing errors for missing ones and continuing.

<!-- field: traces -->
#### Traces

- [R3.1](#r31)
- [R3.2](#r32)

<!-- ac: AC7 -->
### AC7

pkg/hashutil compiles with no warnings under golangci-lint.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)
- [R2.1](#r21)
- [R2.2](#r22)
- [R2.3](#r23)
- [R3.1](#r31)
- [R3.2](#r32)

<!-- field: external_contracts | form: "tree" -->
## External contracts

- exports:
  1. - name: HashConfig
     - signature: type HashConfig struct { Algorithm string; NewHash func() hash.Hash; DigestLen int }
  1. - name: CheckOptions
     - signature: type CheckOptions struct { Warn bool; Quiet bool; Status bool }
  1. - name: FormatGNU
     - signature: func FormatGNU(digest, filename string, binary bool) string
  1. - name: FormatBSDTag
     - signature: func FormatBSDTag(algorithm, filename, digest string) string
  1. - name: ComputeDigest
     - signature: func ComputeDigest(r io.Reader, cfg HashConfig) (string, error)
  1. - name: ParseChecksumLine
     - signature: func ParseChecksumLine(line string, cfg HashConfig) (filename, expectedDigest string, binary bool, err error)
  1. - name: VerifyChecksums
     - signature: func VerifyChecksums(checksumFile string, cfg HashConfig, opts CheckOptions, stdout, stderr io.Writer) (bool, error)
  1. - name: DigestFiles
     - signature: func DigestFiles(files []string, cfg HashConfig, binary, tag bool, stdout, stderr io.Writer) int
- imports:
  1. hash
  1. io
  1. os
  1. fmt
  1. encoding/hex
  1. bufio
  1. strings
  1. regexp
- import_constraints:
  1. Must not import any cmd/ package.
  1. Must not import any other pkg/ package.
