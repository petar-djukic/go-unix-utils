// Copyright (c) 2026 Petar Djukic. All rights reserved.
// SPDX-License-Identifier: MIT

//go:build linux

package sys

import (
	"syscall"
	"time"
)

// statModTime returns the modification time from st.Mtim, Linux's st_mtim
// field, where Darwin spells the same struct slot st_mtimespec
// (srd002-sys R2.3, test-rel00.0 stat_modtime_populated).
func statModTime(st *syscall.Stat_t) time.Time {
	return time.Unix(st.Mtim.Sec, st.Mtim.Nsec)
}
