---
id: ep102-pee
title: "pee matches moreutils' pee byte for byte"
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

moreutils' pee: Tee stdin to multiple commands simultaneously; exit OR of all subcommands. go-unix-utils' pee is specified by srd113-pee, with rel14.0-uc002-pee, test-rel14.0, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/pee's stdout, stderr, and exit code match pee's on every case srd113-pee specifies.

<!-- req: R1 -->
## R1 - pee

<!-- req: R1.1 -->
### R1.1

cmd/pee meets srd113-pee R1 to R2 (st126-pee): Pipe teeing; Exit codes and SIGPIPE.

<!-- field: non_goals -->
## Non-goals

- What srd113-pee leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/pee/... passes against pee.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/pee/...

<!-- field: applicability -->
#### Applicability

local
