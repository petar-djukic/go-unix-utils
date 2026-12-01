// Copyright (c) 2026 Petar Djukic. All rights reserved.
// SPDX-License-Identifier: MIT

package sys

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

// TestFillFromStat covers the fillFromStat clause of use case rel00.0-uc003-sys
// F3: populating FileInfo from the raw struct syscall.Stat_t must agree with
// os.Stat on every field, including ModTime read from the platform-correct
// timespec field, st_mtimespec on darwin and st_mtim on linux
// (srd002-sys R2.2, R2.3).
func TestFillFromStat(t *testing.T) {
	path := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(path, []byte("fillFromStat fixture\n"), 0o644); err != nil {
		t.Fatalf("cannot write the fixture: %v", err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("os.Stat(%q): %v", path, err)
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		t.Fatalf("os.Stat Sys() = %T, want *syscall.Stat_t", info.Sys())
	}
	fi := &FileInfo{Info: info}
	fillFromStat(fi, st)
	if fi.Mode != info.Mode() {
		t.Errorf("fillFromStat Mode = %v, want os.Stat's %v (raw mode %#x)", fi.Mode, info.Mode(), uint32(st.Mode))
	}
	if fi.Size != info.Size() {
		t.Errorf("fillFromStat Size = %d, want %d", fi.Size, info.Size())
	}
	if fi.Nlink != uint64(st.Nlink) {
		t.Errorf("fillFromStat Nlink = %d, want %d", fi.Nlink, st.Nlink)
	}
	if fi.Uid != st.Uid {
		t.Errorf("fillFromStat Uid = %d, want %d", fi.Uid, st.Uid)
	}
	if fi.Gid != st.Gid {
		t.Errorf("fillFromStat Gid = %d, want %d", fi.Gid, st.Gid)
	}
	if fi.Rdev != uint64(st.Rdev) {
		t.Errorf("fillFromStat Rdev = %d, want %d", fi.Rdev, st.Rdev)
	}
	if fi.Dev != uint64(st.Dev) {
		t.Errorf("fillFromStat Dev = %d, want %d", fi.Dev, st.Dev)
	}
	if fi.Ino != st.Ino {
		t.Errorf("fillFromStat Ino = %d, want %d", fi.Ino, st.Ino)
	}
	if fi.Blocks != st.Blocks {
		t.Errorf("fillFromStat Blocks = %d, want %d", fi.Blocks, st.Blocks)
	}
	if fi.Blksize != int64(st.Blksize) {
		t.Errorf("fillFromStat Blksize = %d, want %d", fi.Blksize, st.Blksize)
	}
	if !fi.ModTime.Equal(info.ModTime()) {
		t.Errorf("fillFromStat ModTime = %v, want os.Stat's %v (the platform-correct st_mtime field)", fi.ModTime, info.ModTime())
	}
}
