---
id: ep001-foundation
title: "The shared packages and the build every utility depends on"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- horizon: 2026-W49..2026-W50
- parent: in001-agent-built-parity

<!-- field: problem -->
## Problem

Every utility's tests run through pkg/testutils' differential harness, and most utilities use pkg/sys and pkg/format; the checksum, size, and encoding utilities share pkg/hashutil, pkg/sizeparse, and pkg/encutil. They come first, so the utility epics build on them. The tree holds no code: the agents build these from their SRDs.

<!-- field: goals -->
## Goals

- G1: The shared packages, cmd/version, and the magefiles are built from their SRDs and pass the merge checks.

<!-- req: R1 -->
## R1 - The shared packages

<!-- req: R1.1 -->
### R1.1

pkg/testutils, differential testing harness, as srd001-testutils specifies (st001-testutils-1, st002-testutils-2).

<!-- req: R1.2 -->
### R1.2

pkg/sys, syscall abstractions, as srd002-sys specifies (st003-sys).

<!-- req: R1.3 -->
### R1.3

pkg/format, output formatting, as srd003-format specifies (st004-format-1, st005-format-2).

<!-- req: R1.4 -->
### R1.4

pkg/hashutil, shared hash output and verification library, as srd086-hashutil specifies (st006-hashutil).

<!-- req: R1.5 -->
### R1.5

pkg/sizeparse, size string parser with unit suffixes, as srd087-sizeparse specifies (st007-sizeparse).

<!-- req: R1.6 -->
### R1.6

pkg/encutil, shared encoding and decoding library, as srd088-encutil specifies (st008-encutil).

<!-- req: R1.7 -->
### R1.7

cmd/version, version identity binary, as srd059-version specifies (st009-version).

<!-- req: R1.8 -->
### R1.8

magefiles, build lifecycle targets (scaffold-provided), as srd011-magefiles specifies (st010-magefiles).

<!-- field: non_goals -->
## Non-goals

- Any utility's own behaviour, which its epic holds.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./pkg/... passes, and the build's targets run.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)
- [R1.5](#r15)
- [R1.6](#r16)
- [R1.7](#r17)
- [R1.8](#r18)

<!-- field: tests -->
#### Tests

- go test ./pkg/...

<!-- field: applicability -->
#### Applicability

local
