---
id: srd087-sizeparse
title: "pkg/sizeparse: Size String Parser with Unit Suffixes"
---

<!-- field: problem -->
## Problem

Eight cmd/ utilities (head, tail, split, truncate, numfmt, du, sort, od) need to parse
size strings with unit suffixes (K, M, G, T for powers of 1024; KB, MB, GB for powers
of 1000; b for 512). In run 37, each utility independently implemented suffix parsing
with slight variations, totaling ~50 lines per utility. This duplication risks
inconsistent suffix handling across utilities.

pkg/sizeparse provides a single parser that handles all GNU coreutils suffix
conventions. Each cmd/ utility imports this package instead of reimplementing suffix
multiplication.

<!-- field: goals -->
## Goals

- G1: Parse size strings with binary (IEC) and decimal (SI) unit suffixes.
- G2: Support the full GNU coreutils suffix set including b, K, KiB, KB, M, MiB, MB, G, GiB, GB, T, TiB, TB, P, PiB, PB, E, EiB, EB, Z, ZiB, ZB, Y, YiB, YB.
- G3: Support optional sign prefixes (+, -) for relative size adjustments.

<!-- req: R1 -->
## R1 - Size parsing

<!-- req: R1.1 -->
### R1.1

Must provide func Parse(s string) (int64, error) that parses a size string
consisting of an optional sign (+ or -), a decimal integer, and an optional
unit suffix. Returns the size in bytes. Returns an error for invalid input.

<!-- req: R1.2 -->
### R1.2

Must support binary (IEC) suffixes: K or KiB (1024), M or MiB (1024^2),
G or GiB (1024^3), T or TiB (1024^4), P or PiB (1024^5), E or EiB (1024^6),
Z or ZiB (1024^7), Y or YiB (1024^8). Must also support b (512) for
POSIX compatibility.

<!-- req: R1.3 -->
### R1.3

Must support decimal (SI) suffixes: KB (1000), MB (1000^2), GB (1000^3),
TB (1000^4), PB (1000^5), EB (1000^6), ZB (1000^7), YB (1000^8).

<!-- req: R1.4 -->
### R1.4

Must preserve the sign in the returned value. "+100K" returns +102400, "-50M" returns -52428800. No sign prefix means positive.

<!-- req: R2 -->
## R2 - Extended parsing options

<!-- req: R2.1 -->
### R2.1

Must provide func ParseWithOptions(s string, opts ParseOptions) (int64, error)
where ParseOptions allows configuring behavior:

  type ParseOptions struct {
      AllowSign    bool // allow +/- prefix (default false for Parse)
      DefaultUnit  int64 // multiplier when no suffix given (default 1)
  }

<!-- req: R2.2 -->
### R2.2

ParseWithOptions with DefaultUnit=1024 and input '5' returns 5120 (5 * 1024). This supports utilities like du where the default unit is blocks.

<!-- req: R3 -->
## R3 - Constraints

<!-- req: R3.1 -->
### R3.1

Must return an error when the numeric part overflows int64.

<!-- req: R3.2 -->
### R3.2

Must return an error when the suffix is not recognized.

<!-- field: non_goals -->
## Non-goals

- pkg/sizeparse does not format sizes for output; use pkg/format.HumanSize for that.
- pkg/sizeparse does not handle floating-point sizes.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

Parse('100K') returns 102400.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)

<!-- ac: AC2 -->
### AC2

Parse('5MB') returns 5000000.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.3](#r13)

<!-- ac: AC3 -->
### AC3

ParseWithOptions('+50M', ParseOptions{AllowSign: true}) returns 52428800.

<!-- field: traces -->
#### Traces

- [R1.4](#r14)
- [R2.1](#r21)

<!-- ac: AC4 -->
### AC4

Parse('invalid') returns an error.

<!-- field: traces -->
#### Traces

- [R3.2](#r32)

<!-- ac: AC5 -->
### AC5

pkg/sizeparse compiles with no warnings under golangci-lint.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)
- [R2.1](#r21)
- [R2.2](#r22)
- [R3.1](#r31)
- [R3.2](#r32)

<!-- field: external_contracts | form: "tree" -->
## External contracts

- exports:
  1. - name: ParseOptions
     - signature: type ParseOptions struct { AllowSign bool; DefaultUnit int64 }
  1. - name: Parse
     - signature: func Parse(s string) (int64, error)
  1. - name: ParseWithOptions
     - signature: func ParseWithOptions(s string, opts ParseOptions) (int64, error)
- imports:
  1. fmt
  1. strconv
  1. strings
- import_constraints:
  1. Must not import any cmd/ package.
  1. Must not import any other pkg/ package.
