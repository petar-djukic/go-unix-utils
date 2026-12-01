// Copyright (c) 2026 Petar Djukic. All rights reserved.
// SPDX-License-Identifier: MIT

// Package sys is the syscall abstraction layer for go-unix-utils
// (srd002-sys): a stable, tested interface for terminal-width queries and TTY
// detection, extended file metadata beyond os.FileInfo, and SIGPIPE and
// SIGWINCH signal handling. It hides the Darwin/Linux divergence (struct
// layout, field names, narrower field types) behind one API, so the cmd/
// utilities never import golang.org/x/sys/unix directly.
package sys

import (
	"fmt"
	"os"
	"os/signal"
	"sync"
	"syscall"

	"golang.org/x/sys/unix"
)

// TerminalWidth returns the current terminal column count for stdout, read
// with the TIOCGWINSZ ioctl (srd002-sys R1.1). It returns an error, not a
// panic, when stdout is not a terminal or when the ioctl fails, so a caller
// can fall back to its own default width.
func TerminalWidth() (int, error) {
	winsize, err := unix.IoctlGetWinsize(int(os.Stdout.Fd()), unix.TIOCGWINSZ)
	if err != nil {
		return 0, fmt.Errorf("sys: terminal width: %w", err)
	}
	return int(winsize.Col), nil
}

// IsTerminal reports whether fd refers to a terminal (srd002-sys R1.3): the
// descriptor answers the TIOCGWINSZ ioctl. It is false for pipes, regular
// files, and other non-terminal descriptors. The caller extracts the fd from
// an io.Writer, usually by asserting it is an *os.File, as pkg/format's
// ColorEnabled does to suppress color when stdout is redirected.
func IsTerminal(fd uintptr) bool {
	_, err := unix.IoctlGetWinsize(int(fd), unix.TIOCGWINSZ)
	return err == nil
}

// sigpipeOnce keeps InstallSIGPIPEHandler idempotent (srd002-sys R1.6):
// repeated calls neither re-register the handler nor start extra goroutines.
var sigpipeOnce sync.Once

// InstallSIGPIPEHandler installs a SIGPIPE handler that exits 0 when stdout
// or stderr is closed by a downstream consumer (srd002-sys R1.5, R1.7): the
// signal is received, through signal.Notify on a buffered channel, by a
// dedicated goroutine that calls os.Exit(0). signal.Ignore is deliberately
// not used, so deferred cleanup never runs and the process terminates
// silently, the way GNU coreutils does when a consumer closes the pipe.
func InstallSIGPIPEHandler() {
	sigpipeOnce.Do(func() {
		signals := make(chan os.Signal, 1)
		signal.Notify(signals, syscall.SIGPIPE)
		go func() {
			<-signals
			os.Exit(0)
		}()
	})
}

// resize is the SIGWINCH pump shared by every OnTerminalResize callback
// (srd002-sys R3.2): one signal.Notify channel and one goroutine no matter
// how many callbacks register.
var resize struct {
	mu       sync.Mutex
	started  bool
	signals  chan os.Signal
	handlers []func(width int)
}

// OnTerminalResize registers callback to run on SIGWINCH (srd002-sys R3.1):
// when the terminal is resized the pump calls TerminalWidth() and invokes the
// callback with the new width, and the callback is not invoked at all when
// TerminalWidth() returns an error. Each call registers another callback; the
// callbacks are invoked in registration order (srd002-sys R3.2).
func OnTerminalResize(callback func(width int)) {
	resize.mu.Lock()
	defer resize.mu.Unlock()
	if !resize.started {
		resize.signals = make(chan os.Signal, 1)
		signal.Notify(resize.signals, syscall.SIGWINCH)
		go resizePump(resize.signals)
		resize.started = true
	}
	resize.handlers = append(resize.handlers, callback)
}

// resizePump receives each SIGWINCH and invokes every registered callback, in
// registration order, with the current terminal width (srd002-sys R3.1). A
// failed width query skips the whole pass: no callback runs on an error.
func resizePump(signals <-chan os.Signal) {
	for range signals {
		resize.mu.Lock()
		handlers := append(make([]func(width int), 0, len(resize.handlers)), resize.handlers...)
		resize.mu.Unlock()
		if len(handlers) == 0 {
			continue
		}
		width, err := TerminalWidth()
		if err != nil {
			continue
		}
		for _, handler := range handlers {
			handler(width)
		}
	}
}
