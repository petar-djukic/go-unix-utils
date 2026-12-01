---
id: srd059-version
title: "cmd/version: Version Identity Binary"
authors: petar-djukic
---

<!-- field: problem -->
## Problem

The project tags documentation releases (v0.YYYYMMDD.N) and code releases
(v1.YYYYMMDD.N), but no binary reports which version it was built from.
A cmd/version binary that prints the last known version tag gives a concrete,
testable artifact that exercises the build pipeline before any utility code
exists. It also provides a version string that other cmd/ binaries can import
when they need to report their own version.

<!-- field: goals -->
## Goals

- G1: Specify a cmd/version binary that prints the repository's last known version tag.
- G2: Provide a version variable that other cmd/ packages can import.

<!-- req: R1 -->
## R1 - cmd/version binary

<!-- req: R1.1 -->
### R1.1

Must provide a cmd/version/ package that compiles to a standalone binary. When
invoked with no arguments, the binary prints the version string to stdout followed
by a newline and exits 0.

<!-- req: R1.2 -->
### R1.2

The version string must be set at build time via -ldflags "-X main.version=<tag>".
When the linker variable is not set (development builds), the binary must print
"dev" as the version string.

<!-- req: R1.3 -->
### R1.3

The mage build target must resolve the version tag by running
git describe --tags --abbrev=0 --match "v[0-9]*" and passing the result to the
linker. If the git command fails (no tags, not a git repository), the build must
succeed with the version set to "dev".

<!-- req: R1.4 -->
### R1.4

When invoked with --version or -v, the binary must print the same version string
as the no-argument invocation. Any other flag must cause the binary to print a
usage message to stderr and exit 2.

<!-- req: R1.5 -->
### R1.5

The version package must export a variable or function so that other cmd/ packages
can import and report the same version string without duplicating the ldflags
mechanism.

<!-- field: non_goals -->
## Non-goals

- cmd/version does not parse LS_COLORS, handle signals, or do anything beyond printing a version string.
- Build, lint, clean, and install mage targets are provided by cobbler-scaffold and not specified here.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

mage build compiles cmd/version/ to bin/version. Running bin/version prints a version tag string (matching v[0-9]*) followed by a newline and exits 0.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.3](#r13)

<!-- ac: AC2 -->
### AC2

bin/version --version prints the same output as bin/version with no arguments.

<!-- field: traces -->
#### Traces

- [R1.4](#r14)

<!-- ac: AC3 -->
### AC3

bin/version --bogus prints a usage message to stderr and exits 2.

<!-- field: traces -->
#### Traces

- [R1.4](#r14)

<!-- ac: AC4 -->
### AC4

A development build (without ldflags) produces a binary that prints "dev".

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- ac: AC5 -->
### AC5

The version package exports a variable or function importable by other cmd/ packages.

<!-- field: traces -->
#### Traces

- [R1.5](#r15)
