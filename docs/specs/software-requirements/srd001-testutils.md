---
id: srd001-testutils
title: "pkg/testutils: Differential Testing Harness"
---

<!-- field: problem -->
## Problem

Every utility in go-unix-utils is verified by running the Go binary and the Homebrew
GNU reference binary side by side and comparing their stdout, stderr, and exit code.
Without a shared harness, each cmd/ package would duplicate the execution and comparison
logic, the normalization hooks needed for non-deterministic output (timestamps in ts,
path ordering in find), and the divergence reporting format. This duplication makes
the verification layer fragile: a bug in one cmd/'s harness copy would produce
different verification behavior than another cmd/'s copy.

pkg/testutils is the acceptance gate for the entire pipeline. The cobbler orchestrator
cannot declare a utility complete until its differential tests pass through this harness.
This SRD is also the authoritative API reference for stitch agents implementing cmd/
packages: the agent reads this document, knows the full pkg/testutils API, and imports
the package without reinventing it.

A cmd/ test file imports pkg/testutils and defines test cases as data. The stitch agent
producing a new cmd/ utility writes only the test file — it does not recreate the package.
The canonical usage pattern is:

  package main_test

  import (
      "os"
      "testing"
      "github.com/petar-djukic/go-unix-utils/pkg/testutils"
  )

  func TestDiff(t *testing.T) {
      goBin := os.Getenv("GO_BINARY")
      refBin := os.Getenv("REF_BINARY")
      tests := []testutils.DiffTest{
          {Name: "basic", Args: []string{"-n", "testdata/input.txt"}, ExitCode: 0},
          {Name: "stdin", Args: []string{"-c"}, Stdin: []byte("hello\n"), ExitCode: 0},
          {Name: "normalized", Args: []string{"-s", "%H:%M:%S"}, Stdin: []byte("event\n"),
              ExitCode: 0, Normalize: []testutils.NormalizeFunc{testutils.TimestampNormalizer}},
      }
      testutils.RunDiffTests(t, goBin, refBin, tests)
  }

<!-- field: goals -->
## Goals

- G1: Provide a single execution function that runs a Go binary and a GNU reference binary with identical inputs and returns both outputs for comparison.
- G2: Provide a comparison function that diffs stdout, stderr, and exit code and reports divergence with the triggering input.
- G3: Provide a normalization hook mechanism so individual utilities can strip or replace non-deterministic output fields before comparison.
- G4: Integrate with go test so that each cmd/ package can define test cases as data and call the harness from a standard TestXxx function.

<!-- req: R1 -->
## R1 - Test case data structure

<!-- req: R1.1 -->
### R1.1

Must define DiffTest as the following named struct in package testutils:

  type DiffTest struct {
      Name          string                 // subtest name used with t.Run; required
      Args          []string               // command-line arguments passed to both binaries
      Stdin         []byte                 // nil = no stdin (both binaries receive EOF immediately)
      Env           []string               // nil = use defaults only (LC_ALL=C); non-nil = KEY=VALUE pairs merged into inherited environment
      WorkDir       string                 // empty = per-test t.TempDir(); non-empty = use this directory for both binaries
      ExitCode      int                    // expected exit code for both binaries
      Normalize     []func([]byte) []byte  // applied in order to stdout and stderr of both binaries before comparison; nil or empty = no normalization
      ExpectedFiles map[string][]byte      // optional: path -> expected byte content after execution, for file-output utilities (sponge, cp)
  }

<!-- req: R1.2 -->
### R1.2

DiffTest.Stdin nil means both binaries receive EOF immediately on stdin. An empty non-nil slice ([]byte{}) also produces no bytes but is semantically distinct (open stdin that is immediately closed).

<!-- req: R1.3 -->
### R1.3

DiffTest.Env nil means both binaries inherit the test process environment with
default overrides applied (see R2.6). When non-nil, the KEY=VALUE pairs in the
slice are merged into the inherited environment: matching keys are overridden, new
keys are added. This merge behavior matches the struct comment ("override or
extend") and avoids requiring callers to replicate the full environment for a
single override.

<!-- req: R1.4 -->
### R1.4

Must define type NormalizeFunc = func([]byte) []byte as a named type alias in package testutils. The Normalize field in DiffTest uses this element type. When the slice is nil or empty, no normalization is applied to stdout or stderr.

<!-- req: R2 -->
## R2 - Binary execution

<!-- req: R2.1 -->
### R2.1

Must provide func RunDiffTests(t *testing.T, goBinary, refBinary string, tests []DiffTest) that accepts the path to the Go binary under test (goBinary) and the GNU reference binary (refBinary), then runs each DiffTest as a named subtest via t.Run(test.Name, ...). Both binaries are invoked with identical Args, Stdin, and Env for each test case.

<!-- req: R2.2 -->
### R2.2

Must capture stdout, stderr, and exit code from each binary independently.

<!-- req: R2.3 -->
### R2.3

Must impose a configurable timeout on each binary invocation. The default timeout must be 10 seconds. The test fails if either binary exceeds the timeout.

<!-- req: R2.4 -->
### R2.4

Must not write any output to the test process stdout or stderr during a passing test run.

<!-- req: R2.5 -->
### R2.5

Must support passing a working directory to each binary invocation via a WorkDir
field on DiffTest. When WorkDir is empty, both binaries run in a per-test temporary
directory created by the harness via t.TempDir(). The harness must use the same
working directory for both binaries in a given test case. The DiffTest struct gains:

  WorkDir string // empty = per-test t.TempDir(); non-empty = use this directory for both binaries

<!-- req: R2.6 -->
### R2.6

Must set LC_ALL=C in the environment for both binaries unless the DiffTest.Env
explicitly overrides LC_ALL. This ensures deterministic sort order and formatting
across locales. The harness applies this default before merging DiffTest.Env.

<!-- req: R3 -->
## R3 - Comparison and reporting

<!-- req: R3.1 -->
### R3.1

Must apply the DiffTest.Normalize function (if non-nil) to both binaries' stdout and stderr before comparison.

<!-- req: R3.2 -->
### R3.2

Must compare normalized stdout byte-for-byte. Any difference must be reported as a test failure.

<!-- req: R3.3 -->
### R3.3

Must compare normalized stderr byte-for-byte. Any difference must be reported as a test failure.

<!-- req: R3.4 -->
### R3.4

Must compare exit codes exactly. A difference must be reported as a test failure.

<!-- req: R3.5 -->
### R3.5

Must report divergence with the following information in the failure message: the DiffTest args, the stdin content (truncated to 256 bytes if longer), the reference binary stdout, the Go binary stdout, the reference stderr, the Go stderr, and both exit codes.

<!-- req: R3.6 -->
### R3.6

Must run each DiffTest as a named subtest (t.Run) so individual test case failures are identifiable in go test output.

<!-- req: R4 -->
## R4 - Normalization hooks

<!-- req: R4.1 -->
### R4.1

Must allow per-DiffTest normalization via the Normalize field. The function receives the raw output bytes and returns the normalized bytes.

<!-- req: R4.2 -->
### R4.2

Must provide a built-in TimestampNormalizer that replaces common strftime timestamp patterns with a fixed placeholder string. This normalizer is used by cmd/ts tests.

<!-- req: R4.3 -->
### R4.3

Must allow normalizers to be composed: the harness must accept a slice of Normalize
functions applied in order, not a single function. When the slice is nil or empty,
no normalization is applied.

<!-- req: R4.4 -->
### R4.4

Must provide func ComposeNormalizers(fns ...NormalizeFunc) NormalizeFunc that returns
a single NormalizeFunc applying the given functions in order. This is a convenience
for cmd/ test files that combine multiple normalizers:

  normalize := testutils.ComposeNormalizers(
      testutils.TimestampNormalizer,
      customNormalizer,
  )

<!-- req: R5 -->
## R5 - File-state comparison

<!-- req: R5.1 -->
### R5.1

Must support utilities whose primary output is a file rather than stdout (sponge,
cp, mv). DiffTest.ExpectedFiles is a map[string][]byte where keys are file paths
relative to the working directory and values are the expected byte content after
execution. When ExpectedFiles is non-nil, the harness checks each entry after both
binaries complete.

<!-- req: R5.2 -->
### R5.2

Must compare each ExpectedFiles entry byte-for-byte against the file produced by
the Go binary. Any difference must be reported as a test failure with the same
format as stdout divergence: file path, expected content (from reference), actual
content (from Go binary). Missing files must also be reported as failures.

<!-- field: non_goals -->
## Non-goals

- pkg/testutils does not build or compile the Go binaries under test.
- pkg/testutils does not install or manage Homebrew reference binaries.
- pkg/testutils does not produce test reports beyond standard go test output.
- pkg/testutils does not implement retry logic; a failing test fails immediately.
- pkg/testutils does not mock or stub the filesystem or OS for unit testing cmd/ packages.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

A cmd/ package can define a []DiffTest slice and call RunDiffTests(t *testing.T, goBinary, refBinary string, tests []DiffTest) from a TestXxx function with no other setup. RunDiffTests runs each DiffTest as a named subtest (t.Run(test.Name, ...)) and calls t.Fatal on the first divergence in any subtest.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)

<!-- ac: AC2 -->
### AC2

A passing test run produces no output. A failing test prints the triggering args, stdin, and both binaries' stdout, stderr, and exit code.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.4](#r14)
- [R2.1](#r21)
- [R2.2](#r22)
- [R2.4](#r24)
- [R3.1](#r31)
- [R3.3](#r33)
- [R3.5](#r35)

<!-- ac: AC3 -->
### AC3

TimestampNormalizer replaces strftime-formatted timestamps (e.g., "Feb 19 12:34:56") with a fixed placeholder so that ts differential tests pass despite wall-clock differences.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)
- [R2.1](#r21)
- [R2.5](#r25)
- [R2.6](#r26)
- [R3.1](#r31)
- [R3.2](#r32)
- [R3.3](#r33)
- [R3.4](#r34)
- [R3.5](#r35)
- [R3.6](#r36)
- [R4.1](#r41)
- [R5.1](#r51)
- [R5.2](#r52)

<!-- ac: AC4 -->
### AC4

A DiffTest with ExpectedFiles correctly fails when the Go binary writes different file content than expected.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)

<!-- ac: AC5 -->
### AC5

A DiffTest that exceeds the timeout fails with a clear timeout message rather than hanging the test run.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)

<!-- ac: AC6 -->
### AC6

All pkg/testutils code compiles with no warnings under golangci-lint.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)
- [R2.1](#r21)
- [R2.2](#r22)
- [R2.3](#r23)
- [R2.4](#r24)
- [R2.5](#r25)
- [R2.6](#r26)
- [R3.1](#r31)
- [R3.2](#r32)
- [R3.3](#r33)
- [R3.4](#r34)
- [R3.5](#r35)
- [R3.6](#r36)
- [R4.1](#r41)
- [R4.2](#r42)
- [R4.3](#r43)
- [R4.4](#r44)
- [R5.1](#r51)
- [R5.2](#r52)

<!-- ac: AC7 -->
### AC7

ComposeNormalizers combines multiple NormalizeFunc values into a single function that applies them in order.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)

<!-- ac: AC8 -->
### AC8

RunDiffTests sets LC_ALL=C by default. A DiffTest with Env=["LC_ALL=en_US.UTF-8"] overrides this default.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)

<!-- ac: AC9 -->
### AC9

The usage example in the problem statement is sufficient for a stitch agent to write a cmd/ test file that imports pkg/testutils without recreating the package.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)

<!-- field: external_contracts | form: "tree" -->
## External contracts

- exports:
  1. - name: DiffTest
     - signature: type DiffTest struct { Name string; Args []string; Stdin []byte; Env []string; WorkDir string; ExitCode int; Normalize []NormalizeFunc; ExpectedFiles map[string][]byte }
  1. - name: NormalizeFunc
     - signature: type NormalizeFunc = func([]byte) []byte
  1. - name: RunDiffTests
     - signature: func RunDiffTests(t *testing.T, goBinary, refBinary string, tests []DiffTest)
  1. - name: ComposeNormalizers
     - signature: func ComposeNormalizers(fns ...NormalizeFunc) NormalizeFunc
  1. - name: TimestampNormalizer
     - signature: var TimestampNormalizer NormalizeFunc
- imports:
  1. testing
  1. os
  1. os/exec
- import_constraints:
  1. Must not import any cmd/ package.
  1. Must not import any other pkg/ package.
