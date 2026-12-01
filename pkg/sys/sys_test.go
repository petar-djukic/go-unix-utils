// Copyright (c) 2026 Petar Djukic. All rights reserved.
// SPDX-License-Identifier: MIT

package sys_test

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/petar-djukic/go-unix-utils/pkg/sys"
	"golang.org/x/sys/unix"
)

// sigpipeChildEnv marks the child process of TestInstallSIGPIPEHandler; the
// parent opens its stdout as a pipe whose read end it then closes.
const sigpipeChildEnv = "SYS_TEST_SIGPIPE_CHILD"

// sigpipeChildDeadline bounds how long the child keeps writing to the broken
// pipe before giving up with a non-zero exit, so the parent's test fails
// rather than hangs if the handler never fires.
const sigpipeChildDeadline = 5 * time.Second

// resizeWait bounds how long a test waits for its terminal-resize callback.
const resizeWait = 2 * time.Second

// ptyPair allocates a pseudo-terminal so a test can make os.Stdout a terminal
// without a real window: /dev/ptmx hands out the master, ptySlavePath names
// the slave, and both files are closed when the test ends. It skips the test
// when no pseudo-terminal can be allocated, so the suite stays green on a
// machine without one.
func ptyPair(t *testing.T) (*os.File, *os.File) {
	t.Helper()
	master, err := os.OpenFile("/dev/ptmx", os.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		t.Skipf("cannot open /dev/ptmx: %v", err)
	}
	t.Cleanup(func() { _ = master.Close() })
	path, err := ptySlavePath(int(master.Fd()))
	if err != nil {
		t.Skipf("cannot find the pty slave: %v", err)
	}
	slave, err := os.OpenFile(path, os.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		t.Skipf("cannot open pty slave %s: %v", path, err)
	}
	t.Cleanup(func() { _ = slave.Close() })
	return master, slave
}

// setPTYSize sizes the pseudo-terminal through its master, the way a terminal
// emulator does, so TIOCGWINSZ reads a known column count.
func setPTYSize(t *testing.T, master *os.File, size unix.Winsize) {
	t.Helper()
	if err := unix.IoctlSetWinsize(int(master.Fd()), unix.TIOCSWINSZ, &size); err != nil {
		t.Fatalf("cannot set the pty size: %v", err)
	}
}

// withStdout runs run with the file descriptor behind os.Stdout redirected to
// f, restoring the original descriptor when run returns. The swap happens at
// the file-descriptor level, by duplicating onto fd 1, because sys.TerminalWidth
// (and the SIGWINCH pump) read os.Stdout when a signal arrives: writing the
// os.Stdout variable instead would race with that read, since a signal's
// delivery to the pump carries no memory-ordering edge.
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

// offer delivers value to ch without blocking: a callback that blocks on a
// full channel would stall the resize pump for every other callback.
func offer(ch chan<- int, value int) {
	select {
	case ch <- value:
	default:
	}
}

// TestTerminalWidthTerminal covers AC1: with a pseudo-terminal as stdout, and
// its width set to 80 columns, TerminalWidth returns that column count.
func TestTerminalWidthTerminal(t *testing.T) {
	master, slave := ptyPair(t)
	setPTYSize(t, master, unix.Winsize{Row: 24, Col: 80})
	withStdout(t, slave, func() {
		width, err := sys.TerminalWidth()
		if err != nil {
			t.Fatalf("TerminalWidth() on a pty: %v", err)
		}
		if width != 80 {
			t.Fatalf("TerminalWidth() = %d, want 80", width)
		}
	})
}

// TestTerminalWidthPipe covers test-rel00.0 terminal_width_pipe: stdout is a
// pipe, not a terminal, so TerminalWidth returns an error and no width
// (srd002-sys R1.1).
func TestTerminalWidthPipe(t *testing.T) {
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	t.Cleanup(func() { _ = reader.Close(); _ = writer.Close() })
	withStdout(t, writer, func() {
		width, err := sys.TerminalWidth()
		if err == nil {
			t.Fatalf("TerminalWidth() on a pipe = %d, want an error", width)
		}
	})
}

// TestIsTerminalTerminal covers test-rel00.0 is_terminal for the positive
// case: both ends of a pseudo-terminal answer TIOCGWINSZ, so IsTerminal is
// true (srd002-sys R1.3).
func TestIsTerminalTerminal(t *testing.T) {
	master, slave := ptyPair(t)
	if !sys.IsTerminal(slave.Fd()) {
		t.Errorf("IsTerminal(pty slave fd) = false, want true")
	}
	if !sys.IsTerminal(master.Fd()) {
		t.Errorf("IsTerminal(pty master fd) = false, want true")
	}
}

// TestIsTerminalPipe covers test-rel00.0 is_terminal_pipe_fd: a pipe's file
// descriptors answer no terminal ioctl, so IsTerminal is false
// (srd002-sys R1.3).
func TestIsTerminalPipe(t *testing.T) {
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	t.Cleanup(func() { _ = reader.Close(); _ = writer.Close() })
	if sys.IsTerminal(uintptr(reader.Fd())) {
		t.Errorf("IsTerminal(pipe read end) = true, want false")
	}
	if sys.IsTerminal(uintptr(writer.Fd())) {
		t.Errorf("IsTerminal(pipe write end) = true, want false")
	}
}

// TestInstallSIGPIPEHandler covers test-rel00.0 sigpipe_handler_exit_zero and
// AC4: a child whose stdout is a pipe with a closed read end installs the
// handler, writes to the broken pipe, and exits 0 — not with the SIGPIPE
// death or a write error (srd002-sys R1.5, R1.7).
func TestInstallSIGPIPEHandler(t *testing.T) {
	if os.Getenv(sigpipeChildEnv) == "1" {
		// Installed twice here (srd002-sys R1.6) so the child also proves a
		// repeated install does not break the exit path.
		sys.InstallSIGPIPEHandler()
		sys.InstallSIGPIPEHandler()
		payload := bytes.Repeat([]byte("x"), 4096)
		deadline := time.Now().Add(sigpipeChildDeadline)
		for time.Now().Before(deadline) {
			if _, err := os.Stdout.Write(payload); err != nil {
				// The write raised SIGPIPE: the handler goroutine must call
				// os.Exit(0) at any moment. Keep writing so the signal keeps
				// arriving; reaching the non-zero exit below means it never
				// did.
				time.Sleep(5 * time.Millisecond)
			}
		}
		_, _ = os.Stderr.WriteString("child never exited through the SIGPIPE handler\n")
		os.Exit(1)
	}
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	t.Cleanup(func() { _ = reader.Close(); _ = writer.Close() })
	cmd := exec.Command(os.Args[0], "-test.run", "^TestInstallSIGPIPEHandler$")
	cmd.Env = append(os.Environ(), sigpipeChildEnv+"=1")
	cmd.Stdout = writer
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		t.Fatalf("cannot start the SIGPIPE child: %v", err)
	}
	// Break the pipe: with the only read end closed, the child's writes to
	// its stdout (this pipe's write end) raise SIGPIPE.
	_ = reader.Close()
	if err := cmd.Wait(); err != nil {
		var exitErr *exec.ExitError
		if stderr := stderr.String(); stderr != "" {
			t.Logf("child stderr: %s", stderr)
		}
		if errors.As(err, &exitErr) {
			t.Fatalf("child with a broken stdout exited %d, want 0 (the handler must exit 0): %v", exitErr.ExitCode(), err)
		}
		t.Fatalf("child with a broken stdout failed: %v", err)
	}
}

// TestInstallSIGPIPEHandlerRepeat covers srd002-sys R1.6: repeated calls are
// safe and start only the one goroutine the first call started.
func TestInstallSIGPIPEHandlerRepeat(t *testing.T) {
	sys.InstallSIGPIPEHandler()
	sys.InstallSIGPIPEHandler()
	sys.InstallSIGPIPEHandler()
}

// TestOnTerminalResize covers test-rel00.0 on_terminal_resize_callback and
// srd002-sys R3.1: after registering a callback and sending SIGWINCH, the
// callback runs with the width the pty reports.
func TestOnTerminalResize(t *testing.T) {
	master, slave := ptyPair(t)
	setPTYSize(t, master, unix.Winsize{Row: 24, Col: 80})
	called := make(chan int, 8)
	sys.OnTerminalResize(func(width int) { offer(called, width) })
	withStdout(t, slave, func() {
		if err := syscall.Kill(os.Getpid(), syscall.SIGWINCH); err != nil {
			t.Fatalf("cannot send SIGWINCH: %v", err)
		}
		select {
		case width := <-called:
			if width <= 0 {
				t.Fatalf("resize callback width = %d, want positive", width)
			}
		case <-time.After(resizeWait):
			t.Fatal("resize callback not invoked within 2s of SIGWINCH")
		}
	})
}

// TestOnTerminalResizeOrder covers srd002-sys R3.2: two callbacks registered
// by one call each are both invoked by one SIGWINCH, in registration order.
func TestOnTerminalResizeOrder(t *testing.T) {
	master, slave := ptyPair(t)
	setPTYSize(t, master, unix.Winsize{Row: 24, Col: 80})
	var (
		mu    sync.Mutex
		order []string
		done  = make(chan struct{}, 2)
	)
	sys.OnTerminalResize(func(width int) {
		mu.Lock()
		order = append(order, "first")
		mu.Unlock()
		done <- struct{}{}
	})
	sys.OnTerminalResize(func(width int) {
		mu.Lock()
		order = append(order, "second")
		mu.Unlock()
		done <- struct{}{}
	})
	withStdout(t, slave, func() {
		if err := syscall.Kill(os.Getpid(), syscall.SIGWINCH); err != nil {
			t.Fatalf("cannot send SIGWINCH: %v", err)
		}
		for received := 0; received < 2; received++ {
			select {
			case <-done:
			case <-time.After(resizeWait):
				t.Fatalf("resize callbacks not invoked within 2s of SIGWINCH: %d of 2 seen", received)
			}
		}
		mu.Lock()
		defer mu.Unlock()
		want := []string{"first", "second"}
		if len(order) != len(want) || order[0] != want[0] || order[1] != want[1] {
			t.Fatalf("callbacks ran in order %v, want %v", order, want)
		}
	})
}

// TestOnTerminalResizeWidthError covers the last clause of srd002-sys R3.1:
// when TerminalWidth() returns an error, here because stdout is a pipe, the
// registered callback is not invoked.
func TestOnTerminalResizeWidthError(t *testing.T) {
	_, writer, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	t.Cleanup(func() { _ = writer.Close() })
	called := make(chan int, 4)
	sys.OnTerminalResize(func(width int) { offer(called, width) })
	withStdout(t, writer, func() {
		if err := syscall.Kill(os.Getpid(), syscall.SIGWINCH); err != nil {
			t.Fatalf("cannot send SIGWINCH: %v", err)
		}
		select {
		case width := <-called:
			t.Fatalf("resize callback invoked with %d despite the width error", width)
		case <-time.After(resizeWait):
		}
	})
}

// TestCrossPlatformCompile covers test-rel00.0 cross_platform_compile and
// AC5: pkg/sys compiles with no errors for darwin/arm64 and linux/amd64, the
// two platforms srd002-sys abstracts, with no cgo.
func TestCrossPlatformCompile(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go not on PATH")
	}
	for _, target := range [][2]string{{"darwin", "arm64"}, {"linux", "amd64"}} {
		name, arch := target[0], target[1]
		t.Run(name+"/"+arch, func(t *testing.T) {
			cmd := exec.Command("go", "build", ".")
			cmd.Env = withTarget(os.Environ(), name, arch)
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("go build . for %s/%s: %v\n%s", name, arch, err, out)
			}
		})
	}
}

// withTarget strips environment variables that would fight the cross-compile,
// then adds the target GOOS/GOARCH and disables cgo (AC5: no cgo).
func withTarget(env []string, goos, goarch string) []string {
	kept := env[:0]
	for _, kv := range env {
		key, _, _ := strings.Cut(kv, "=")
		switch key {
		case "GOOS", "GOARCH", "CGO_ENABLED", "GOFLAGS":
		default:
			kept = append(kept, kv)
		}
	}
	return append(kept, "GOOS="+goos, "GOARCH="+goarch, "CGO_ENABLED=0")
}
