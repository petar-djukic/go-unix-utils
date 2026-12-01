---
id: ep020-realpath
title: "realpath matches GNU coreutils' realpath byte for byte"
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

GNU coreutils' realpath: Print the resolved absolute path for each argument. go-unix-utils' realpath is specified by srd049-realpath, with rel04.1-uc001-realpath, test-rel04.1, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/realpath's stdout, stderr, and exit code match grealpath's on every case srd049-realpath specifies.

<!-- req: R1 -->
## R1 - realpath

<!-- req: R1.1 -->
### R1.1

cmd/realpath meets srd049-realpath R1 to R4 (st040-realpath): Default behavior and existence modes; Relative path output; Error handling; Differential testing.

<!-- field: non_goals -->
## Non-goals

- What srd049-realpath leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/realpath/... passes against grealpath.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/realpath/...

<!-- field: applicability -->
#### Applicability

local
