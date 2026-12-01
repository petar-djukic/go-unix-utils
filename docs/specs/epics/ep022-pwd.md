---
id: ep022-pwd
title: "pwd matches GNU coreutils' pwd byte for byte"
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

GNU coreutils' pwd: Print the name of the current working directory. go-unix-utils' pwd is specified by srd051-pwd, with rel04.1-uc003-pwd, test-rel04.1, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/pwd's stdout, stderr, and exit code match gpwd's on every case srd051-pwd specifies.

<!-- req: R1 -->
## R1 - pwd

<!-- req: R1.1 -->
### R1.1

cmd/pwd meets srd051-pwd R1 to R3 (st042-pwd): Default behavior and modes; Error handling; Differential testing.

<!-- field: non_goals -->
## Non-goals

- What srd051-pwd leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/pwd/... passes against gpwd.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/pwd/...

<!-- field: applicability -->
#### Applicability

local
