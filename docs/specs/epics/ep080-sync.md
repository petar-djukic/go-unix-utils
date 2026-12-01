---
id: ep080-sync
title: "sync matches GNU coreutils' sync byte for byte"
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

GNU coreutils' sync: Synchronize cached writes to persistent storage. go-unix-utils' sync is specified by srd085-sync, with rel10.0-uc004-sync, test-rel10.0, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/sync's stdout, stderr, and exit code match gsync's on every case srd085-sync specifies.

<!-- req: R1 -->
## R1 - sync

<!-- req: R1.1 -->
### R1.1

cmd/sync meets srd085-sync R1 to R2 (st103-sync): Synchronization modes; Exit codes and SIGPIPE.

<!-- field: non_goals -->
## Non-goals

- What srd085-sync leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/sync/... passes against gsync.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/sync/...

<!-- field: applicability -->
#### Applicability

local
