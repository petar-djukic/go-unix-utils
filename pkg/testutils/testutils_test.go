// Copyright (c) 2026 Petar Djukic. All rights reserved.
// SPDX-License-Identifier: MIT

package testutils_test

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/petar-djukic/go-unix-utils/pkg/testutils"
)

// scenarioFlag marks a child process that runs a scenario test for a parent
// test; the parent asserts on the child's failure.
const scenarioFlag = "TESTUTILS_SCENARIO"

// scenarioTimeout bounds each scenario child process.
const scenarioTimeout = time.Minute

// testutilScenario re-runs one test from this binary as a child process, so a
// failing RunDiffTests fails the child instead of the test that runs it.
func runScenario(t *testing.T, name string) (string, string, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), scenarioTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, mustSelf(t), "-test.run", "^"+name+"$")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	cmd.Env = append(os.Environ(), scenarioFlag+"=1")
	err := cmd.Run()
	return stdout.String(), stderr.String(), err
}

// assertChildOutput requires each want substring in the child's output.
func assertChildOutput(t *testing.T, out string, wants []string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(out, want) {
			t.Errorf("child output missing %q\ngot:\n%s", want, out)
		}
	}
}

// mustSelf returns this test binary's path, used as the mock binary.
func mustSelf(t *testing.T) string {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatalf("cannot locate this test binary: %v", err)
	}
	return exe
}

// mockVerbs is the set of first arguments that put this test binary into mock
// command mode instead of running the test suite.
var mockVerbs = map[string]bool{
	"appendsentinel": true,
	"appendenv":      true,
	"appendwd":       true,
	"clock":          true,
	"counter":        true,
	"exit":           true,
	"exitcounter":    true,
	"sleep":          true,
	"stampedcounter": true,
	"stderr":         true,
	"stderrcounter":  true,
	"stdin":          true,
	"stdout":         true,
	"writefile":      true,
}

// TestMain puts the test binary into mock command mode when RunDiffTests
// re-invokes it with a mock command as its first argument. Any other
// invocation, including a plain go test run, executes the suite.
func TestMain(m *testing.M) {
	if len(os.Args) > 1 && mockVerbs[os.Args[1]] {
		os.Exit(runMock(os.Args[1], os.Args[2:]))
	}
	os.Exit(m.Run())
}

// runMock performs the mock command named by verb.
func runMock(verb string, args []string) int {
	switch verb {
	case "stdout", "stderr", "exit", "stdin":
		return runMockOutput(verb, args)
	case "appendsentinel", "appendenv", "appendwd":
		return runMockObserve(verb, args)
	case "clock":
		fmt.Println(mockClock())
	case "counter":
		fmt.Print(mockCounter())
	case "exitcounter":
		return mockCounter()
	case "stampedcounter":
		fmt.Println(mockClock(), "n="+strconv.Itoa(mockCounter()))
	case "stderrcounter":
		fmt.Fprintln(os.Stderr, mockCounter())
	case "writefile":
		return runMockWriteFile(args)
	case "sleep":
		runMockSleep(args)
	}
	return 0
}

// mockClock prints the wall clock time with nanosecond precision, so two
// invocations essentially never agree before normalization.
func mockClock() string {
	return time.Now().Format("15:04:05.000000000")
}

// runMockOutput performs the output-shaped mock commands.
func runMockOutput(verb string, args []string) int {
	switch verb {
	case "exit":
		return mockExit(args)
	case "stdin":
		// The mock copies stdin through: a partial copy is not an
		// output divergence the diff test reads (srd001-testutils R2.1).
		_, _ = io.Copy(os.Stdout, os.Stdin)
	case "stdout":
		fmt.Println(mockText(args))
	default:
		fmt.Fprintln(os.Stderr, mockText(args))
	}
	return 0
}

// runMockObserve appends what the mock saw to a sentinel file.
func runMockObserve(verb string, args []string) int {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "mock: missing sentinel path")
		return 2
	}
	switch verb {
	case "appendsentinel":
		data, _ := io.ReadAll(os.Stdin)
		mockAppend(args[0], data)
	case "appendwd":
		wd, _ := os.Getwd()
		mockAppend(args[0], []byte(wd+"\n"))
	case "appendenv":
		name := ""
		if len(args) > 1 {
			name = args[1]
		}
		mockAppend(args[0], []byte(os.Getenv(name)+"\n"))
	}
	return 0
}

// mockText joins the mock's extra arguments; without extras it is "hello".
func mockText(args []string) string {
	if len(args) == 0 {
		return "hello"
	}
	return strings.Join(args, " ")
}

// mockExit returns the requested exit code.
func mockExit(args []string) int {
	if len(args) == 0 {
		return 0
	}
	code, _ := strconv.Atoi(args[0])
	return code
}

// runMockSleep pauses for the requested seconds, used with a short
// BinaryTimeout to exercise the invocation timeout.
func runMockSleep(args []string) {
	if len(args) > 0 {
		secs, _ := strconv.ParseFloat(args[0], 64)
		time.Sleep(time.Duration(secs * float64(time.Second)))
	}
}

// runMockWriteFile writes its content arguments, one per line, to the file
// named by the first argument, resolved against the mock's working directory,
// so a test's ExpectedFiles entry can name the same file relatively.
func runMockWriteFile(args []string) int {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "mock: writefile missing path")
		return 2
	}
	var content []byte
	if len(args) > 1 {
		content = []byte(strings.Join(args[1:], "\n") + "\n")
	}
	if err := os.WriteFile(args[0], content, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "mock:", err)
		return 2
	}
	return 0
}

// mockAppend appends bytes to the file at path, creating it if missing.
func mockAppend(path string, data []byte) {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		fmt.Fprintln(os.Stderr, "mock:", err)
		os.Exit(2)
	}
	if _, err := f.Write(data); err != nil {
		fmt.Fprintln(os.Stderr, "mock:", err)
		os.Exit(2)
	}
	// The mock has written what it saw; a failed close changes no
	// observation the sentinel file holds (srd001-testutils R5.2).
	_ = f.Close()
}

// counterFile holds the mock counter state in the mock's working directory, so
// successive invocations of one mock binary observe different values. The
// harness runs the reference binary first, so the reference observation is
// smaller by one.
const counterFile = "counter"

// mockCounter reads the counter, stores the next value and returns it.
func mockCounter() int {
	n := 0
	if data, err := os.ReadFile(counterFile); err == nil {
		n, _ = strconv.Atoi(strings.TrimSpace(string(data)))
	}
	_ = os.WriteFile(counterFile, []byte(strconv.Itoa(n+1)), 0o644)
	return n
}

// readSentinelLines reads the lines the mock commands appended to a sentinel
// file, one line per binary invocation in reference-then-go order.
func readSentinelLines(t *testing.T, path string) []string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("sentinel %s: %v", path, err)
	}
	return strings.Split(strings.TrimRight(string(data), "\n"), "\n")
}

// underTempDir reports whether dir lives under the process temporary root,
// which is where t.TempDir places the per-test directories. The mock's
// os.Getwd reports the resolved path, so the root is resolved too.
func underTempDir(dir string) bool {
	temp, err := filepath.EvalSymlinks(os.TempDir())
	if err != nil {
		temp = os.TempDir()
	}
	return strings.HasPrefix(dir+string(filepath.Separator), temp+string(filepath.Separator))
}

// digitsToX replaces every ASCII digit with x, a custom normalizer for
// scenarios whose outputs differ only in a counter digit.
func digitsToX(b []byte) []byte {
	for i, c := range b {
		if '0' <= c && c <= '9' {
			b[i] = 'x'
		}
	}
	return b
}

// TestDefaultBinaryTimeout checks the default per-invocation timeout.
func TestDefaultBinaryTimeout(t *testing.T) {
	if testutils.BinaryTimeout != 10*time.Second {
		t.Errorf("default BinaryTimeout = %s, want 10s", testutils.BinaryTimeout)
	}
}

// TestDiffTestZeroValue verifies that a zero DiffTest is a valid case: both
// binaries run with no arguments, no stdin, the default environment and the
// zero expected exit code (srd001-testutils R1.1, R1.2, R2.1).
func TestDiffTestZeroValue(t *testing.T) {
	echo, err := exec.LookPath("echo")
	if err != nil {
		t.Skipf("echo binary: %v", err)
	}
	testutils.RunDiffTests(t, echo, echo, []testutils.DiffTest{{Name: "zero"}})
}

// TestNormalizeFuncAlias verifies that a NormalizeFunc value composes with the
// DiffTest.Normalize field (srd001-testutils R1.4).
func TestNormalizeFuncAlias(t *testing.T) {
	// The identity normalizer, built as a NormalizeFunc value from the
	// underlying func type the alias renames (srd001-testutils R1.4).
	identity := func(b []byte) []byte { return b }
	normalizer := testutils.NormalizeFunc(identity)
	exe := mustSelf(t)
	testutils.RunDiffTests(t, exe, exe, []testutils.DiffTest{{
		Name:      "alias",
		Args:      []string{"stdout", "hi"},
		Normalize: []testutils.NormalizeFunc{normalizer},
	}})
}

// TestTimestampNormalizer asserts the built-in normalizer replaces the common
// strftime timestamp shapes with one placeholder and leaves other text intact
// (srd001-testutils R4.2).
func TestTimestampNormalizer(t *testing.T) {
	for _, tc := range []struct {
		name, in, want string
	}{
		{"ts-default", "Feb 19 12:34:56 event\n", "<TIMESTAMP> event\n"},
		{"space-padded-day", "Feb  9 12:34:56.250 event\n", "<TIMESTAMP> event\n"},
		{"iso-intimezone", "2026-12-01T09:15:00Z event\n", "<TIMESTAMP> event\n"},
		{"iso-offset-fraction", "2026-12-01 09:15:00.500-05:00\n", "<TIMESTAMP>\n"},
		{"clock", "12:34:56 event\n", "<TIMESTAMP> event\n"},
		{"clock-fraction", "12:34:56.123456789 event\n", "<TIMESTAMP> event\n"},
		{"date-only", "2026-12-01 event\n", "<TIMESTAMP> event\n"},
		{"month-day", "Feb 19 event\n", "<TIMESTAMP> event\n"},
		{"weekday-prefixed", "Thu Dec  1 09:15:00 event\n", "Thu <TIMESTAMP> event\n"},
		{"two-in-one-line", "12:00:00 2026-12-01T09:15:00\n", "<TIMESTAMP> <TIMESTAMP>\n"},
		{"intact", "no timestamps, just 42 words\n", "no timestamps, just 42 words\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := string(testutils.TimestampNormalizer([]byte(tc.in))); got != tc.want {
				t.Errorf("TimestampNormalizer(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

// TestComposeNormalizers asserts that ComposeNormalizers applies its
// functions first to last (fn1 then fn2) and that an empty composition is the
// identity (srd001-testutils R4.4).
func TestComposeNormalizers(t *testing.T) {
	appendA := func(b []byte) []byte { return append(b, 'A') }
	appendB := func(b []byte) []byte { return append(b, 'B') }
	composed := testutils.ComposeNormalizers(appendA, appendB)
	if got, want := string(composed([]byte("in"))), "inAB"; got != want {
		t.Errorf("ComposeNormalizers(appendA, appendB)(%q) = %q, want %q", "in", got, want)
	}
	identity := testutils.ComposeNormalizers()
	if got, want := string(identity([]byte("in"))), "in"; got != want {
		t.Errorf("ComposeNormalizers()(%q) = %q, want %q", "in", got, want)
	}
}

// TestRunDiffTestsSilentPass asserts that a passing RunDiffTests run writes
// nothing to the test process streams (srd001-testutils R2.1, R2.4).
func TestRunDiffTestsSilentPass(t *testing.T) {
	stdout, stderr, err := runScenario(t, "TestScenarioSilentPass")
	if err != nil {
		t.Fatalf("scenario failed: %v\nstdout:\n%s\nstderr:\n%s", err, stdout, stderr)
	}
	if stderr != "" {
		t.Errorf("passing run wrote to stderr:\n%s", stderr)
	}
	if stdout != "PASS\n" {
		t.Errorf("passing run wrote %q to stdout, want only \"PASS\"", stdout)
	}
}

// TestScenarioSilentPass runs a matching mock binary through output, stderr,
// exit code and stdin cases: every subtest must pass silently. It runs only
// as a scenario child process.
func TestScenarioSilentPass(t *testing.T) {
	if os.Getenv(scenarioFlag) == "" {
		t.Skip("scenario: runs as a parent-test child only")
	}
	exe := mustSelf(t)
	testutils.RunDiffTests(t, exe, exe, []testutils.DiffTest{
		{Name: "stdout", Args: []string{"stdout", "hello"}},
		{Name: "stderr", Args: []string{"stderr", "boom"}},
		{Name: "exit-code", Args: []string{"exit", "2"}, ExitCode: 2},
		{Name: "stdin-echo", Args: []string{"stdin"}, Stdin: []byte("echoed\n")},
		{Name: "args", Args: []string{"stdout", "a", "b", "c"}},
	})
}

// TestRunDiffTestsStdin verifies the stdin contract: nil and empty Stdin run
// without error (EOF reaches both binaries), and real bytes arrive intact to
// both binaries in reference-then-go order (srd001-testutils R1.2, R2.1).
func TestRunDiffTestsStdin(t *testing.T) {
	exe := mustSelf(t)
	sentinel := filepath.Join(t.TempDir(), "sentinel")
	testutils.RunDiffTests(t, exe, exe, []testutils.DiffTest{
		{Name: "nil", Args: []string{"stdin"}},
		{Name: "empty", Args: []string{"stdin"}, Stdin: []byte{}},
		{Name: "delivered", Args: []string{"appendsentinel", sentinel}, Stdin: []byte("hello\n")},
	})
	data, err := os.ReadFile(sentinel)
	if err != nil {
		t.Fatalf("sentinel: %v", err)
	}
	if got, want := string(data), "hello\nhello\n"; got != want {
		t.Errorf("both binaries received stdin %q, want %q", got, want)
	}
}

// TestRunDiffTestsWorkDirDefault verifies that an empty WorkDir runs both
// binaries in one shared, temporary per-test directory
// (srd001-testutils R2.5).
func TestRunDiffTestsWorkDirDefault(t *testing.T) {
	exe := mustSelf(t)
	sentinel := filepath.Join(t.TempDir(), "sentinel")
	testutils.RunDiffTests(t, exe, exe, []testutils.DiffTest{
		{Name: "default", Args: []string{"appendwd", sentinel}},
	})
	dirs := readSentinelLines(t, sentinel)
	if len(dirs) != 2 || dirs[0] != dirs[1] {
		t.Fatalf("both binaries worked in %q, want one shared directory", dirs)
	}
	if !underTempDir(dirs[0]) {
		t.Errorf("shared work dir %q is not temporary", dirs[0])
	}
}

// TestRunDiffTestsWorkDirExplicit verifies that a non-empty WorkDir points
// both binaries at that same directory (srd001-testutils R2.5).
func TestRunDiffTestsWorkDirExplicit(t *testing.T) {
	exe := mustSelf(t)
	// Resolve the temporary directory once, so its form matches the working
	// directory the mock's os.Getwd reports.
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatalf("temporary directory: %v", err)
	}
	sentinel := filepath.Join(dir, "sentinel")
	testutils.RunDiffTests(t, exe, exe, []testutils.DiffTest{
		{Name: "explicit", WorkDir: dir, Args: []string{"appendwd", sentinel}},
	})
	dirs := readSentinelLines(t, sentinel)
	if len(dirs) != 2 || dirs[0] != dirs[1] || dirs[0] != dir {
		t.Fatalf("both binaries worked in %q, want %q", dirs, dir)
	}
}

// TestRunDiffTestsEnvironment verifies the environment contract: LC_ALL=C is
// the default for both binaries, and DiffTest.Env adds new keys, overrides
// inherited keys and overrides the LC_ALL default, merged into the inherited
// environment (srd001-testutils R1.3, R2.6).
func TestRunDiffTestsEnvironment(t *testing.T) {
	exe := mustSelf(t)
	t.Setenv("TESTUTILS_INHERITED", "original")
	sentinel := filepath.Join(t.TempDir(), "sentinel")
	testutils.RunDiffTests(t, exe, exe, []testutils.DiffTest{
		{Name: "lc-all-default", Args: []string{"appendenv", sentinel, "LC_ALL"}},
		{Name: "env-adds-key", Args: []string{"appendenv", sentinel, "TESTUTILS_ADDED"},
			Env: []string{"TESTUTILS_ADDED=added"}},
		{Name: "env-overrides-inherited", Args: []string{"appendenv", sentinel, "TESTUTILS_INHERITED"},
			Env: []string{"TESTUTILS_INHERITED=overridden"}},
		{Name: "env-overrides-lc-all", Args: []string{"appendenv", sentinel, "LC_ALL"},
			Env: []string{"LC_ALL=en_US.UTF-8"}},
	})
	want := "C\nC\nadded\nadded\noverridden\noverridden\nen_US.UTF-8\nen_US.UTF-8"
	if got := readSentinelLines(t, sentinel); strings.Join(got, "\n") != want {
		t.Errorf("the mocks saw env values %q, want %q", got, want)
	}
}

// TestRunDiffTestsNormalize runs the normalization pipeline in a child
// process and asserts the passing run stays silent: TimestampNormalizer
// strips the wall clock, so two invocations at different times match on
// stdout; a custom normalizer does the same for diverging counter digits on
// stdout and on stderr; and ComposeNormalizers does both at once
// (srd001-testutils R3.1-R3.3, R4.1-R4.3).
func TestRunDiffTestsNormalize(t *testing.T) {
	stdout, stderr, err := runScenario(t, "TestScenarioNormalize")
	if err != nil {
		t.Fatalf("scenario failed: %v\nstdout:\n%s\nstderr:\n%s", err, stdout, stderr)
	}
	if stderr != "" {
		t.Errorf("passing run wrote to stderr:\n%s", stderr)
	}
	if stdout != "PASS\n" {
		t.Errorf("passing run wrote %q to stdout, want only \"PASS\"", stdout)
	}
}

// TestScenarioNormalize runs the harness over mocks whose outputs diverge
// before normalization and match after it. It runs only as a scenario child
// process.
func TestScenarioNormalize(t *testing.T) {
	if os.Getenv(scenarioFlag) == "" {
		t.Skip("scenario: runs as a parent-test child only")
	}
	exe := mustSelf(t)
	testutils.RunDiffTests(t, exe, exe, []testutils.DiffTest{
		{Name: "timestamp", Args: []string{"clock"},
			Normalize: []testutils.NormalizeFunc{testutils.TimestampNormalizer}},
		{Name: "stdout-digits", Args: []string{"counter"},
			Normalize: []testutils.NormalizeFunc{digitsToX}},
		{Name: "stderr-digits", Args: []string{"stderrcounter"},
			Normalize: []testutils.NormalizeFunc{digitsToX}},
		{Name: "composed", Args: []string{"stampedcounter"},
			Normalize: []testutils.NormalizeFunc{
				testutils.ComposeNormalizers(testutils.TimestampNormalizer, digitsToX)}},
	})
}

// TestRunDiffTestsNormalizeRawDivergence proves the premise the
// normalization scenario relies on: without normalization the two clock
// invocations diverge, so the normalized pass strips a real difference
// (srd001-testutils R3.2, R4.1).
func TestRunDiffTestsNormalizeRawDivergence(t *testing.T) {
	stdout, stderr, err := runScenario(t, "TestScenarioNormalizeRaw")
	if err == nil {
		t.Fatalf("un-normalized clock outputs must diverge\nchild stdout:\n%s", stdout)
	}
	assertChildOutput(t, stdout+stderr, []string{
		"FAIL: TestScenarioNormalizeRaw/raw-clock",
		"divergence: stdout",
		`reference stdout: "`,
		`go stdout: "`,
	})
}

// TestScenarioNormalizeRaw runs one clock mock through the harness without
// any normalizer, so the differing wall-clock times must fail it. It runs
// only as a scenario child process.
func TestScenarioNormalizeRaw(t *testing.T) {
	if os.Getenv(scenarioFlag) == "" {
		t.Skip("scenario: runs as a parent-test child only")
	}
	exe := mustSelf(t)
	testutils.RunDiffTests(t, exe, exe, []testutils.DiffTest{
		{Name: "raw-clock", Args: []string{"clock"}},
	})
}

// TestRunDiffTestsDivergentStdout asserts the failure report for diverging
// stdout: the named subtest, the triggering args and stdin, both binaries'
// stdout and stderr, and both exit codes (srd001-testutils R2.2).
func TestRunDiffTestsDivergentStdout(t *testing.T) {
	stdout, stderr, err := runScenario(t, "TestScenarioDivergentStdout")
	if err == nil {
		t.Fatalf("diverging stdout must fail the test\nchild stdout:\n%s", stdout)
	}
	assertChildOutput(t, stdout+stderr, []string{
		"FAIL: TestScenarioDivergentStdout/differs",
		"divergence: stdout",
		`args: ["counter"]`,
		`stdin: "triggering stdin`,
		`reference stdout: "0`,
		`go stdout: "1`,
		`reference stderr: ""`,
		`go stderr: ""`,
		"reference exit code: 0",
		"go exit code: 0",
	})
}

// TestScenarioDivergentStdout runs one mock binary whose two invocations
// observe different counter values, so their stdout diverges. It runs only as
// a scenario child process.
func TestScenarioDivergentStdout(t *testing.T) {
	if os.Getenv(scenarioFlag) == "" {
		t.Skip("scenario: runs as a parent-test child only")
	}
	exe := mustSelf(t)
	testutils.RunDiffTests(t, exe, exe, []testutils.DiffTest{
		{Name: "differs", Args: []string{"counter"}, Stdin: []byte("triggering stdin\n")},
	})
}

// TestRunDiffTestsDivergentExitCode asserts the failure report for diverging
// exit codes: both codes are reported (srd001-testutils R2.2).
func TestRunDiffTestsDivergentExitCode(t *testing.T) {
	stdout, stderr, err := runScenario(t, "TestScenarioDivergentExitCode")
	if err == nil {
		t.Fatalf("diverging exit codes must fail the test\nchild stdout:\n%s", stdout)
	}
	out := stdout + stderr
	assertChildOutput(t, out, []string{
		"FAIL: TestScenarioDivergentExitCode/exits",
		"divergence: exit code",
		"reference exit code: 0",
		"go exit code: 1",
	})
	if strings.Contains(out, "divergence: stdout") {
		t.Errorf("report must state the exit-code divergence:\n%s", out)
	}
}

// TestScenarioDivergentExitCode runs one mock binary whose second invocation
// exits with the incremented counter, so the exit codes diverge silently. It
// runs only as a scenario child process.
func TestScenarioDivergentExitCode(t *testing.T) {
	if os.Getenv(scenarioFlag) == "" {
		t.Skip("scenario: runs as a parent-test child only")
	}
	exe := mustSelf(t)
	testutils.RunDiffTests(t, exe, exe, []testutils.DiffTest{
		{Name: "exits", Args: []string{"exitcounter"}},
	})
}

// TestRunDiffTestsTimeout asserts the configurable invocation timeout: the
// default is checked elsewhere; here BinaryTimeout is shortened and a slow
// mock fails with a clear timeout message instead of hanging
// (srd001-testutils R2.3).
func TestRunDiffTestsTimeout(t *testing.T) {
	started := time.Now()
	stdout, stderr, err := runScenario(t, "TestScenarioTimeout")
	if err == nil {
		t.Fatalf("a binary exceeding the timeout must fail the test\nchild stdout:\n%s", stdout)
	}
	assertChildOutput(t, stdout+stderr, []string{
		"FAIL: TestScenarioTimeout/slow",
		"timed out after 50ms",
	})
	if elapsed := time.Since(started); elapsed > 10*time.Second {
		t.Errorf("timeout test took %s, want a fast failure instead of a hang", elapsed)
	}
}

// TestScenarioTimeout shortens the harness timeout and runs a mock that
// sleeps beyond it. It runs only as a scenario child process.
func TestScenarioTimeout(t *testing.T) {
	if os.Getenv(scenarioFlag) == "" {
		t.Skip("scenario: runs as a parent-test child only")
	}
	exe := mustSelf(t)
	testutils.BinaryTimeout = 50 * time.Millisecond
	testutils.RunDiffTests(t, exe, exe, []testutils.DiffTest{
		{Name: "slow", Args: []string{"sleep", "0.25"}},
	})
}

// TestRunDiffTestsMissingBinary asserts a clear failure, not a panic, when a
// binary cannot start (srd001-testutils R2.1, R2.2).
func TestRunDiffTestsMissingBinary(t *testing.T) {
	stdout, stderr, err := runScenario(t, "TestScenarioMissingBinary")
	if err == nil {
		t.Fatalf("an unstartable binary must fail the test\nchild stdout:\n%s", stdout)
	}
	assertChildOutput(t, stdout+stderr, []string{
		"FAIL: TestScenarioMissingBinary/never",
		"cannot run reference binary",
		"no such file or directory",
	})
}

// TestScenarioMissingBinary runs the harness against a nonexistent binary
// path. It runs only as a scenario child process.
func TestScenarioMissingBinary(t *testing.T) {
	if os.Getenv(scenarioFlag) == "" {
		t.Skip("scenario: runs as a parent-test child only")
	}
	missing := filepath.Join(t.TempDir(), "absent")
	testutils.RunDiffTests(t, missing, missing, []testutils.DiffTest{{Name: "never"}})
}

// TestRunDiffTestsExpectedFilesMatch verifies that ExpectedFiles passes when
// the Go binary writes exactly the expected content to the relative path in
// the working directory (srd001-testutils R5.1, R5.2).
func TestRunDiffTestsExpectedFilesMatch(t *testing.T) {
	exe := mustSelf(t)
	testutils.RunDiffTests(t, exe, exe, []testutils.DiffTest{{
		Name:          "files",
		Args:          []string{"writefile", "output.txt", "expected", "content"},
		ExpectedFiles: map[string][]byte{"output.txt": []byte("expected\ncontent\n")},
	}})
}

// TestRunDiffTestsExpectedFilesDiverge asserts the failure report when the Go
// binary writes different content than expected: the file path, the expected
// content and the actual content (srd001-testutils R5.2).
func TestRunDiffTestsExpectedFilesDiverge(t *testing.T) {
	stdout, stderr, err := runScenario(t, "TestScenarioExpectedFilesDiverge")
	if err == nil {
		t.Fatalf("wrong file content must fail the test\nchild stdout:\n%s", stdout)
	}
	assertChildOutput(t, stdout+stderr, []string{
		"FAIL: TestScenarioExpectedFilesDiverge/files",
		"divergence: file output.txt",
		`expected content: "expected\n"`,
		`actual content: "wrong\n"`,
	})
}

// TestScenarioExpectedFilesDiverge writes content that differs from the
// ExpectedFiles entry, so the file check must fail. It runs only as a
// scenario child process.
func TestScenarioExpectedFilesDiverge(t *testing.T) {
	if os.Getenv(scenarioFlag) == "" {
		t.Skip("scenario: runs as a parent-test child only")
	}
	exe := mustSelf(t)
	testutils.RunDiffTests(t, exe, exe, []testutils.DiffTest{{
		Name:          "files",
		Args:          []string{"writefile", "output.txt", "wrong"},
		ExpectedFiles: map[string][]byte{"output.txt": []byte("expected\n")},
	}})
}

// TestRunDiffTestsExpectedFilesMissing asserts that a file the Go binary
// never produced fails the ExpectedFiles check too (srd001-testutils R5.2).
func TestRunDiffTestsExpectedFilesMissing(t *testing.T) {
	stdout, stderr, err := runScenario(t, "TestScenarioExpectedFilesMissing")
	if err == nil {
		t.Fatalf("a missing expected file must fail the test\nchild stdout:\n%s", stdout)
	}
	assertChildOutput(t, stdout+stderr, []string{
		"FAIL: TestScenarioExpectedFilesMissing/missing",
		"divergence: file absent.txt",
		`expected content: "expected\n"`,
		"actual content: missing",
	})
}

// TestScenarioExpectedFilesMissing writes nothing to the expected file, so
// the missing file must fail it. It runs only as a scenario child process.
func TestScenarioExpectedFilesMissing(t *testing.T) {
	if os.Getenv(scenarioFlag) == "" {
		t.Skip("scenario: runs as a parent-test child only")
	}
	exe := mustSelf(t)
	testutils.RunDiffTests(t, exe, exe, []testutils.DiffTest{{
		Name:          "missing",
		Args:          []string{"stdout", "irrelevant"},
		ExpectedFiles: map[string][]byte{"absent.txt": []byte("expected\n")},
	}})
}
