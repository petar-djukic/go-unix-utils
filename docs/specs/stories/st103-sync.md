---
id: st103-sync
title: "sync meets srd085-sync R1 to R2: Synchronization modes; Exit codes and SIGPIPE"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep080-sync
- as_a: user of GNU coreutils' sync
- i_want: a Go sync that behaves as gsync does for Synchronization modes; Exit codes and SIGPIPE
- so_that: the Go sync replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 3
- rank: 103
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd085-sync.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd085-sync.md#r2

<!-- field: problem -->
## Problem

srd085-sync specifies sync R1 to R2, and the use case and test suite (rel10.0-uc004-sync, test-rel10.0) give the flow and the differential cases. This story builds cmd/sync to meet srd085-sync R1 to R2, and its tests compare it with gsync.

<!-- field: goals -->
## Goals

- G1: cmd/sync matches gsync byte for byte on srd085-sync R1 to R2.

<!-- req: R1 -->
## R1 - srd085-sync R1 to R2

<!-- req: R1.1 -->
### R1.1

cmd/sync meets srd085-sync R1: Synchronization modes (4 items).

<!-- req: R1.2 -->
### R1.2

cmd/sync meets srd085-sync R2: Exit codes and SIGPIPE (3 items).

<!-- field: non_goals -->
## Non-goals

- What srd085-sync leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/sync's differential tests for srd085-sync R1 pass against gsync.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/sync/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/sync's differential tests for srd085-sync R2 pass against gsync.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/sync/...

<!-- field: applicability -->
#### Applicability

local
