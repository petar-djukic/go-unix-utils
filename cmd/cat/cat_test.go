// Copyright (c) 2026 Petar Djukic. All rights reserved.
// SPDX-License-Identifier: MIT

package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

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
// PATH, so the checks also pass on a machine without the GNU binaries.
func runCatDiffTests(t *testing.T, tests []testutils.DiffTest) {
	t.Helper()
	if _, err := exec.LookPath(gcatReference); err != nil {
		t.Skipf("%s is not on PATH (install the Homebrew coreutils reference)", gcatReference)
	}
	out := filepath.Join(t.TempDir(), "cat")
	cmd := exec.Command("go", "build", "-o", out, ".")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("go build .: %v\n%s", err, strings.TrimSpace(stderr.String()))
	}
	testutils.RunDiffTests(t, out, gcatReference, tests)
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
