---
id: st115-chroot
title: "chroot meets srd100-chroot R1 to R2: Chroot execution; Exit codes"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep092-chroot
- as_a: user of GNU coreutils' chroot
- i_want: a Go chroot that behaves as gchroot does for Chroot execution; Exit codes
- so_that: the Go chroot replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 2
- rank: 115
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd100-chroot.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd100-chroot.md#r2

<!-- field: problem -->
## Problem

srd100-chroot specifies chroot R1 to R2, and the use case and test suite (rel12.0-uc002-chroot, test-rel12.0) give the flow and the differential cases. This story builds cmd/chroot to meet srd100-chroot R1 to R2, and its tests compare it with gchroot.

<!-- field: goals -->
## Goals

- G1: cmd/chroot matches gchroot byte for byte on srd100-chroot R1 to R2.

<!-- req: R1 -->
## R1 - srd100-chroot R1 to R2

<!-- req: R1.1 -->
### R1.1

cmd/chroot meets srd100-chroot R1: Chroot execution (3 items).

<!-- req: R1.2 -->
### R1.2

cmd/chroot meets srd100-chroot R2: Exit codes (3 items).

<!-- field: non_goals -->
## Non-goals

- What srd100-chroot leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/chroot's differential tests for srd100-chroot R1 pass against gchroot.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/chroot/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/chroot's differential tests for srd100-chroot R2 pass against gchroot.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/chroot/...

<!-- field: applicability -->
#### Applicability

local
