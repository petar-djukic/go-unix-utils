// Copyright (c) 2026 Petar Djukic. All rights reserved.
// SPDX-License-Identifier: MIT

package format

import (
	"io"
	"os"
	"sync"

	"github.com/petar-djukic/go-unix-utils/pkg/sys"
)

// The ANSI escape sequences assigned to each file type, GNU ls's LS_COLORS
// defaults (srd003-format R2.4, ls.c:103 dircolors.h). Regular files take no
// sequence: ls's fi indicator is empty, so plain names render in the terminal
// default with no reset needed.
const (
	colorDirectory = "\033[34m"   // directory: blue
	colorSymlink   = "\033[36m"   // symlink: cyan
	colorExec      = "\033[32m"   // executable: green
	colorBlock     = "\033[33;1m" // block device: yellow bold
	colorChar      = "\033[33;1m" // character device: yellow bold
	colorSocket    = "\033[35m"   // socket: magenta
	colorPipe      = "\033[33m"   // pipe (FIFO): yellow
	colorReset     = "\033[0m"    // ANSI reset to ordinary colors
)

// colorOverride holds the SetColorEnabled override (srd003-format R2.6). The
// override is process-global, so a mutex shields the two fields from the
// concurrent reads FileTypeColor and Reset make from any goroutine.
var colorOverride struct {
	mu      sync.Mutex
	set     bool // true once SetColorEnabled has overridden auto detection
	enabled bool // the override value while set
}

// FileTypeColor returns the ANSI escape sequence that colors a file of mode,
// or the empty string when color is off (srd003-format R2.1). The mode checks
// follow ls.c:273 get_color_indicator: file types win over permission bits,
// so a directory or symlink carrying an execute bit stays directory- or
// symlink-colored, and only a file of no special type with any execute bit is
// executable (srd003-format R2.4). Color is on when SetColorEnabled
// overridden it, otherwise when stdout is a TTY (srd003-format R2.3, R2.5):
// an automatic off — stdout redirected to a pipe or file — suppresses the
// sequence the same way ls --color=auto does.
func FileTypeColor(mode os.FileMode) string {
	if !colorEnabled() {
		return ""
	}
	switch {
	case mode&os.ModeDir != 0:
		return colorDirectory
	case mode&os.ModeSymlink != 0:
		return colorSymlink
	case mode&os.ModeSocket != 0:
		return colorSocket
	case mode&os.ModeNamedPipe != 0:
		return colorPipe
	case mode&(os.ModeDevice|os.ModeCharDevice) == os.ModeDevice|os.ModeCharDevice:
		return colorChar
	case mode&os.ModeDevice != 0:
		return colorBlock
	case mode&0o111 != 0:
		return colorExec
	default:
		return ""
	}
}

// Reset returns the ANSI reset sequence that turns a file's color back to the
// terminal default, or the empty string when color is off (srd003-format
// R2.2, R2.3). A utility prints it after each colored filename, and the
// suppression keeps redirected output free of escapes.
func Reset() string {
	if !colorEnabled() {
		return ""
	}
	return colorReset
}

// ColorEnabled reports whether w drives a terminal, and so whether color
// output to it is appropriate (srd003-format R2.3): anything but an *os.File
// is not a TTY, and a file is one only when its descriptor answers the
// TIOCGWINSZ ioctl through sys.IsTerminal — false for pipes, regular files,
// and other non-terminal descriptors.
func ColorEnabled(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok || f == nil {
		return false
	}
	return sys.IsTerminal(f.Fd())
}

// SetColorEnabled overrides the automatic TTY detection of ColorEnabled for
// the whole process (srd003-format R2.6): true makes FileTypeColor and Reset
// return sequences regardless of what stdout drives, supporting
// --color=always, and false makes them return empty strings regardless,
// supporting --color=never. Utilities and tests clear the override with
// ResetColorEnabled.
func SetColorEnabled(enabled bool) {
	colorOverride.mu.Lock()
	defer colorOverride.mu.Unlock()
	colorOverride.set = true
	colorOverride.enabled = enabled
}

// ResetColorEnabled clears any SetColorEnabled override, reverting
// FileTypeColor and Reset to automatic TTY detection (srd003-format R2.7).
// Utilities call it in deferred cleanup and tests in teardown, so an
// override never leaks past the run that set it.
func ResetColorEnabled() {
	colorOverride.mu.Lock()
	defer colorOverride.mu.Unlock()
	colorOverride.set = false
	colorOverride.enabled = false
}

// colorEnabled reports whether color output is on right now: the
// SetColorEnabled override when one is set, otherwise automatic detection on
// stdout — the writer a utility colorizes for (srd003-format R2.3, R2.6).
func colorEnabled() bool {
	colorOverride.mu.Lock()
	defer colorOverride.mu.Unlock()
	if colorOverride.set {
		return colorOverride.enabled
	}
	return ColorEnabled(os.Stdout)
}
