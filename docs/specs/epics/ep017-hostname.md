---
id: ep017-hostname
title: "hostname matches GNU coreutils' hostname byte for byte"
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

GNU coreutils' hostname: Show or set the system hostname. go-unix-utils' hostname is specified by srd047-hostname, with rel03.1-uc004-hostname, test-rel03.1, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/hostname's stdout, stderr, and exit code match ghostname's on every case srd047-hostname specifies.

<!-- req: R1 -->
## R1 - hostname

<!-- req: R1.1 -->
### R1.1

cmd/hostname meets srd047-hostname R1 to R3 (st034-hostname): Default behavior; Error handling; Differential testing.

<!-- field: non_goals -->
## Non-goals

- What srd047-hostname leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/hostname/... passes against ghostname.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/hostname/...

<!-- field: applicability -->
#### Applicability

local
