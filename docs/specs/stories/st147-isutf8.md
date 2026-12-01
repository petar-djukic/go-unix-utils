---
id: st147-isutf8
title: "isutf8 has an SRD, a use case, and a test suite, written from moreutils' source"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep121-isutf8
- as_a: coding agent building go-unix-utils
- i_want: an SRD, a use case, and a test suite for isutf8, read from moreutils' source
- so_that: isutf8 can be built and tested against isutf8 as the other utilities are
- points: 3
- rank: 147

<!-- field: problem -->
## Problem

moreutils' isutf8 (Check whether files are valid UTF-8) has no SRD in go-unix-utils. The utilities' specifications are written from the C or Perl source, not the man page, cataloguing every flag, exit code, signal, and edge case (README, Methodology).

<!-- field: goals -->
## Goals

- G1: isutf8's behaviour is specified well enough to build and test it against isutf8.

<!-- req: R1 -->
## R1 - The specification

<!-- req: R1.1 -->
### R1.1

docs/specs/software-requirements/srdNNN-isutf8.md, at the next free SRD number, specifies isutf8 from moreutils' source, in the SRD format the other utilities' SRDs follow.

<!-- req: R1.2 -->
### R1.2

A use case gives isutf8's end-to-end flow, and a test suite gives its differential cases, each tracing the SRD's criteria.

<!-- req: R1.3 -->
### R1.3

The issue's comment proposes isutf8's road-map release: the road map is a person's to change.

<!-- field: non_goals -->
## Non-goals

- Building cmd/isutf8, which the stories drafted from the SRD hold.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

The SRD, use case, and test suite pass the check.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- check

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

The issue names the proposed release.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- review

<!-- field: applicability -->
#### Applicability

local
