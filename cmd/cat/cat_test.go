// Copyright (c) 2026 Petar Djukic. All rights reserved.
// SPDX-License-Identifier: MIT

package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/petar-djukic/go-unix-utils/pkg/testutils"
)

// gcatReference is the Homebrew GNU coreutils cat the differential tests
// compare against (test-rel01.1 preconditions).
const gcatReference = "gcat"

// fixture is one operand file a differential case reads.
type fixture struct {
	name    string
	content string
}

// catFixtures writes the operand files into a fresh directory and returns
// the directory, which the cases set as both binaries' working directory.
func catFixtures(t *testing.T, fixtures ...fixture) string {
	t.Helper()
	dir := t.TempDir()
	for _, f := range fixtures {
		if err := os.WriteFile(filepath.Join(dir, f.name), []byte(f.content), 0o644); err != nil {
			t.Fatalf("write fixture %s: %v", f.name, err)
		}
	}
	return dir
}

// everyByteValue returns the cat_binary_passthrough stdin, one byte for each
// of 0x00 through 0xFF (srd006-cat R1.4).
func everyByteValue() []byte {
	input := make([]byte, 256)
	for i := range input {
		input[i] = byte(i)
	}
	return input
}

// runCatDiffTests builds the Go cat and runs the differential cases against
// the gcat reference without normalization, since cat output is
// deterministic (rel01.1-uc001-cat flow). The test skips when gcat is not on
// PATH, so the checks also pass on a machine without the GNU binaries. The
// Go binary is built under the reference's own base name, gcat, because the
// program name both binaries report in their error messages comes from
// argv[0], and test-rel01.1 compares those messages byte-for-byte with no
// normalization: with the same argv[0] base, cat's "gcat: operand: reason"
// lines are equal to the reference's.
func runCatDiffTests(t *testing.T, tests []testutils.DiffTest) {
	t.Helper()
	if _, err := exec.LookPath(gcatReference); err != nil {
		t.Skipf("%s is not on PATH (install the Homebrew coreutils reference)", gcatReference)
	}
	out := buildCat(t, gcatReference)
	testutils.RunDiffTests(t, out, gcatReference, tests)
}

// buildCat compiles the main package in this directory into a test-managed
// binary under the given base name and returns its path.
func buildCat(t *testing.T, name string) string {
	t.Helper()
	out := filepath.Join(t.TempDir(), name)
	cmd := exec.Command("go", "build", "-o", out, ".")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("go build .: %v\n%s", err, strings.TrimSpace(stderr.String()))
	}
	return out
}

// TestCatMeetsR1Default covers the srd006-cat R1 differential cases:
// verbatim file passthrough (R1.1, R1.5), binary passthrough on stdin
// (R1.4), multi-file concatenation with no separator (R1.3), and stdin
// selection with no operands or with the "-" operand, wherever it sits among
// the files (R1.2).
func TestCatMeetsR1Default(t *testing.T) {
	fixtures := catFixtures(t,
		fixture{name: "file1.txt", content: "hello\nworld\n"},
		fixture{name: "aaa.txt", content: "aaa\n"},
		fixture{name: "bbb.txt", content: "bbb\n"},
	)
	tests := []testutils.DiffTest{
		{Name: "cat_default_passthrough", Args: []string{"file1.txt"}, WorkDir: fixtures, ExitCode: 0},
		{Name: "cat_binary_passthrough", Stdin: everyByteValue(), ExitCode: 0},
		{Name: "cat_multiple_files", Args: []string{"aaa.txt", "bbb.txt"}, WorkDir: fixtures, ExitCode: 0},
		{Name: "cat_stdin_dash", Args: []string{"-"}, Stdin: []byte("from stdin"), ExitCode: 0},
		{Name: "cat_file_stdin_file", Args: []string{"aaa.txt", "-", "bbb.txt"}, Stdin: []byte("mid\n"), WorkDir: fixtures, ExitCode: 0},
	}
	runCatDiffTests(t, tests)
}

// TestCatMeetsR2LineNumbers covers the srd006-cat R2 differential cases: -n
// numbers every line including blanks in the "%6d\t" format (R2.1), -b
// numbers only the non-blank lines (R2.2) and overrides -n however the two
// flags are ordered (R2.3), a line holding only spaces or tabs is not blank
// (R2.4), the count continues across files within one invocation (R2.1), and
// a final line without its newline is still numbered (R1.5 with R2.1).
func TestCatMeetsR2LineNumbers(t *testing.T) {
	tests := []testutils.DiffTest{
		{Name: "cat_line_numbering_n", Args: []string{"-n"}, Stdin: []byte("alpha\n\nbeta\n"), ExitCode: 0},
		{Name: "cat_line_numbering_b", Args: []string{"-b"}, Stdin: []byte("first\n\n\nsecond\n"), ExitCode: 0},
		{Name: "cat_n_b_precedence", Args: []string{"-n", "-b"}, Stdin: []byte("first\n\n\nsecond\n"), ExitCode: 0},
		{Name: "cat_b_n_precedence", Args: []string{"-b", "-n"}, Stdin: []byte("first\n\n\nsecond\n"), ExitCode: 0},
		{Name: "cat_spaces_not_blank", Args: []string{"-b", "-s"}, Stdin: []byte(" \n \n \n"), ExitCode: 0},
		{Name: "cat_tabs_not_blank", Args: []string{"-b", "-s"}, Stdin: []byte("\t\n\t\t\n\t\n"), ExitCode: 0},
		{Name: "cat_no_trailing_newline", Args: []string{"-n"}, Stdin: []byte("hello"), ExitCode: 0},
	}
	fixtures := catFixtures(t,
		fixture{name: "one.txt", content: "one\n\ntwo\n"},
		fixture{name: "three.txt", content: "three\n"},
	)
	tests = append(tests,
		testutils.DiffTest{Name: "cat_numbered_files", Args: []string{"-n", "one.txt", "three.txt"}, WorkDir: fixtures, ExitCode: 0},
		testutils.DiffTest{Name: "cat_nonblank_numbered_files", Args: []string{"-b", "one.txt", "three.txt"}, WorkDir: fixtures, ExitCode: 0},
	)
	runCatDiffTests(t, tests)
}

// TestCatMeetsR3SqueezeBlank covers the srd006-cat R3 differential cases: -s
// writes the first blank line of a run and drops the later ones (R3.1), the
// run detection spans file boundaries (R3.2), and squeezing happens before
// numbering -n and -b so the suppressed lines consume no numbers (R3.3).
func TestCatMeetsR3SqueezeBlank(t *testing.T) {
	tests := []testutils.DiffTest{
		{Name: "cat_squeeze_blanks", Args: []string{"-s"}, Stdin: []byte("a\n\n\n\nb\n"), ExitCode: 0},
		{Name: "cat_squeeze_leading_blanks", Args: []string{"-s"}, Stdin: []byte("\n\n\nz\n"), ExitCode: 0},
		{Name: "cat_squeeze_trailing_blanks", Args: []string{"-s"}, Stdin: []byte("a\n\n\n\n"), ExitCode: 0},
		{Name: "cat_squeeze_only_blanks", Args: []string{"-s"}, Stdin: []byte("\n\n\n"), ExitCode: 0},
		{Name: "cat_combined_ns", Args: []string{"-n", "-s"}, Stdin: []byte("a\n\n\n\nb\n"), ExitCode: 0},
		{Name: "cat_combined_bs", Args: []string{"-b", "-s"}, Stdin: []byte("first\n\n\nsecond\n"), ExitCode: 0},
	}
	fixtures := catFixtures(t,
		fixture{name: "tail_blank.txt", content: "x\n\n"},
		fixture{name: "head_blank.txt", content: "\n\ny\n"},
	)
	tests = append(tests,
		testutils.DiffTest{Name: "cat_squeeze_across_files", Args: []string{"-s", "tail_blank.txt", "head_blank.txt"}, WorkDir: fixtures, ExitCode: 0},
		testutils.DiffTest{Name: "cat_squeeze_numbered_across_files", Args: []string{"-s", "-n", "tail_blank.txt", "head_blank.txt"}, WorkDir: fixtures, ExitCode: 0},
	)
	runCatDiffTests(t, tests)
}

// TestCatMeetsR4NonPrinting covers the srd006-cat R4 differential cases: -v
// displays the control and high bytes in caret and M- notation while the tab
// and the newline stay raw (R4.1, R4.2), -E puts a "$" before each newline and
// none after an unterminated last line (R4.3), -T shows the tab as "^I" while
// the other control bytes still pass through raw (R4.4), -A composes -v -E -T
// (R4.5), -e is -v -E (R4.6), -t is -v -T (R4.7), -u is accepted without effect
// (R4.8), the display composes with -n, -b and -s with blankness judged on the
// raw line (R4.9), and a line one file leaves unterminated is transformed and
// terminated by the next file. The text cases run beside the whole-byte cases
// (AC5: text and binary inputs).
func TestCatMeetsR4NonPrinting(t *testing.T) {
	tests := []testutils.DiffTest{
		{Name: "cat_show_nonprinting", Args: []string{"-v"}, Stdin: []byte("\x01\x09\x1b\x7f\x80\xff"), ExitCode: 0},
		{Name: "cat_show_ends", Args: []string{"-E"}, Stdin: []byte("line one\nline two\n"), ExitCode: 0},
		{Name: "cat_show_tabs", Args: []string{"-T"}, Stdin: []byte("col1\tcol2\tcol3"), ExitCode: 0},
		{Name: "cat_show_all", Args: []string{"-A"}, Stdin: []byte("\x01\thello\n"), ExitCode: 0},
		{Name: "cat_flag_e", Args: []string{"-e"}, Stdin: []byte("\x01hello\n"), ExitCode: 0},
		{Name: "cat_flag_t", Args: []string{"-t"}, Stdin: []byte("\x01\thello"), ExitCode: 0},
		{Name: "cat_flag_u_accepted", Args: []string{"-u"}, Stdin: []byte("test"), ExitCode: 0},
		{Name: "cat_v_every_byte", Args: []string{"-v"}, Stdin: everyByteValue(), ExitCode: 0},
		{Name: "cat_A_every_byte", Args: []string{"-A"}, Stdin: everyByteValue(), ExitCode: 0},
		{Name: "cat_bundle_vET", Args: []string{"-vET"}, Stdin: []byte("\x01\tend\n"), ExitCode: 0},
		{Name: "cat_bundle_vE", Args: []string{"-vE"}, Stdin: []byte("\x01end\n"), ExitCode: 0},
		{Name: "cat_bundle_vT", Args: []string{"-vT"}, Stdin: []byte("\x01\tend\n"), ExitCode: 0},
		{Name: "cat_long_show_nonprinting", Args: []string{"--show-nonprinting"}, Stdin: []byte("\x01\x7f\ta\n"), ExitCode: 0},
		{Name: "cat_long_show_ends", Args: []string{"--show-ends"}, Stdin: []byte("a\n"), ExitCode: 0},
		{Name: "cat_long_show_tabs", Args: []string{"--show-tabs"}, Stdin: []byte("a\tb\n"), ExitCode: 0},
		{Name: "cat_long_show_all", Args: []string{"--show-all"}, Stdin: []byte("\x01\tb\n"), ExitCode: 0},
		{Name: "cat_numbered_show_all", Args: []string{"-n", "-A"}, Stdin: []byte("a\n\nb\n"), ExitCode: 0},
		{Name: "cat_nonblank_numbered_show_ends", Args: []string{"-b", "-E"}, Stdin: []byte("a\n\nb\n"), ExitCode: 0},
		{Name: "cat_squeezed_numbered_show_all", Args: []string{"-Anbs"}, Stdin: []byte("\x01\n\n\t\n\n\x7f\n"), ExitCode: 0},
		{Name: "cat_flag_u_with_flags", Args: []string{"-uA"}, Stdin: []byte("\x01\tz\n"), ExitCode: 0},
	}
	fixtures := catFixtures(t,
		fixture{name: "tail_ctrl.txt", content: "no-1\x01"},
		fixture{name: "head_tab.txt", content: "\tb\n"},
	)
	tests = append(tests,
		testutils.DiffTest{Name: "cat_display_across_files", Args: []string{"-A", "tail_ctrl.txt", "head_tab.txt"}, WorkDir: fixtures, ExitCode: 0},
		testutils.DiffTest{Name: "cat_display_numbered_across_files", Args: []string{"-n", "-A", "tail_ctrl.txt", "head_tab.txt"}, WorkDir: fixtures, ExitCode: 0},
	)
	runCatDiffTests(t, tests)
}

// TestCatMeetsR5ErrorHandling covers the srd006-cat R5 differential cases:
// a clean run exits 0 (R5.1), a missing operand exits 1 with its error on
// stderr while later operands are still processed (R5.2, the test-rel01.1
// cat_missing_file case), the run stays the same whether the missing operand
// is the only one or sits among good ones, with the line count flowing
// across the operand that failed (R5.2), an operand that is a directory
// reports the same "Is a directory" read fault gcat reports (R5.2), and an
// unreadable operand reports Permission denied (R5.2) — skipped under a
// root account, where no file is unreadable. Both binaries report the
// program name from argv[0] and the reason from the errno text, so the
// messages compare byte-for-byte without normalization (test-rel01.1).
func TestCatMeetsR5ErrorHandling(t *testing.T) {
	fixtures := catFixtures(t,
		fixture{name: "real.txt", content: "data\n"},
		fixture{name: "tail.txt", content: "tail\n"},
		fixture{name: "noperm.txt", content: "secret\n"},
	)
	if err := os.Chmod(filepath.Join(fixtures, "noperm.txt"), 0o000); err != nil {
		t.Fatalf("chmod 000 noperm.txt: %v", err)
	}
	if err := os.Mkdir(filepath.Join(fixtures, "subdir"), 0o755); err != nil {
		t.Fatalf("mkdir subdir: %v", err)
	}
	tests := []testutils.DiffTest{
		{Name: "cat_exit_zero_success", Args: []string{"real.txt"}, WorkDir: fixtures, ExitCode: 0},
		{Name: "cat_missing_file", Args: []string{"missing.txt", "real.txt"}, WorkDir: fixtures, ExitCode: 1},
		{Name: "cat_missing_file_alone", Args: []string{"missing.txt"}, WorkDir: fixtures, ExitCode: 1},
		{Name: "cat_missing_file_middle", Args: []string{"real.txt", "missing.txt", "tail.txt"}, WorkDir: fixtures, ExitCode: 1},
		{Name: "cat_missing_file_numbered", Args: []string{"-n", "real.txt", "missing.txt", "tail.txt"}, WorkDir: fixtures, ExitCode: 1},
		{Name: "cat_directory_operand", Args: []string{"subdir", "tail.txt"}, WorkDir: fixtures, ExitCode: 1},
	}
	if os.Geteuid() != 0 {
		tests = append(tests,
			testutils.DiffTest{Name: "cat_unreadable_file", Args: []string{"noperm.txt", "tail.txt"}, WorkDir: fixtures, ExitCode: 1})
	}
	runCatDiffTests(t, tests)
}

// writeErrorStdoutTimeout bounds each R5.3 and R5.4 invocation: a stdout
// fault must be detected and end the run, so a test that waits past the
// bound means the process hung, which R5.3 forbids.
const writeErrorStdoutTimeout = 10 * time.Second

// runWithReadOnlyStdout executes the built cat with its stdout bound to a
// file descriptor opened read-only: every write fails EBADF without any
// signal. dir is the child's working directory (empty: inherit the test's).
// It returns the exit code and captured stderr, and fails the test when the
// child is still running after writeErrorStdoutTimeout, the hang R5.3
// forbids.
func runWithReadOnlyStdout(t *testing.T, bin string, args []string, stdin []byte, dir string) (int, string) {
	t.Helper()
	roPath := filepath.Join(t.TempDir(), "readonly-stdout")
	ro, err := os.OpenFile(roPath, os.O_RDONLY|os.O_CREATE, 0o644)
	if err != nil {
		t.Fatalf("open read-only stdout file: %v", err)
	}
	t.Cleanup(func() { _ = ro.Close() })
	ctx, cancel := context.WithTimeout(context.Background(), writeErrorStdoutTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Dir = dir
	cmd.Stdin = bytes.NewReader(stdin)
	cmd.Stdout = ro
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	runErr := cmd.Run()
	if ctx.Err() != nil {
		t.Fatalf("cat %v with a read-only stdout hung past %s", args, writeErrorStdoutTimeout)
	}
	if runErr == nil {
		return 0, stderr.String()
	}
	var exitErr *exec.ExitError
	if !errors.As(runErr, &exitErr) {
		t.Fatalf("cat %v with a read-only stdout: cannot run: %v", args, runErr)
	}
	return exitErr.ExitCode(), stderr.String()
}

// TestCatR5WriteError covers the srd006-cat R5.3 cases the differential
// harness cannot present: stdout that fails on every write, EBADF from a
// read-only descriptor standing in for the full-disk fault. The write error
// must be detected and reported once as gcat's "cat: write error: reason",
// both without and with the transform flags, whose buffering defers the
// report to the flush; the exit code must be 1; the process must not hang;
// and the remaining operands are not processed, the way gcat stops at its
// first write error, which the single-line stderr pins.
func TestCatR5WriteError(t *testing.T) {
	bin := buildCat(t, "cat")
	fixtures := catFixtures(t,
		fixture{name: "one.txt", content: "one\n"},
		fixture{name: "two.txt", content: "two\n"},
	)
	tests := []struct {
		name string
		args []string
		dir  string
	}{
		{name: "stdin_plain", args: nil, dir: ""},
		{name: "stdin_numbered", args: []string{"-n"}, dir: ""},
		{name: "files_stop_after_first", args: []string{"one.txt", "two.txt"}, dir: fixtures},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// A megabyte of input: the write fault must surface early, and
			// the run must end before the input is drained.
			stdin := bytes.Repeat([]byte("x\n"), 1<<16)
			exit, stderr := runWithReadOnlyStdout(t, bin, test.args, stdin, test.dir)
			if exit != 1 {
				t.Fatalf("exit code = %d, want 1", exit)
			}
			if stderr != "cat: write error: Bad file descriptor\n" {
				t.Fatalf("stderr = %q, want exactly one \"cat: write error: Bad file descriptor\" line", stderr)
			}
		})
	}
}

// TestCatR5SIGPIPEExitsZero covers the srd006-cat R5.4 case: when the
// downstream consumer closes stdout, the SIGPIPE handler pkg/sys installs
// at startup (signal.Notify on a buffered channel, a dedicated goroutine
// calling os.Exit(0), no signal.Ignore) takes the exit, so the run ends
// silently with 0 and never non-zero, never hanging. Plain, numbered and
// full-display writes all go through the same contract. The write fault the
// broken pipe also reports (EPIPE) ends the run with the same exit 0 and an
// empty stderr, matching gcat's silence when a consumer closes the pipe.
func TestCatR5SIGPIPEExitsZero(t *testing.T) {
	bin := buildCat(t, "cat")
	for _, test := range []struct {
		name string
		args []string
	}{
		{name: "plain"},
		{name: "numbered", args: []string{"-n"}},
		{name: "full_display", args: []string{"-A"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			stderr := runOnBrokenPipe(t, bin, test.args)
			if stderr != "" {
				// The EPIPE write fault a broken pipe also reports ends the
				// run the same silent way (R5.4), no "write error" line.
				t.Fatalf("stderr = %q, want empty (R5.4: the closed pipe must end the run silently)", stderr)
			}
		})
	}
}

// runOnBrokenPipe runs the built cat with its stdout a pipe whose read end
// closes as soon as the child starts, and writes more input than a pipe
// buffers, so the child's writes raise SIGPIPE. It fails the test on a
// non-zero exit (R5.4: never one), on a stderr report (the run must end
// silently), and when the child hangs past writeErrorStdoutTimeout (R5.3:
// the run must not), and returns the captured stderr.
func runOnBrokenPipe(t *testing.T, bin string, args []string) string {
	t.Helper()
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	t.Cleanup(func() { _ = reader.Close(); _ = writer.Close() })
	ctx, cancel := context.WithTimeout(context.Background(), writeErrorStdoutTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, args...)
	// A megabyte of input pushes past the pipe buffer, so the child must
	// write to the pipe rather than exit on an empty read.
	cmd.Stdin = bytes.NewReader(bytes.Repeat([]byte("x\n"), 1<<16))
	cmd.Stdout = writer
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		t.Fatalf("cannot start %v: %v", args, err)
	}
	// Break the pipe: with the only read end closed, the child's writes to
	// its stdout raise SIGPIPE.
	_ = reader.Close()
	if err := cmd.Wait(); err != nil {
		if ctx.Err() != nil {
			t.Fatalf("cat %v hung on the broken pipe past %s", args, writeErrorStdoutTimeout)
		}
		t.Fatalf("cat %v on a closed pipe exited non-zero, want 0 (R5.4): %v", args, err)
	}
	return stderr.String()
}
