---
id: ep101-chronic
title: "chronic matches moreutils' chronic byte for byte"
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

moreutils' chronic: Run a command silently unless it fails; suppress stdout/stderr on success. go-unix-utils' chronic is specified by srd112-chronic, with rel14.0-uc001-chronic, test-rel14.0, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/chronic's stdout, stderr, and exit code match chronic's on every case srd112-chronic specifies.

<!-- req: R1 -->
## R1 - chronic

<!-- req: R1.1 -->
### R1.1

cmd/chronic meets srd112-chronic R1 to R2 (st125-chronic): Command execution and output suppression; Exit codes and SIGPIPE.

<!-- field: non_goals -->
## Non-goals

- What srd112-chronic leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/chronic/... passes against chronic.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/chronic/...

<!-- field: applicability -->
#### Applicability

local
