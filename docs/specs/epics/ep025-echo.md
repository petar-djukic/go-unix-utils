---
id: ep025-echo
title: "echo matches GNU coreutils' echo byte for byte"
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

GNU coreutils' echo: Display a line of text; -n suppresses newline; -e enables escapes. go-unix-utils' echo is specified by srd020-echo, with rel05.0-uc001-echo, test-rel05.0, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/echo's stdout, stderr, and exit code match gecho's on every case srd020-echo specifies.

<!-- req: R1 -->
## R1 - echo

<!-- req: R1.1 -->
### R1.1

cmd/echo meets srd020-echo R1 to R4 (st045-echo): Core output behavior; Escape sequence interpretation (-e, -E); Exit codes and SIGPIPE; Differential testing.

<!-- field: non_goals -->
## Non-goals

- What srd020-echo leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/echo/... passes against gecho.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/echo/...

<!-- field: applicability -->
#### Applicability

local
