// Copyright (c) 2026 Petar Djukic. All rights reserved.
// SPDX-License-Identifier: MIT

package sys_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"

	"github.com/petar-djukic/go-unix-utils/pkg/sys"
)

// writeFixture creates one regular file to stat and returns its path.
func writeFixture(t *testing.T, name string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte("stat fixture content\n"), 0o644); err != nil {
		t.Fatalf("cannot write the fixture: %v", err)
	}
	return path
}

// TestStatKnownFile covers test-rel00.0 stat_known_file and AC2: for a known
// file, every extended field matches an independent syscall.Stat of the same
// file, and the os.FileInfo fields agree with os.Stat (srd002-sys R2.1, R2.2).
func TestStatKnownFile(t *testing.T) {
	path := writeFixture(t, "file")
	fi, err := sys.Stat(path)
	if err != nil {
		t.Fatalf("sys.Stat(%q): %v", path, err)
	}
	var ref syscall.Stat_t
	if err := syscall.Stat(path, &ref); err != nil {
		t.Fatalf("syscall.Stat(%q): %v", path, err)
	}
	if fi.Nlink != uint64(ref.Nlink) {
		t.Errorf("Nlink = %d, want %d", fi.Nlink, ref.Nlink)
	}
	if fi.Uid != ref.Uid {
		t.Errorf("Uid = %d, want %d", fi.Uid, ref.Uid)
	}
	if fi.Gid != ref.Gid {
		t.Errorf("Gid = %d, want %d", fi.Gid, ref.Gid)
	}
	if fi.Dev != uint64(ref.Dev) {
		t.Errorf("Dev = %d, want %d", fi.Dev, ref.Dev)
	}
	if fi.Ino != ref.Ino {
		t.Errorf("Ino = %d, want %d", fi.Ino, ref.Ino)
	}
	if fi.Blocks != ref.Blocks {
		t.Errorf("Blocks = %d, want %d", fi.Blocks, ref.Blocks)
	}
	osInfo, err := os.Stat(path)
	if err != nil {
		t.Fatalf("os.Stat(%q): %v", path, err)
	}
	if fi.Mode != osInfo.Mode() {
		t.Errorf("Mode = %v, want os.Stat's %v", fi.Mode, osInfo.Mode())
	}
	if fi.Size != osInfo.Size() {
		t.Errorf("Size = %d, want %d", fi.Size, osInfo.Size())
	}
	if fi.Info.Name() != osInfo.Name() {
		t.Errorf("Info.Name() = %q, want %q", fi.Info.Name(), osInfo.Name())
	}
	if !fi.ModTime.Equal(osInfo.ModTime()) {
		t.Errorf("ModTime = %v, want os.Stat's %v", fi.ModTime, osInfo.ModTime())
	}
}

// TestStatMatchesStatReference covers the stat(1) clause of test-rel00.0
// stat_known_file and AC2: the system stat(1) reports the same device, inode,
// owner, group, hard-link count and 512-byte block count sys.Stat does.
func TestStatMatchesStatReference(t *testing.T) {
	path := writeFixture(t, "file")
	fi, err := sys.Stat(path)
	if err != nil {
		t.Fatalf("sys.Stat(%q): %v", path, err)
	}
	dev, ino, uid, gid, nlink, blocks := statReference(t, path)
	if fi.Dev != dev {
		t.Errorf("Dev = %d, want stat(1)'s %d", fi.Dev, dev)
	}
	if fi.Ino != ino {
		t.Errorf("Ino = %d, want stat(1)'s %d", fi.Ino, ino)
	}
	if fi.Uid != uint32(uid) {
		t.Errorf("Uid = %d, want stat(1)'s %d", fi.Uid, uid)
	}
	if fi.Gid != uint32(gid) {
		t.Errorf("Gid = %d, want stat(1)'s %d", fi.Gid, gid)
	}
	if fi.Nlink != nlink {
		t.Errorf("Nlink = %d, want stat(1)'s %d", fi.Nlink, nlink)
	}
	if fi.Blocks != blocks {
		t.Errorf("Blocks = %d, want stat(1)'s %d", fi.Blocks, blocks)
	}
}

// statReference runs the system stat(1) on path and returns the device,
// inode, uid, gid, hard-link count and 512-byte block count it reports. It
// skips the test when stat(1) is missing or speaks neither the GNU (-c) nor
// the BSD (-f) dialect.
func statReference(t *testing.T, path string) (dev, ino, uid, gid, nlink uint64, blocks int64) {
	t.Helper()
	if _, err := exec.LookPath("stat"); err != nil {
		t.Skip("stat(1) not on PATH")
	}
	for _, dialect := range []struct{ flag, format string }{
		{"-c", "%d %i %u %g %h %b"},
		{"-f", "%d %i %u %g %l %b"},
	} {
		out, err := exec.Command("stat", dialect.flag, dialect.format, path).Output()
		if err != nil {
			continue
		}
		fields := strings.Fields(string(out))
		if len(fields) != 6 {
			continue
		}
		nums := make([]int64, 6)
		for i, field := range fields {
			value, parseErr := strconv.ParseInt(field, 10, 64)
			if parseErr != nil {
				nums = nil
				break
			}
			nums[i] = value
		}
		if nums == nil {
			continue
		}
		return uint64(nums[0]), uint64(nums[1]), uint64(nums[2]), uint64(nums[3]), uint64(nums[4]), nums[5]
	}
	t.Skipf("stat(1) recognized neither dialect for %s", path)
	return 0, 0, 0, 0, 0, 0
}

// TestStatHardLinkCount covers test-rel00.0 stat_hard_link_count: a file and
// one hard link to it share one inode, so Nlink is 2 (srd002-sys R2.2).
func TestStatHardLinkCount(t *testing.T) {
	path := writeFixture(t, "file")
	hard := filepath.Join(filepath.Dir(path), "hard")
	if err := os.Link(path, hard); err != nil {
		t.Fatalf("os.Link(%q, %q): %v", path, hard, err)
	}
	fi, err := sys.Stat(path)
	if err != nil {
		t.Fatalf("sys.Stat(%q): %v", path, err)
	}
	if fi.Nlink != 2 {
		t.Fatalf("Nlink with one hard link = %d, want 2", fi.Nlink)
	}
	if fi.Ino == 0 {
		t.Errorf("Ino = 0, want the inode of the linked file")
	}
}

// TestLstatSymlink covers test-rel00.0 lstat_symlink, AC3 and use case S2:
// Lstat on a symlink reports the symlink's own mode with the symlink type
// bit, while Stat follows the link and reports the target's mode.
func TestLstatSymlink(t *testing.T) {
	target := writeFixture(t, "target")
	link := filepath.Join(filepath.Dir(target), "link")
	if err := os.Symlink(target, link); err != nil {
		t.Fatalf("os.Symlink(%q, %q): %v", target, link, err)
	}
	li, err := sys.Lstat(link)
	if err != nil {
		t.Fatalf("sys.Lstat(%q): %v", link, err)
	}
	if li.Mode&os.ModeSymlink == 0 {
		t.Fatalf("sys.Lstat(link).Mode = %v, want the symlink type bit, not the target's (srd002-sys AC3)", li.Mode)
	}
	if li.Size != int64(len(target)) {
		t.Errorf("sys.Lstat(link).Size = %d, want the target path length %d", li.Size, len(target))
	}
	si, err := sys.Stat(link)
	if err != nil {
		t.Fatalf("sys.Stat(%q): %v", link, err)
	}
	if si.Mode&os.ModeSymlink != 0 {
		t.Fatalf("sys.Stat(link).Mode = %v, want the target's mode follow, not the symlink bit", si.Mode)
	}
	if !si.Mode.IsRegular() {
		t.Errorf("sys.Stat(link).Mode = %v, want the regular-file target mode", si.Mode)
	}
	if si.Size != int64(len("stat fixture content\n")) {
		t.Errorf("sys.Stat(link).Size = %d, want the target's size %d", si.Size, len("stat fixture content\n"))
	}
}

// TestStatModTime covers test-rel00.0 stat_modtime_populated: Stat's ModTime
// is non-zero and comes from the platform-correct timespec field, which is
// what os.Stat reads too, so the two agree (srd002-sys R2.3).
func TestStatModTime(t *testing.T) {
	path := writeFixture(t, "file")
	fi, err := sys.Stat(path)
	if err != nil {
		t.Fatalf("sys.Stat(%q): %v", path, err)
	}
	osInfo, err := os.Stat(path)
	if err != nil {
		t.Fatalf("os.Stat(%q): %v", path, err)
	}
	if fi.ModTime.IsZero() {
		t.Fatalf("ModTime is zero, want os.Stat's %v", osInfo.ModTime())
	}
	if !fi.ModTime.Equal(osInfo.ModTime()) {
		t.Fatalf("ModTime = %v, want os.Stat's %v (read from the platform-correct st_mtime field)", fi.ModTime, osInfo.ModTime())
	}
}
