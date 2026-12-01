---
id: ep088-users
title: "users matches GNU coreutils' users byte for byte"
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

GNU coreutils' users: Print the login names of users currently on the machine. go-unix-utils' users is specified by srd096-users, with rel11.1-uc001-users, test-rel11.1, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/users's stdout, stderr, and exit code match gusers's on every case srd096-users specifies.

<!-- req: R1 -->
## R1 - users

<!-- req: R1.1 -->
### R1.1

cmd/users meets srd096-users R1 to R2 (st111-users): User listing; Exit codes and SIGPIPE.

<!-- field: non_goals -->
## Non-goals

- What srd096-users leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/users/... passes against gusers.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/users/...

<!-- field: applicability -->
#### Applicability

local
