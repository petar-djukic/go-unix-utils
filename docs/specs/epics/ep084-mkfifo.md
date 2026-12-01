---
id: ep084-mkfifo
title: "mkfifo matches GNU coreutils' mkfifo byte for byte"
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

GNU coreutils' mkfifo: Create named pipes (FIFOs). go-unix-utils' mkfifo is specified by srd092-mkfifo, with rel11.0-uc001-mkfifo, test-rel11.0, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/mkfifo's stdout, stderr, and exit code match gmkfifo's on every case srd092-mkfifo specifies.

<!-- req: R1 -->
## R1 - mkfifo

<!-- req: R1.1 -->
### R1.1

cmd/mkfifo meets srd092-mkfifo R1 to R2 (st107-mkfifo): FIFO creation; Exit codes and SIGPIPE.

<!-- field: non_goals -->
## Non-goals

- What srd092-mkfifo leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/mkfifo/... passes against gmkfifo.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/mkfifo/...

<!-- field: applicability -->
#### Applicability

local
