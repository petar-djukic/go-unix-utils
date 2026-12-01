---
id: ep085-mknod
title: "mknod matches GNU coreutils' mknod byte for byte"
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

GNU coreutils' mknod: Create block/character device files, FIFOs, or regular files. go-unix-utils' mknod is specified by srd093-mknod, with rel11.0-uc002-mknod, test-rel11.0, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/mknod's stdout, stderr, and exit code match gmknod's on every case srd093-mknod specifies.

<!-- req: R1 -->
## R1 - mknod

<!-- req: R1.1 -->
### R1.1

cmd/mknod meets srd093-mknod R1 to R2 (st108-mknod): Special file creation; Exit codes and SIGPIPE.

<!-- field: non_goals -->
## Non-goals

- What srd093-mknod leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/mknod/... passes against gmknod.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/mknod/...

<!-- field: applicability -->
#### Applicability

local
