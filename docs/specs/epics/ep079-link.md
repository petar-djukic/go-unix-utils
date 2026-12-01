---
id: ep079-link
title: "link matches GNU coreutils' link byte for byte"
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

GNU coreutils' link: Create a hard link to a file (raw syscall wrapper, no flags). go-unix-utils' link is specified by srd084-link, with rel10.0-uc003-link, test-rel10.0, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/link's stdout, stderr, and exit code match glink's on every case srd084-link specifies.

<!-- req: R1 -->
## R1 - link

<!-- req: R1.1 -->
### R1.1

cmd/link meets srd084-link R1 to R2 (st102-link): Hard link creation; Exit codes and SIGPIPE.

<!-- field: non_goals -->
## Non-goals

- What srd084-link leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/link/... passes against glink.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/link/...

<!-- field: applicability -->
#### Applicability

local
