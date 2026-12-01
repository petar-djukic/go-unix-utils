---
id: ep110-kill
title: "kill matches GNU coreutils' kill byte for byte"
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

GNU coreutils' kill: Send signals to processes by PID or name. go-unix-utils has no SRD for kill yet, so its first story writes the SRD, use case, and test suite from GNU coreutils' source; the stories that build it follow from the SRD.

<!-- field: goals -->
## Goals

- G1: kill is specified from GNU coreutils' source and built to match gkill byte for byte.

<!-- req: R1 -->
## R1 - kill

<!-- req: R1.1 -->
### R1.1

kill has an SRD, a use case, and a test suite (st136-kill).

<!-- req: R1.2 -->
### R1.2

cmd/kill meets its SRD, in stories drafted once the SRD exists.

<!-- field: non_goals -->
## Non-goals

- Behaviour the SRD leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

The SRD, use case, and test suite pass the check.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- check

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

go test ./cmd/kill/... passes against gkill.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/kill/...

<!-- field: applicability -->
#### Applicability

local
