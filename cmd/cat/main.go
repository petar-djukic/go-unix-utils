// Copyright (c) 2026 Petar Djukic. All rights reserved.
// SPDX-License-Identifier: MIT

// Command cat concatenates files (or stdin) to stdout. It is the
// go-unix-utils cat built to srd006-cat R1 to R4: verbatim concatenation of
// the operands in order, with stdin selected by no operands or by a "-"
// operand (R1); line numbering with -n and -b (R2); blank-line squeezing
// with -s (R3), squeezed before it is numbered, the order R3.3 fixes; and
// the non-printing display flags -v, -E, -T and their -A, -e, -t, -u
// shortcuts (R4), applied after squeezing in the order R4.9 fixes. The
// byte-exact error and exit-code contract (R5) is cat's remaining story
// (st013-cat-3).
package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/petar-djukic/go-unix-utils/pkg/sys"
)

func main() {
	// Required first, like every cmd/ utility that writes to stdout
	// (eng26-shared-protocols): a consumer that closes the pipe ends the
	// process silently with exit 0 instead of a panic report.
	sys.InstallSIGPIPEHandler()

	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// options are the srd006-cat R2 to R4 flags: -n numbers every line (R2.1),
// -b numbers only the non-blank lines (R2.2), -s collapses a run of blank
// lines into one (R3.1), and the R4 display flags make non-printing bytes
// visible (-v), end each line with a dollar ($) before its newline (-E),
// and show tabs as ^I (-T).
type options struct {
	numberAll       bool // -n, --number
	numberNonblank  bool // -b, --number-nonblank (implies -n, overrides it: R2.2, R2.3)
	squeezeBlank    bool // -s, --squeeze-blank
	showNonprinting bool // -v, --show-nonprinting (R4.1, R4.2)
	showEnds        bool // -E, --show-ends (R4.3)
	showTabs        bool // -T, --show-tabs (R4.4)
}

// transforms reports whether any flag changes the output, in which case cat
// must process lines instead of copying bytes unchanged (srd006-cat R1.4).
func (o options) transforms() bool {
	return o.numberAll || o.numberNonblank || o.squeezeBlank ||
		o.showNonprinting || o.showEnds || o.showTabs
}

// optionError is the parse rejection of an argument that is not an option
// cat knows. run prints the whole message, the reason line and gcat's Try
// hint, and exits 1 the way gcat does.
type optionError struct {
	message string
}

func (e *optionError) Error() string { return e.message }

// unrecognizedOption rejects a long option cat does not have, shaped as
// gcat's "cat: unrecognized option '--bogus'" for it.
func unrecognizedOption(progName, arg string) *optionError {
	return &optionError{message: fmt.Sprintf(
		"%s: unrecognized option '%s'\nTry '%s --help' for more information.", progName, arg, progName)}
}

// invalidOption rejects an unknown short flag in a bundle like "-nx", shaped
// as gcat's "cat: invalid option -- 'x'" for it.
func invalidOption(progName string, flag rune) *optionError {
	return &optionError{message: fmt.Sprintf(
		"%s: invalid option -- '%c'\nTry '%s --help' for more information.", progName, flag, progName)}
}

// run parses the arguments and drives the sources through stdout, returning
// the process exit code.
func run(args []string, stdout, stderr io.Writer) int {
	progName := filepath.Base(os.Args[0])
	opts, files, err := parseOptions(progName, args)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, err)
		return 1
	}
	if len(files) == 0 {
		files = []string{"-"} // srd006-cat R1.2: no operands, so read stdin
	}
	if opts.transforms() {
		return catTransformed(progName, opts, files, stdout, stderr)
	}
	return catPlain(progName, files, stdout, stderr)
}

// parseOptions splits the arguments into the cat options and the file
// operands. Short flags bundle GNU-style ("-ns" is "-n -s"), their long
// aliases are recognized, and "--" ends the options. A bare "-" is not an
// option but the stdin operand (srd006-cat R1.2). An option cat does not
// have is a parse rejection shaped as gcat shapes it.
func parseOptions(progName string, args []string) (options, []string, error) {
	var opts options
	var files []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--": // every remaining argument is a file operand
			return opts, append(files, args[i+1:]...), nil
		case arg == "-":
			files = append(files, arg)
		case strings.HasPrefix(arg, "--"):
			if !opts.setLong(arg) {
				return opts, nil, unrecognizedOption(progName, arg)
			}
		case len(arg) > 1 && arg[0] == '-':
			for _, flag := range arg[1:] {
				if !opts.setShort(flag) {
					return opts, nil, invalidOption(progName, flag)
				}
			}
		default:
			files = append(files, arg)
		}
	}
	return opts, files, nil
}

// setLong applies one long option, reporting whether cat knows it
// (srd006-cat R2 to R4).
func (o *options) setLong(arg string) bool {
	switch arg {
	case "--number":
		o.numberAll = true
	case "--number-nonblank":
		o.numberNonblank = true
	case "--squeeze-blank":
		o.squeezeBlank = true
	case "--show-nonprinting":
		o.showNonprinting = true
	case "--show-ends":
		o.showEnds = true
	case "--show-tabs":
		o.showTabs = true
	case "--show-all":
		o.showNonprinting, o.showEnds, o.showTabs = true, true, true
	default:
		return false
	}
	return true
}

// setShort applies one flag of a GNU-style bundle, reporting whether cat
// knows it (srd006-cat R2 to R4).
func (o *options) setShort(flag rune) bool {
	switch flag {
	case 'n':
		o.numberAll = true
	case 'b':
		o.numberNonblank = true
	case 's':
		o.squeezeBlank = true
	case 'v':
		o.showNonprinting = true
	case 'E':
		o.showEnds = true
	case 'T':
		o.showTabs = true
	case 'A': // R4.5: -v -E -T combined
		o.showNonprinting, o.showEnds, o.showTabs = true, true, true
	case 'e': // R4.6: -v -E combined
		o.showNonprinting, o.showEnds = true, true
	case 't': // R4.7: -v -T combined
		o.showNonprinting, o.showTabs = true, true
	case 'u': // R4.8: accepted, no effect on the output
	default:
		return false
	}
	return true
}

// catPlain concatenates every source to stdout with io.Copy, so the bytes
// pass through unchanged: binary input survives and no newline is added or
// removed (srd006-cat R1.4, R1.5). It returns the exit code: 1 when any
// source failed, with the failure reported to stderr and the remaining
// sources still processed.
func catPlain(progName string, files []string, stdout, stderr io.Writer) int {
	status := 0
	for _, name := range files {
		src, closer, err := openSource(name)
		if err != nil {
			reportOpenError(stderr, progName, name, err)
			status = 1
			continue
		}
		_, err = io.Copy(stdout, src)
		closeSource(closer)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "%s: %s: %v\n", progName, name, err)
			status = 1
		}
	}
	return status
}

// catTransformed concatenates every source to stdout through a single
// line-oriented state, so the transforms see one stream the way gcat does:
// the line number counts across files (R2.1), the blank-run detection spans
// file boundaries (R3.2), and an unterminated line one source leaves behind
// is completed by the next source rather than numbered twice (gcat turns
// "x" plus "y\n" into the one line "xy").
func catTransformed(progName string, opts options, files []string, stdout, stderr io.Writer) int {
	status := 0
	state := &lineState{number: 1} // R2.1: the count starts at 1 per invocation
	out := bufio.NewWriter(stdout)
	for _, name := range files {
		src, closer, err := openSource(name)
		if err != nil {
			reportOpenError(stderr, progName, name, err)
			status = 1
			continue
		}
		err = state.cat(out, src, opts)
		closeSource(closer)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "%s: %s: %v\n", progName, name, err)
			status = 1
		}
	}
	state.flush(out, opts)
	if err := out.Flush(); err != nil {
		_, _ = fmt.Fprintf(stderr, "%s: write error: %v\n", progName, err)
		status = 1
	}
	return status
}

// openSource returns the reader for one file argument: "-" reads stdin
// (srd006-cat R1.2), anything else opens the named file.
func openSource(name string) (io.Reader, io.Closer, error) {
	if name == "-" {
		return os.Stdin, nil, nil
	}
	file, err := os.Open(name)
	if err != nil {
		return nil, nil, err
	}
	return file, file, nil
}

// closeSource closes a source opened from a file; stdin is not closed.
func closeSource(closer io.Closer) {
	if closer != nil {
		_ = closer.Close()
	}
}

// reportOpenError writes a gcat-shaped "cat: file: reason" line for the
// source that could not be opened.
func reportOpenError(stderr io.Writer, progName, name string, err error) {
	var pathErr *fs.PathError
	if errors.As(err, &pathErr) {
		_, _ = fmt.Fprintf(stderr, "%s: %s: %v\n", progName, pathErr.Path, pathErr.Err)
		return
	}
	_, _ = fmt.Fprintf(stderr, "%s: %s: %v\n", progName, name, err)
}

// lineState carries one transformed pass across the sources of a cat
// invocation: the next line number (R2.1: it counts across files),
// whether the previously written line was blank (R3.1, R3.2: the run
// detection of -s), the line the previous source left unterminated,
// which a later line or the end of the invocation completes, and mark,
// the scratch buffer the -v/-T/-E display of one line is built into.
type lineState struct {
	number    int
	prevBlank bool
	holding   []byte
	mark      []byte
}

// cat applies the transforms to every line of one source. The caller feeds
// each source of the invocation in order; EOF leaves a held unterminated
// line waiting for the next source.
func (st *lineState) cat(w io.Writer, src io.Reader, opts options) error {
	reader := bufio.NewReader(src)
	for {
		line, err := reader.ReadBytes('\n')
		switch {
		case err == io.EOF && len(line) == 0:
			return nil
		case err == io.EOF: // the source's last line has no newline
			st.holding = append(st.holding, line...)
			return nil
		case err != nil:
			return err
		}
		st.write(w, st.resume(line), opts)
	}
}

// resume returns line preceded by a held line's bytes, if any, and empties
// the hold: the unterminated line the previous source left completes here.
func (st *lineState) resume(line []byte) []byte {
	if st.holding == nil {
		return line
	}
	completed := append(st.holding, line...)
	st.holding = nil
	return completed
}

// flush writes a line the last source left unterminated, so the invocation's
// final line is numbered and squeezed even without its newline (gcat with -n
// on "no-newline" writes "     1\tno-newline" and stops there).
func (st *lineState) flush(w io.Writer, opts options) {
	if st.holding == nil {
		return
	}
	held := st.holding
	st.holding = nil
	st.write(w, held, opts)
}

// appendVisible appends the srd006-cat R4.1 -v representation of one byte to
// out. A high byte (0x80-0xFF) takes the M- prefix and then the display of
// the byte 0x80 lower, which yields M-^X for 0x80-0x9F, M-X for 0xA0-0xFE and
// M-^? for 0xFF; a low control byte takes caret notation ^X (0x01 -> ^A,
// 0x1B -> ^[), and 0x7F is ^?. Tab and newline are not handled here: R4.2
// exempts them from -v, and the caller shows the tab only under -T.
func appendVisible(out []byte, ch byte) []byte {
	if ch >= 0x80 {
		out = append(out, 'M', '-')
		ch -= 0x80
	}
	switch {
	case ch == 0x7F:
		out = append(out, '^', '?')
	case ch < 0x20:
		out = append(out, '^', ch+0x40)
	default:
		out = append(out, ch)
	}
	return out
}

// write emits one complete line in the srd006-cat order (R3.3, R4.9): the -s
// squeeze decision first, then the -n/-b number prefix, then the line content
// through the -v/-T display, then the -E dollar before the newline, then the
// newline itself. Blankness is judged on the raw line as R2.4 defines it, so
// no display flag turns a blank line non-blank or vice versa; the only
// one-byte line, a bare newline, is exactly that blank line.
func (st *lineState) write(w io.Writer, line []byte, opts options) {
	blank := len(line) == 1 && line[0] == '\n'
	if opts.squeezeBlank && blank && st.prevBlank {
		return // R3.1: the first blank of a run is written, the later ones dropped
	}
	st.prevBlank = blank
	numbered := (opts.numberNonblank && !blank) || (opts.numberAll && !opts.numberNonblank)
	if numbered {
		_, _ = fmt.Fprintf(w, "%6d\t", st.number)
		st.number++
	}
	_, _ = w.Write(st.display(line, opts))
}

// display builds one line's bytes as the R4 display flags shape them, into
// the state's reused scratch buffer. A terminated line is split from its
// newline, which the display itself never transforms (R4.2), the -E dollar
// goes right before that newline (R4.3), and a line the invocation ends
// without a newline keeps its bytes with neither dollar nor newline, the way
// gcat writes one only before an actual newline.
func (st *lineState) display(line []byte, opts options) []byte {
	content, terminated := line, false
	if n := len(line); n > 0 && line[n-1] == '\n' {
		content, terminated = line[:n-1], true
	}
	st.mark = st.mark[:0]
	for _, ch := range content {
		st.mark = appendDisplayed(st.mark, ch, opts)
	}
	if opts.showEnds && terminated {
		st.mark = append(st.mark, '$')
	}
	if terminated {
		st.mark = append(st.mark, '\n')
	}
	return st.mark
}

// appendDisplayed appends one content byte to mark as the display flags
// shape it (srd006-cat R4): the tab takes ^I when -T is active (R4.4), the
// non-printing bytes take caret and M- notation when -v is (R4.1) with the
// tab among the bytes -v leaves raw (R4.2), and every other byte passes
// through unchanged.
func appendDisplayed(mark []byte, ch byte, opts options) []byte {
	switch {
	case opts.showTabs && ch == '\t':
		return append(mark, '^', 'I') // R4.4
	case opts.showNonprinting && ch != '\t' && (ch < 0x20 || ch >= 0x7F):
		return appendVisible(mark, ch) // R4.1; R4.2 exempts the tab from -v
	default:
		return append(mark, ch)
	}
}
