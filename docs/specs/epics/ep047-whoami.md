---
id: ep047-whoami
title: "whoami matches GNU coreutils' whoami byte for byte"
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

GNU coreutils' whoami: Print the effective user name. go-unix-utils' whoami is specified by srd042-whoami, with rel06.1-uc004-whoami, test-rel06.1, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/whoami's stdout, stderr, and exit code match gwhoami's on every case srd042-whoami specifies.

<!-- req: R1 -->
## R1 - whoami

<!-- req: R1.1 -->
### R1.1

cmd/whoami meets srd042-whoami R1 to R3 (st069-whoami): Default behavior; Error handling; Differential testing.

<!-- field: non_goals -->
## Non-goals

- What srd042-whoami leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/whoami/... passes against gwhoami.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/whoami/...

<!-- field: applicability -->
#### Applicability

local
