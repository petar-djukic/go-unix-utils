// Copyright (c) 2026 Petar Djukic. All rights reserved.
// SPDX-License-Identifier: MIT

//go:build darwin

package format_test

import (
	"syscall"
	"unsafe"

	"golang.org/x/sys/unix"
)

// ptySlavePath returns the slave device of a fresh /dev/ptmx master, running
// the same three ioctls libc's openpty does on darwin: the master grants the
// pty to this user (TIOCPTYGRANT), unlocks the slave (TIOCPTYUNLK), and reads
// its name (TIOCPTYGNAME, whose argument is a 128-byte buffer); all on the
// master.
func ptySlavePath(masterFd int) (string, error) {
	if err := unix.IoctlSetPointerInt(masterFd, syscall.TIOCPTYGRANT, 0); err != nil {
		return "", err
	}
	if err := unix.IoctlSetPointerInt(masterFd, syscall.TIOCPTYUNLK, 0); err != nil {
		return "", err
	}
	var name [128]byte
	if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(masterFd), syscall.TIOCPTYGNAME,
		uintptr(unsafe.Pointer(&name[0]))); errno != 0 {
		return "", errno
	}
	return unix.ByteSliceToString(name[:]), nil
}
