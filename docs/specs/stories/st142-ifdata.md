---
id: st142-ifdata
title: "ifdata has an SRD, a use case, and a test suite, written from moreutils' source"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep116-ifdata
- as_a: coding agent building go-unix-utils
- i_want: an SRD, a use case, and a test suite for ifdata, read from moreutils' source
- so_that: ifdata can be built and tested against ifdata as the other utilities are
- points: 3
- rank: 142

<!-- field: problem -->
## Problem

moreutils' ifdata (Check network interface data (IP, netmask, MTU, etc.) and return it) has no SRD in go-unix-utils. The utilities' specifications are written from the C or Perl source, not the man page, cataloguing every flag, exit code, signal, and edge case (README, Methodology).

<!-- field: goals -->
## Goals

- G1: ifdata's behaviour is specified well enough to build and test it against ifdata.

<!-- req: R1 -->
## R1 - The specification

<!-- req: R1.1 -->
### R1.1

docs/specs/software-requirements/srdNNN-ifdata.md, at the next free SRD number, specifies ifdata from moreutils' source, in the SRD format the other utilities' SRDs follow.

<!-- req: R1.2 -->
### R1.2

A use case gives ifdata's end-to-end flow, and a test suite gives its differential cases, each tracing the SRD's criteria.

<!-- req: R1.3 -->
### R1.3

The issue's comment proposes ifdata's road-map release: the road map is a person's to change.

<!-- field: non_goals -->
## Non-goals

- Building cmd/ifdata, which the stories drafted from the SRD hold.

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
