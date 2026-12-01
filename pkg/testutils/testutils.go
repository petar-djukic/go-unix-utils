// Copyright (c) 2026 Petar Djukic. All rights reserved.
// SPDX-License-Identifier: MIT

// Package testutils is the differential testing harness for go-unix-utils: a
// cmd/ test file defines its test cases as data and calls RunDiffTests, which
// runs the Go binary under test and the Homebrew GNU reference binary with
// identical inputs, compares stdout, stderr and exit code after applying the
// test's normalization hooks, and checks the files an output-writing
// utility produces.
package testutils

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
)

// BinaryTimeout bounds each single binary invocation (srd001-testutils R2.3).
// It is the configurable knob: tests that exercise timeouts set it shorter and
// restore the previous value when they are done.
var BinaryTimeout = 10 * time.Second

// DiffTest is one differential test case: the input both binaries receive and
// the outputs the harness compares.
type DiffTest struct {
	Name          string            // subtest name used with t.Run; required
	Args          []string          // command-line arguments passed to both binaries
	Stdin         []byte            // nil = no stdin (both binaries receive EOF immediately)
	Env           []string          // nil = use defaults only (LC_ALL=C); non-nil = KEY=VALUE pairs merged into inherited environment
	WorkDir       string            // empty = per-test t.TempDir(); non-empty = use this directory for both binaries
	ExitCode      int               // expected exit code for both binaries
	Normalize     []NormalizeFunc   // applied in order to stdout and stderr of both binaries before comparison; nil or empty = no normalization
	ExpectedFiles map[string][]byte // optional: path -> expected byte content after execution, for file-output utilities (sponge, cp)
}

// NormalizeFunc rewrites raw binary output before comparison. It receives the
// raw output bytes and returns the normalized bytes; a nil or empty Normalize
// slice means no normalization.
type NormalizeFunc = func([]byte) []byte

// timestampPlaceholder replaces every timestamp TimestampNormalizer matches,
// the fixed placeholder the normalization tests compare against.
const timestampPlaceholder = "<TIMESTAMP>"

// timestampPatterns are the common strftime timestamp shapes
// TimestampNormalizer removes, most specific first so a full timestamp never
// splits into several placeholders:
//
//	"2026-12-01T09:15:00.5Z"  (%F %T, fractional and zone suffixes optional)
//	"Feb 19 12:34:56"         (%b %d %H:%M:%S, the ts default output)
//	"12:34:56"                (%H:%M:%S, fractional seconds optional)
//	"2026-12-01"              (%F)
//	"Feb 19"                  (%b %d, %e days space-padded)
var timestampPatterns = []*regexp.Regexp{
	regexp.MustCompile(`\d{4}-\d{2}-\d{2}[T ]\d{2}:\d{2}:\d{2}(?:\.\d+)?(?:Z|[+-]\d{2}:?\d{2})?`),
	regexp.MustCompile(`[A-Z][a-z]{2} +\d{1,2} +\d{2}:\d{2}:\d{2}(?:\.\d+)?`),
	regexp.MustCompile(`\d{2}:\d{2}:\d{2}(?:\.\d+)?`),
	regexp.MustCompile(`\d{4}-\d{2}-\d{2}`),
	regexp.MustCompile(`[A-Z][a-z]{2} +\d{1,2}\b`),
}

// TimestampNormalizer replaces common strftime timestamp patterns, such as
// the ts default "Feb 19 12:34:56", with timestampPlaceholder, so
// differential tests of time-dependent utilities pass despite wall-clock
// differences (srd001-testutils R4.2).
func TimestampNormalizer(b []byte) []byte {
	for _, pattern := range timestampPatterns {
		b = pattern.ReplaceAll(b, []byte(timestampPlaceholder))
	}
	return b
}

// ComposeNormalizers returns one NormalizeFunc applying the given functions
// in order, first to last, a convenience for cmd/ test files combining
// several normalizers (srd001-testutils R4.4).
func ComposeNormalizers(fns ...NormalizeFunc) NormalizeFunc {
	return func(b []byte) []byte {
		for _, fn := range fns {
			b = fn(b)
		}
		return b
	}
}

// runResult is one binary invocation's captured output.
type runResult struct {
	stdout   []byte
	stderr   []byte
	exitCode int
	timeout  time.Duration
	timedOut bool
	startErr error
}

// RunDiffTests runs each test as a named subtest via t.Run, invoking the
// reference binary first (its output is the expected side) and then the Go
// binary under test with identical Args, Stdin, Env and working directory.
func RunDiffTests(t *testing.T, goBinary, refBinary string, tests []DiffTest) {
	t.Helper()
	for _, test := range tests {
		t.Run(test.Name, func(t *testing.T) {
			runDiff(t, goBinary, refBinary, test)
		})
	}
}

// runDiff runs one test case by invoking both binaries in the same working
// directory and environment, then fails on the first divergence: normalized
// stdout, normalized stderr, the exit code, and finally each ExpectedFiles
// entry compared against the file the Go binary produced.
func runDiff(t *testing.T, goBinary, refBinary string, test DiffTest) {
	t.Helper()
	workDir := test.WorkDir
	if workDir == "" {
		workDir = t.TempDir()
	}
	env := buildEnv(os.Environ(), test.Env)
	ref := runBinary(workDir, env, refBinary, test)
	if !executionOK(t, test, refBinary, "reference", ref) {
		return
	}
	got := runBinary(workDir, env, goBinary, test)
	if !executionOK(t, test, goBinary, "go", got) {
		return
	}
	if !bytes.Equal(applyNormalizers(test.Normalize, ref.stdout), applyNormalizers(test.Normalize, got.stdout)) {
		t.Fatal(reportDivergence(test, ref, got, "stdout"))
	}
	if !bytes.Equal(applyNormalizers(test.Normalize, ref.stderr), applyNormalizers(test.Normalize, got.stderr)) {
		t.Fatal(reportDivergence(test, ref, got, "stderr"))
	}
	if ref.exitCode != test.ExitCode || got.exitCode != test.ExitCode {
		t.Fatal(reportDivergence(test, ref, got, "exit code"))
	}
	checkExpectedFiles(t, workDir, test)
}

// applyNormalizers returns b after each normalizer applied in order; a nil or
// empty slice leaves b untouched (srd001-testutils R4.3).
func applyNormalizers(fns []NormalizeFunc, b []byte) []byte {
	for _, fn := range fns {
		b = fn(b)
	}
	return b
}

// executionOK fails the test when an invocation never produced output: a
// timeout or a startup failure. It returns whether the harness may compare.
func executionOK(t *testing.T, test DiffTest, binary, role string, r runResult) bool {
	t.Helper()
	if r.timedOut {
		t.Fatalf("test case %q: %s binary %q timed out after %s", test.Name, role, binary, r.timeout)
		return false
	}
	if r.startErr != nil {
		t.Fatalf("test case %q: cannot run %s binary %q: %v", test.Name, role, binary, r.startErr)
		return false
	}
	return true
}

// runBinary invokes one binary with the test's input and captures its stdout,
// stderr and exit code, bounded by the per-invocation timeout.
func runBinary(workDir string, env []string, binary string, test DiffTest) runResult {
	ctx, cancel := context.WithTimeout(context.Background(), BinaryTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, binary, test.Args...)
	cmd.Dir = workDir
	cmd.Env = env
	var out runResult
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	// A nil Stdin keeps exec's default (/dev/null), so the child meets EOF
	// immediately; a non-nil empty slice opens stdin and closes it at once.
	if test.Stdin != nil {
		cmd.Stdin = bytes.NewReader(test.Stdin)
	}
	err := cmd.Run()
	out.stdout = stdout.Bytes()
	out.stderr = stderr.Bytes()
	if cmd.ProcessState != nil {
		out.exitCode = cmd.ProcessState.ExitCode()
	}
	switch {
	case err == nil:
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		out.timedOut = true
		out.timeout = BinaryTimeout
	case cmd.ProcessState == nil:
		out.startErr = err
	}
	return out
}

// buildEnv starts from the inherited environment, forces the LC_ALL=C default,
// then merges the test's KEY=VALUE pairs: matching keys are overridden and new
// keys are added (srd001-testutils R1.3, R2.6).
func buildEnv(inherited, overrides []string) []string {
	env := append([]string(nil), inherited...)
	set := func(kv string) {
		key, _, ok := strings.Cut(kv, "=")
		if !ok {
			kv = key + "="
		}
		for i, existing := range env {
			existingKey, _, _ := strings.Cut(existing, "=")
			if existingKey == key {
				env[i] = kv
				return
			}
		}
		env = append(env, kv)
	}
	set("LC_ALL=C")
	for _, kv := range overrides {
		set(kv)
	}
	return env
}

// stdinReportLimit is how much stdin a divergence report shows.
const stdinReportLimit = 256

// reportDivergence formats a subtest failure with the triggering input, both
// binaries' captured output, and both exit codes.
func reportDivergence(test DiffTest, ref, got runResult, what string) string {
	return fmt.Sprintf(
		"divergence: %s\nargs: %q\nstdin: %s\nreference stdout: %q\ngo stdout: %q\nreference stderr: %q\ngo stderr: %q\nreference exit code: %d\ngo exit code: %d",
		what, test.Args, reportStdin(test.Stdin), ref.stdout, got.stdout,
		ref.stderr, got.stderr, ref.exitCode, got.exitCode)
}

// reportStdin quotes stdin, truncated to its first stdinReportLimit bytes.
func reportStdin(stdin []byte) string {
	if len(stdin) > stdinReportLimit {
		return fmt.Sprintf("%q (first %d of %d bytes)", stdin[:stdinReportLimit], stdinReportLimit, len(stdin))
	}
	return fmt.Sprintf("%q", stdin)
}

// checkExpectedFiles compares each ExpectedFiles entry byte-for-byte against
// the file the Go binary produced in the working directory. Entries are
// checked in sorted order, so a multi-file failure report is deterministic;
// missing files fail too (srd001-testutils R5.1, R5.2).
func checkExpectedFiles(t *testing.T, workDir string, test DiffTest) {
	t.Helper()
	paths := make([]string, 0, len(test.ExpectedFiles))
	for path := range test.ExpectedFiles {
		paths = append(paths, path)
	}
	slices.Sort(paths)
	for _, path := range paths {
		expected := test.ExpectedFiles[path]
		actual, err := os.ReadFile(filepath.Join(workDir, path))
		if err != nil {
			t.Fatalf("divergence: file %s\nexpected content: %q\nactual content: missing (%v)", path, expected, err)
		}
		if !bytes.Equal(expected, actual) {
			t.Fatalf("divergence: file %s\nexpected content: %q\nactual content: %q", path, expected, actual)
		}
	}
}
