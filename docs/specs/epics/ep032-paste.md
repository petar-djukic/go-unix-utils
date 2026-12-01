---
id: ep032-paste
title: "paste matches GNU coreutils' paste byte for byte"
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

GNU coreutils' paste: Merge lines of files side by side with a delimiter. go-unix-utils' paste is specified by srd027-paste, with rel05.2-uc002-paste, test-rel05.2, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/paste's stdout, stderr, and exit code match gpaste's on every case srd027-paste specifies.

<!-- req: R1 -->
## R1 - paste

<!-- req: R1.1 -->
### R1.1

cmd/paste meets srd027-paste R1 to R4 (st052-paste): Default parallel merge; Delimiter configuration (-d); Serial mode (-s); Exit codes and SIGPIPE.

<!-- field: non_goals -->
## Non-goals

- What srd027-paste leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/paste/... passes against gpaste.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/paste/...

<!-- field: applicability -->
#### Applicability

local
