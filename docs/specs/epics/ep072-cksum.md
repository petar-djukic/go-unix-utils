---
id: ep072-cksum
title: "cksum matches GNU coreutils' cksum byte for byte"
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

GNU coreutils' cksum: Print CRC checksum and byte count for each file. go-unix-utils' cksum is specified by srd077-cksum, with rel09.0-uc004-cksum, test-rel09.0, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/cksum's stdout, stderr, and exit code match gcksum's on every case srd077-cksum specifies.

<!-- req: R1 -->
## R1 - cksum

<!-- req: R1.1 -->
### R1.1

cmd/cksum meets srd077-cksum R1 to R3 (st095-cksum): Default CRC checksum; Algorithm selection and output format; Exit codes and SIGPIPE.

<!-- field: non_goals -->
## Non-goals

- What srd077-cksum leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/cksum/... passes against gcksum.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/cksum/...

<!-- field: applicability -->
#### Applicability

local
