// Copyright (c) 2026 Petar Djukic. All rights reserved.
// SPDX-License-Identifier: MIT

//go:build linux

package format_test

import (
	"fmt"

	"golang.org/x/sys/unix"
)

// ptySlavePath returns the slave device of a fresh /dev/ptmx master: linux
// unlocks the slave with TIOCSPTLCK and numbers it with TIOCGPTN, both
// ioctls on the master.
func ptySlavePath(masterFd int) (string, error) {
	if err := unix.IoctlSetPointerInt(masterFd, unix.TIOCSPTLCK, 0); err != nil {
		return "", err
	}
	n, err := unix.IoctlGetInt(masterFd, unix.TIOCGPTN)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("/dev/pts/%d", n), nil
}
