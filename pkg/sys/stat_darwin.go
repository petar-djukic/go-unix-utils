// Copyright (c) 2026 Petar Djukic. All rights reserved.
// SPDX-License-Identifier: MIT

//go:build darwin

package sys

import (
	"syscall"
	"time"
)

// statModTime returns the modification time from st.Mtimespec, Darwin's
// st_mtimespec field, where Linux spells the same struct slot st_mtim
// (srd002-sys R2.3, test-rel00.0 stat_modtime_populated).
func statModTime(st *syscall.Stat_t) time.Time {
	return time.Unix(st.Mtimespec.Sec, st.Mtimespec.Nsec)
}
