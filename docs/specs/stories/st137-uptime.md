---
id: st137-uptime
title: "uptime has an SRD, a use case, and a test suite, written from GNU coreutils' source"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep111-uptime
- as_a: coding agent building go-unix-utils
- i_want: an SRD, a use case, and a test suite for uptime, read from GNU coreutils' source
- so_that: uptime can be built and tested against guptime as the other utilities are
- points: 3
- rank: 137

<!-- field: problem -->
## Problem

GNU coreutils' uptime (Tell how long the system has been running; load averages) has no SRD in go-unix-utils. The utilities' specifications are written from the C or Perl source, not the man page, cataloguing every flag, exit code, signal, and edge case (README, Methodology).

<!-- field: goals -->
## Goals

- G1: uptime's behaviour is specified well enough to build and test it against guptime.

<!-- req: R1 -->
## R1 - The specification

<!-- req: R1.1 -->
### R1.1

docs/specs/software-requirements/srdNNN-uptime.md, at the next free SRD number, specifies uptime from GNU coreutils' source, in the SRD format the other utilities' SRDs follow.

<!-- req: R1.2 -->
### R1.2

A use case gives uptime's end-to-end flow, and a test suite gives its differential cases, each tracing the SRD's criteria.

<!-- req: R1.3 -->
### R1.3

The issue's comment proposes uptime's road-map release: the road map is a person's to change.

<!-- field: non_goals -->
## Non-goals

- Building cmd/uptime, which the stories drafted from the SRD hold.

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
