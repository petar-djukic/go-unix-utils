---
id: ep055-date
title: "date matches GNU coreutils' date byte for byte"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- horizon: 2026-W50..2027-W13
- parent: in001-agent-built-parity

<!-- field: problem -->
## Problem

GNU coreutils' date: Display or set system date/time; output with strftime format strings. go-unix-utils' date is specified by srd060-date, with rel08.0-uc001-date, test-rel08.0, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/date's stdout, stderr, and exit code match gdate's on every case srd060-date specifies.

<!-- req: R1 -->
## R1 - date

<!-- req: R1.1 -->
### R1.1

cmd/date meets srd060-date R1 to R4 (st078-date): Default behavior and format strings; Date string parsing (-d/--date); UTC mode and reference time; Exit codes and differential testing.

<!-- field: non_goals -->
## Non-goals

- What srd060-date leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/date/... passes against gdate.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/date/...

<!-- field: applicability -->
#### Applicability

local
