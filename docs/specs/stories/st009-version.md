---
id: st009-version
title: "cmd/version meets srd059-version R1: cmd/version binary"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep001-foundation
- as_a: coding agent building a go-unix-utils utility
- i_want: cmd/version built as srd059-version R1 specifies
- so_that: the utilities build on one shared, tested implementation
- points: 2
- rank: 9
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd059-version.md#r1

<!-- field: problem -->
## Problem

cmd/version (Version Identity Binary) is specified by srd059-version. It has no code yet, and this story builds srd059-version R1.

<!-- field: goals -->
## Goals

- G1: cmd/version meets srd059-version R1.

<!-- req: R1 -->
## R1 - srd059-version R1

<!-- req: R1.1 -->
### R1.1

cmd/version meets srd059-version R1: cmd/version binary (5 items).

<!-- field: non_goals -->
## Non-goals

- What srd059-version leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/version/... passes, covering srd059-version R1.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/version/...

<!-- field: applicability -->
#### Applicability

local
