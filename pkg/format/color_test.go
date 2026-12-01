// Copyright (c) 2026 Petar Djukic. All rights reserved.
// SPDX-License-Identifier: MIT

package format_test

import (
	"bytes"
	"os"
	"testing"

	"golang.org/x/sys/unix"

	"github.com/petar-djukic/go-unix-utils/pkg/format"
)

// ptyPair allocates a pseudo-terminal so a test can make os.Stdout a terminal
// without a real window: /dev/ptmx hands out the master, ptySlavePath names
// the slave, and both files are closed when the test ends. It skips the test
// when no pseudo-terminal can be allocated, so the suite stays green on a
// machine without one.
func ptyPair(t *testing.T) (*os.File, *os.File) {
	t.Helper()
	master, err := os.OpenFile("/dev/ptmx", os.O_RDWR|unix.O_NOCTTY, 0)
	if err != nil {
		t.Skipf("cannot open /dev/ptmx: %v", err)
	}
	t.Cleanup(func() { _ = master.Close() })
	path, err := ptySlavePath(int(master.Fd()))
	if err != nil {
		t.Skipf("cannot find the pty slave: %v", err)
	}
	slave, err := os.OpenFile(path, os.O_RDWR|unix.O_NOCTTY, 0)
	if err != nil {
		t.Skipf("cannot open pty slave %s: %v", path, err)
	}
	t.Cleanup(func() { _ = slave.Close() })
	return master, slave
}

// withStdout runs run with the file descriptor behind os.Stdout redirected to
// f, restoring the original descriptor when run returns. The swap happens at
// the file-descriptor level, by duplicating onto fd 1, because the color
// automatic path reads os.Stdout, whose descriptor the ioctl inspects.
func withStdout(t *testing.T, f *os.File, run func()) {
	t.Helper()
	saved, err := unix.Dup(1) // os.Stdout is the *os.File over fd 1
	if err != nil {
		t.Fatalf("cannot save stdout: %v", err)
	}
	if err := unix.Dup2(int(f.Fd()), 1); err != nil {
		_ = unix.Close(saved)
		t.Fatalf("cannot redirect stdout: %v", err)
	}
	defer func() {
		_ = unix.Dup2(saved, 1)
		_ = unix.Close(saved)
	}()
	run()
}

// forceColor turns the color override on for the test, as the test suite's
// file_type_color_all_types setup does, and clears it again so the override
// never leaks into another test (srd003-format R2.7).
func forceColor(t *testing.T) {
	t.Helper()
	format.SetColorEnabled(true)
	t.Cleanup(format.ResetColorEnabled)
}

// TestFileTypeColorAllTypes covers test-rel00.0 file_type_color_all_types and
// srd003-format R2.1, R2.4: each of the eight file types receives GNU ls's
// default color, file types win over permission bits, and a regular file —
// ls's empty fi indicator — receives the empty sequence.
func TestFileTypeColorAllTypes(t *testing.T) {
	forceColor(t)
	tests := []struct {
		name string
		mode os.FileMode
		want string
	}{
		{"directory", os.ModeDir, "\033[34m"},
		{"directory with an execute bit", os.ModeDir | 0o755, "\033[34m"},
		{"symlink", os.ModeSymlink, "\033[36m"},
		{"symlink with an execute bit", os.ModeSymlink | 0o777, "\033[36m"},
		{"executable", 0o755, "\033[32m"},
		{"executable by owner only", 0o100, "\033[32m"},
		{"block device", os.ModeDevice, "\033[33;1m"},
		{"character device", os.ModeDevice | os.ModeCharDevice, "\033[33;1m"},
		{"socket", os.ModeSocket, "\033[35m"},
		{"pipe", os.ModeNamedPipe, "\033[33m"},
		{"regular", 0o644, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := format.FileTypeColor(tc.mode); got != tc.want {
				t.Errorf("FileTypeColor(%v: %s) = %q, want %q", tc.mode, tc.name, got, tc.want)
			}
		})
	}
}

// TestFileTypeColorFromStat covers srd003-format R2.1 against the os.FileMode
// real files carry: a plain file, an executable file, a directory, and a
// symlink colored from FileInfo.Mode the way ls would.
func TestFileTypeColorFromStat(t *testing.T) {
	forceColor(t)
	dir := t.TempDir()
	plain := dir + "/plain"
	if err := os.WriteFile(plain, []byte("x\n"), 0o644); err != nil {
		t.Fatalf("cannot write the plain file: %v", err)
	}
	runnable := dir + "/runnable"
	if err := os.WriteFile(runnable, []byte("x\n"), 0o700); err != nil {
		t.Fatalf("cannot write the executable file: %v", err)
	}
	if err := os.Chmod(runnable, 0o700); err != nil {
		t.Fatalf("cannot chmod the executable file: %v", err)
	}
	link := dir + "/link"
	if err := os.Symlink("plain", link); err != nil {
		t.Fatalf("cannot create the symlink: %v", err)
	}
	tests := []struct {
		name string
		mode os.FileMode
		want string
	}{
		{"plain file", mustMode(t, plain), ""},
		{"executable file", mustMode(t, runnable), "\033[32m"},
		{"directory", mustMode(t, dir), "\033[34m"},
		{"symlink", mustLstatMode(t, link), "\033[36m"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := format.FileTypeColor(tc.mode); got != tc.want {
				t.Errorf("FileTypeColor(%v: %s) = %q, want %q", tc.mode, tc.name, got, tc.want)
			}
		})
	}
}

// TestResetEnabled covers test-rel00.0 reset_color_enabled and srd003-format
// R2.2: with color on, Reset returns the ANSI reset sequence.
func TestResetEnabled(t *testing.T) {
	forceColor(t)
	if got := format.Reset(); got != "\033[0m" {
		t.Errorf("Reset() with color on = %q, want %q", got, "\033[0m")
	}
}

// TestColorDisabledSuppressesOutput covers test-rel00.0
// color_disabled_suppresses_output and srd003-format R2.6: the --color=never
// override makes FileTypeColor and Reset return empty strings whatever the
// mode is.
func TestColorDisabledSuppressesOutput(t *testing.T) {
	format.SetColorEnabled(false)
	t.Cleanup(format.ResetColorEnabled)
	if got := format.FileTypeColor(os.ModeDir); got != "" {
		t.Errorf("FileTypeColor(directory) with color disabled = %q, want empty", got)
	}
	if got := format.Reset(); got != "" {
		t.Errorf("Reset() with color disabled = %q, want empty", got)
	}
	format.SetColorEnabled(true)
	if got := format.Reset(); got != "\033[0m" {
		t.Errorf("Reset() after the override is reenabled = %q, want %q", got, "\033[0m")
	}
}

// TestResetColorEnabledRestoresAuto covers test-rel00.0
// reset_color_enabled_restores_auto and srd003-format R2.7: clearing the
// override reverts to automatic TTY detection, so ColorEnabled judges the
// writer alone and the effective state follows stdout.
func TestResetColorEnabledRestoresAuto(t *testing.T) {
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	t.Cleanup(func() { _ = reader.Close(); _ = writer.Close() })
	format.SetColorEnabled(true)
	format.ResetColorEnabled()
	if format.ColorEnabled(writer) {
		t.Errorf("ColorEnabled(pipe) after ResetColorEnabled = true, want false")
	}
	if !format.ColorEnabled(os.Stdout) {
		// go test redirects stdout, so automatic detection must suppress
		// both functions once the override is gone (srd003-format R2.3).
		if got := format.FileTypeColor(os.ModeDir); got != "" {
			t.Errorf("FileTypeColor(directory) with color off = %q, want empty", got)
		}
		if got := format.Reset(); got != "" {
			t.Errorf("Reset() with color off = %q, want empty", got)
		}
	}
}

// TestColorEnabledPipe covers test-rel00.0 color_enabled_pipe and
// srd003-format R2.3: a pipe is not a TTY for either end.
func TestColorEnabledPipe(t *testing.T) {
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	t.Cleanup(func() { _ = reader.Close(); _ = writer.Close() })
	if format.ColorEnabled(reader) {
		t.Errorf("ColorEnabled(pipe read end) = true, want false")
	}
	if format.ColorEnabled(writer) {
		t.Errorf("ColorEnabled(pipe write end) = true, want false")
	}
}

// TestColorEnabledNonFile covers test-rel00.0 color_enabled_non_file and
// srd003-format R2.3: a writer that is not an *os.File, including a nil
// writer, cannot drive a terminal.
func TestColorEnabledNonFile(t *testing.T) {
	if format.ColorEnabled(&bytes.Buffer{}) {
		t.Errorf("ColorEnabled(&bytes.Buffer{}) = true, want false")
	}
	if format.ColorEnabled(nil) {
		t.Errorf("ColorEnabled(nil) = true, want false")
	}
}

// TestColorAutoSuppressedOnPipedStdout covers srd003-format R2.3's automatic
// path: with stdout a pipe at the descriptor level and no override, color is
// off, so FileTypeColor and Reset return empty strings the way ls does when
// piped.
func TestColorAutoSuppressedOnPipedStdout(t *testing.T) {
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	t.Cleanup(func() { _ = reader.Close(); _ = writer.Close() })
	format.ResetColorEnabled()
	t.Cleanup(format.ResetColorEnabled)
	withStdout(t, writer, func() {
		if format.ColorEnabled(os.Stdout) {
			t.Fatalf("ColorEnabled(os.Stdout) with stdout a pipe = true, want false")
		}
		if got := format.FileTypeColor(os.ModeDir); got != "" {
			t.Errorf("FileTypeColor(directory) with piped stdout = %q, want empty", got)
		}
		if got := format.Reset(); got != "" {
			t.Errorf("Reset() with piped stdout = %q, want empty", got)
		}
	})
}

// TestColorEnabledTerminal covers srd003-format AC3's positive half and the
// enabled automatic path of R2.3: a writer whose descriptor is a pseudo-
// terminal — including os.Stdout itself, redirected to the pty — drives a
// TTY, so ColorEnabled is true and FileTypeColor and Reset return sequences.
func TestColorEnabledTerminal(t *testing.T) {
	master, slave := ptyPair(t)
	_ = master
	format.ResetColorEnabled()
	t.Cleanup(format.ResetColorEnabled)
	// ColorEnabled stays pure TTY detection by design (srd003-format R2.3):
	// the SetColorEnabled override governs FileTypeColor and Reset, never
	// ColorEnabled. The automatic path below proves a TTY stdout colors.
	if !format.ColorEnabled(slave) {
		t.Errorf("ColorEnabled(pty slave) = false, want true")
	}
	withStdout(t, slave, func() {
		if !format.ColorEnabled(os.Stdout) {
			t.Fatalf("ColorEnabled(os.Stdout) with stdout a pty = false, want true")
		}
		if got := format.FileTypeColor(os.ModeDir); got != "\033[34m" {
			t.Errorf("FileTypeColor(directory) with pty stdout = %q, want %q", got, "\033[34m")
		}
		if got := format.Reset(); got != "\033[0m" {
			t.Errorf("Reset() with pty stdout = %q, want %q", got, "\033[0m")
		}
	})
}

// mustMode returns the os.FileMode os.Stat reports for path.
func mustMode(t *testing.T, path string) os.FileMode {
	t.Helper()
	fi, err := os.Stat(path)
	if err != nil {
		t.Fatalf("os.Stat(%s): %v", path, err)
	}
	return fi.Mode()
}

// mustLstatMode returns the os.FileMode of path itself, following no symlink,
// the mode ls colors a symlink by.
func mustLstatMode(t *testing.T, path string) os.FileMode {
	t.Helper()
	fi, err := os.Lstat(path)
	if err != nil {
		t.Fatalf("os.Lstat(%s): %v", path, err)
	}
	return fi.Mode()
}
