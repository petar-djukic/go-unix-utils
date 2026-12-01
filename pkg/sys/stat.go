// Copyright (c) 2026 Petar Djukic. All rights reserved.
// SPDX-License-Identifier: MIT

package sys

import (
	"fmt"
	"os"
	"syscall"
	"time"
)

// FileInfo is a file's extended metadata, the union of os.FileInfo and the
// struct syscall.Stat_t fields os does not expose (srd002-sys R2.2): the
// hard-link count, owner and group IDs, device and inode numbers, and the
// physical block counts that ls, du and find build their output from.
type FileInfo struct {
	Mode    os.FileMode // file mode and type bits (from syscall.Stat_t.Mode)
	Size    int64       // apparent file size in bytes (st_size)
	Nlink   uint64      // hard-link count (st_nlink)
	Uid     uint32      // owner user ID (st_uid)
	Gid     uint32      // owner group ID (st_gid)
	Rdev    uint64      // device ID for special files (st_rdev)
	Dev     uint64      // device ID of the containing filesystem (st_dev)
	Ino     uint64      // inode number (st_ino)
	Blocks  int64       // number of 512-byte blocks allocated (st_blocks)
	Blksize int64       // preferred I/O block size (st_blksize)
	ModTime time.Time   // modification time (st_mtime / st_mtimespec)
	Info    os.FileInfo // underlying os.FileInfo for os package compatibility
}

// Stat stats path, following symbolic links the way os.Stat does, and returns
// the extended metadata populated from syscall.Stat_t (srd002-sys R2.1).
func Stat(path string) (*FileInfo, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	return statFromOS(info)
}

// Lstat lstats path without following symbolic links, the way os.Lstat does,
// and returns the extended metadata populated from syscall.Stat_t
// (srd002-sys R2.1).
func Lstat(path string) (*FileInfo, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	return statFromOS(info)
}

// statFromOS builds the extended FileInfo from the os.FileInfo the standard
// library just produced: on darwin and linux its Sys() holds the raw
// syscall.Stat_t the os package got from the same stat.
func statFromOS(info os.FileInfo) (*FileInfo, error) {
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return nil, fmt.Errorf("sys: cannot populate FileInfo: %T is not *syscall.Stat_t", info.Sys())
	}
	fi := &FileInfo{Info: info}
	fillFromStat(fi, st)
	return fi, nil
}

// fillFromStat populates fi from the raw Unix stat record, abstracting the
// Darwin/Linux divergence behind one API (srd002-sys R2.3): the narrower and
// signed Darwin field types (Dev, Mode, Nlink, Rdev, Blksize) are widened
// and converted here, and the modification time comes from statModTime's
// platform-correct timespec field.
func fillFromStat(fi *FileInfo, st *syscall.Stat_t) {
	fi.Mode = fileMode(uint32(st.Mode))
	fi.Size = st.Size
	fi.Nlink = uint64(st.Nlink)
	fi.Uid = st.Uid
	fi.Gid = st.Gid
	fi.Rdev = uint64(st.Rdev)
	fi.Dev = uint64(st.Dev)
	fi.Ino = st.Ino
	fi.Blocks = st.Blocks
	fi.Blksize = int64(st.Blksize)
	fi.ModTime = statModTime(st)
}

// fileMode converts a raw Unix st_mode word to os.FileMode, mapping the
// S_IFMT type bits and the setuid, setgid and sticky bits exactly the way the
// os package does, so sys.FileInfo.Mode always equals os.FileInfo.Mode.
func fileMode(raw uint32) os.FileMode {
	mode := os.FileMode(raw & 0o777)
	switch raw & syscall.S_IFMT {
	case syscall.S_IFBLK:
		mode |= os.ModeDevice
	case syscall.S_IFCHR:
		mode |= os.ModeDevice | os.ModeCharDevice
	case syscall.S_IFDIR:
		mode |= os.ModeDir
	case syscall.S_IFIFO:
		mode |= os.ModeNamedPipe
	case syscall.S_IFLNK:
		mode |= os.ModeSymlink
	case syscall.S_IFSOCK:
		mode |= os.ModeSocket
	}
	if raw&syscall.S_ISGID != 0 {
		mode |= os.ModeSetgid
	}
	if raw&syscall.S_ISUID != 0 {
		mode |= os.ModeSetuid
	}
	if raw&syscall.S_ISVTX != 0 {
		mode |= os.ModeSticky
	}
	return mode
}
