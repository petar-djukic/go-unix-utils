---
id: eng24-interface-first-decomposition
title: "Interface-First Task Decomposition for Stitch"
---

<!-- field: introduction -->
## Introduction

When stitch generates code for a new package, it cannot write correct implementations on
the first attempt if the exported types, function signatures, and interfaces have not yet
been defined. Without a concrete contract, stitch guesses signatures, guesses receiver
names, and guesses return types. The Go compiler then rejects the code, and stitch spends
turns correcting build errors rather than writing logic. Observed turn counts of 20-34 per
task — versus 4 turns for tasks with clear contracts — trace directly to this problem.

This guideline instructs the measure agent to decompose SRD work so that contracts are
defined before implementations. Stitch tasks that implement against a defined contract
consistently complete in fewer turns and do not delete previously generated code.

<!-- section: the-contract-first-rule -->
## The contract-first rule

Every new package introduced by a SRD requires a contract task before any implementation
task. A contract task defines all exported types, interfaces, and function signatures
without providing function bodies. It produces a compilable Go file containing:

- Package declaration and import block
- All exported struct types with field names and types
- All exported interface types
- All exported function and method signatures (stub bodies: panic("not implemented"))
- All exported constants and variables

The contract file is the package's public API surface. All subsequent tasks for that
package implement these stubs. Stitch for implementation tasks receives the contract
file via required_reading and can write correct call sites and return types immediately.

<!-- section: task-ordering-rule -->
## Task ordering rule

When measure decomposes a SRD into tasks, it must order them as follows:

1. Contract task — exported types, interfaces, stub function signatures (one task per
   new package)
2. Implementation tasks — fill in function bodies, one subsystem boundary per task
   (see eng11-stitch-task-sizing)
3. Test task — differential tests and unit tests, one task per package after all
   implementation tasks for that package are complete

A task may not implement function bodies in a package that has no contract task unless
the package already exists and its contract is visible in the stitch context. Measure
must check package_contracts before proposing new implementation tasks.

<!-- section: test-task-specification -->
## Test task specification

Every new package or command requires a dedicated test task as the final task in its
decomposition. The test task must not be combined with implementation work. It runs after
all implementation tasks are complete so stitch has a stable, fully-implemented package
to test against.

A test task must include:

- required_reading: the SRD, the implementation files, and the project testing
  constitution (docs/constitutions/testing.yaml)
- files_to_create: the test file (e.g., cmd/foo/foo_test.go or pkg/foo/foo_test.go)
- A DiffTest table covering every acceptance criterion in the SRD, using the
  pkg/testutils harness (see srd001-testutils)
- Edge cases: empty input, binary input, large input, error conditions, flag
  interactions specified in the SRD

Example title: "[srd006-cat] differential tests -- R5.1-R5.4 (tests)"

The test task produces only _test.go files. It adds 0 prod LOC by design. Measure
must always propose a test task for any SRD that specifies acceptance criteria with
observable output (stdout, stderr, exit code).

<!-- section: contract-task-specification-format -->
## Contract task specification format

The body of a contract task in the GitHub issue must include:

- required_reading: the SRD and any existing packages this package depends on
- files_to_create: one file per package (e.g., pkg/foo/foo.go)
- The exact exported names that all subsequent tasks will reference, written as a
  Go snippet showing types and function signatures

Example title: "[srd002-sys] pkg/sys package contract — exported types and signatures (R1.0)"

Example snippet in task body:
  ```go
  package sys

  type FileInfo struct { ... }

  func Stat(path string) (FileInfo, error)
  func Lstat(path string) (FileInfo, error)
  func TerminalWidth() (int, error)
  func IsTerminal(fd int) bool
  func InstallSIGPIPEHandler()
  func OnTerminalResize(cb func(width int))
  ```

The snippet is not the implementation — it is the contract that stitch must honor.

<!-- section: observed-evidence -->
## Observed evidence

Table 1: Turn counts by task type, generation run 31

| Task | Type | Turns | Outcome |
|------|------|-------|---------|
| #818 | signal handling, defined types already present | 4 | success |
| #816 | terminal introspection, defined types already present | 10 | success |
| #803 | RunDiffTests, no prior package contract | 20 | success after build fixes |
| #811 | WorkDir, no prior package contract | 20 | -42 prod LOC (deleted existing code) |
| #807 | NormalizeFunc helpers, partial contract | 25 | success after lint cycles |
| #813 | FileInfo/Stat, no prior contract | 28 | success after build fixes |
| #809 | BuildBinary, no prior contract | 34 | -195 prod LOC (deleted existing code) |

Tasks 809 and 811 deleted existing production code because stitch discovered signature
conflicts at build time and resolved them by removing competing definitions rather than
reconciling them. A contract task would have made the authoritative signature visible
before any code was written, preventing the conflict.

<!-- section: measure-prompt-instruction -->
## Measure prompt instruction

The measure agent prompt must include the following instruction verbatim:

  For each new package or command, decompose work into three phases in order:
  (1) A contract task defining all exported types, interfaces, and function signatures
  as Go stubs — title it with the suffix "(contract)", requirement label R0 or R1.0.
  (2) Implementation tasks filling in function bodies, one subsystem boundary per task.
  Each must list the contract file in required_reading.
  (3) A test task writing differential tests and unit tests against the completed
  implementation — title it with the suffix "(tests)", produces only _test.go files.
  Do not propose implementation tasks for a package that has no contract task and is not
  already present in package_contracts. Do not skip the test task.

<!-- field: references -->
## References

- docs/engineering/eng11-stitch-task-sizing.yaml -- Stitch task sizing, which sizes the implementation tasks this decomposition produces
