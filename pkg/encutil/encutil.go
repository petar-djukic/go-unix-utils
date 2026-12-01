// Copyright (c) 2026 Petar Djukic. All rights reserved.
// SPDX-License-Identifier: MIT

// Package encutil is the shared encoding and decoding pipeline for
// go-unix-utils (srd088-encutil): one Encode pipeline that reads all of its
// input, encodes it and writes the encoded text wrapped at a configurable
// column (srd088-encutil R1), one Decode pipeline that strips the whitespace
// out of encoded input, optionally strips the characters outside the scheme's
// alphabet, and writes the decoded bytes (srd088-encutil R2), and OpenInput,
// which resolves a file operand or standard input (srd088-encutil R3). The
// package carries no encoding scheme of its own: callers supply the scheme
// through the encode and decode functions in EncoderConfig and DecoderConfig,
// so the base32, base64 and basenc cmd/ utilities share this pipeline instead
// of each reimplementing the encode-wrap-write and decode-ignore-garbage
// flows (srd088-encutil problem, non-goals). Because the alphabet is the
// scheme's knowledge and IgnoreGarbage is the pipeline's, the decode function
// marks a character it cannot use as garbage through its error, as
// OffsetError spells out, and Decode drops what the error names only when
// cfg.IgnoreGarbage asks for it.
package encutil

import (
	"errors"
	"io"
	"os"
	"strings"
)

// EncoderConfig selects encoding behavior (srd088-encutil R1.1).
type EncoderConfig struct {
	// Encode turns the input bytes into encoded text, the scheme itself —
	// encoding/base64's EncodeToString, say. It cannot fail; an encoder
	// that rejects some input rejects it before Encode is called.
	Encode func(src []byte) string

	// WrapCol is the wrap column, in characters per output line
	// (srd088-encutil R1.2). Zero — or less — disables wrapping, one line
	// then carrying the whole encoding (srd088-encutil R1.3); the
	// utilities that wrap by default pass 76.
	WrapCol int
}

// DecoderConfig selects decoding behavior (srd088-encutil R2.1).
type DecoderConfig struct {
	// Decode turns the cleaned text into decoded bytes, the scheme
	// itself. It receives the input with its whitespace stripped — and,
	// when IgnoreGarbage is set, one garbage character gone for each
	// failure that named one — and still owns the scheme: misplaced
	// padding and truncated input fail however its decoder does. Its
	// error for a character outside the alphabet implements OffsetError,
	// which is how the pipeline learns what to drop.
	Decode func(src string) ([]byte, error)

	// IgnoreGarbage strips the characters the decode function names as
	// garbage instead of failing the decode (srd088-encutil R2.2). Left
	// false, any invalid character fails the decode (srd088-encutil
	// R2.3).
	IgnoreGarbage bool
}

// OffsetError is how a decode function names one garbage character. Its
// Offset method reports the byte index, within the string the decode function
// was handed, of the character outside the scheme's alphabet that made
// decoding fail; Decode — with IgnoreGarbage set — drops that character and
// decodes again (srd088-encutil R2.2). A failure whose cause is not a
// droppable character — misplaced padding, a truncated final group, an
// offset past the text — stays an ordinary error and fails the decode even
// with IgnoreGarbage set, matching the reference utilities, whose
// ignore-garbage mode only drops non-alphabet characters.
type OffsetError interface {
	error

	// Offset reports the byte index, within the string the decode
	// function received, of the garbage character the error names.
	Offset() int
}

// Encode reads all of r, encodes it with cfg.Encode and writes the encoded
// text to w, wrapping it at cfg.WrapCol characters per line — every line,
// the shorter last one included, ends in a newline (srd088-encutil R1.2).
// When WrapCol disables wrapping the whole encoding goes out as a single
// line followed by a newline (srd088-encutil R1.3). Input that encodes to
// nothing — empty input, no scheme emitting padding for it — writes nothing
// at all, so an encoding of an empty stream is an empty file or pipe as the
// reference utilities produce. Errors reading r or writing w return as they
// surface.
func Encode(r io.Reader, w io.Writer, cfg EncoderConfig) error {
	src, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	return writeWrapped(w, cfg.Encode(src), cfg.WrapCol)
}

// writeWrapped writes encoded to w under wrapCol's column rule: nothing when
// encoded is empty, one newline-terminated line when wrapCol disables
// wrapping, and otherwise chunks of at most wrapCol characters, each
// newline-terminated, none empty.
func writeWrapped(w io.Writer, encoded string, wrapCol int) error {
	if encoded == "" {
		return nil
	}
	if wrapCol <= 0 {
		_, err := io.WriteString(w, encoded+"\n")
		return err
	}
	runes := []rune(encoded)
	for pos := 0; pos < len(runes); pos += wrapCol {
		end := pos + wrapCol
		if end > len(runes) {
			end = len(runes)
		}
		if _, err := io.WriteString(w, string(runes[pos:end])+"\n"); err != nil {
			return err
		}
	}
	return nil
}

// Decode reads all of r and writes the decoded bytes of it to w. It strips
// the ASCII whitespace — space, tab, newline, vertical tab, form feed and
// carriage return — out of everything it reads (srd088-encutil R2.2), and
// hands the rest to cfg.Decode. With cfg.IgnoreGarbage unset, an invalid
// character fails Decode with the decode function's error (srd088-encutil
// R2.3); with it set, the invalid characters the decode function names as
// garbage — each through an OffsetError — are dropped from the text, one per
// failing attempt, until the decoded result writes out, the text runs empty
// or a structural failure or an unnamed error stops the decode
// (srd088-encutil R2.2). Errors reading r or writing w return as they
// surface.
func Decode(r io.Reader, w io.Writer, cfg DecoderConfig) error {
	data, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	src := stripWhitespace(string(data))
	dst, err := cfg.Decode(src)
	if err != nil && cfg.IgnoreGarbage {
		dst, err = decodeIgnoringGarbage(cfg, src)
	}
	if err != nil {
		return err
	}
	_, err = w.Write(dst)
	return err
}

// decodeIgnoringGarbage runs cfg.Decode over src again and again, each time
// dropping the garbage character its error names, returning the first
// success; a failure that names no droppable character, or one whose offset
// lies outside src, stops the decode with that error. Every dropping round
// shortens src by one character, so the attempts are finite.
func decodeIgnoringGarbage(cfg DecoderConfig, src string) ([]byte, error) {
	for {
		dst, err := cfg.Decode(src)
		if err == nil {
			return dst, nil
		}
		off, ok := garbageOffset(err)
		if !ok || off < 0 || off >= len(src) {
			return nil, err
		}
		src = src[:off] + src[off+1:]
	}
}

// garbageOffset reports whether err names a garbage character and the
// character's position in the text handed to the decode function, through
// the OffsetError interface the decode function's garbage errors implement.
func garbageOffset(err error) (int, bool) {
	var offset OffsetError
	if errors.As(err, &offset) {
		return offset.Offset(), true
	}
	return 0, false
}

// stripWhitespace removes the ASCII whitespace — space, tab, newline,
// vertical tab, form feed and carriage return — from s, the whitespace the
// decoding pipeline always ignores (srd088-encutil R2.2).
func stripWhitespace(s string) string {
	if !strings.ContainsAny(s, " \t\n\v\f\r") {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case ' ', '\t', '\n', '\v', '\f', '\r':
		default:
			b.WriteByte(s[i])
		}
	}
	return b.String()
}

// OpenInput opens filename for reading, or hands back standard input when
// filename is empty or "-", so an encoding utility's file operand reads like
// its stdin form (srd088-encutil R3.1). The caller closes the returned
// reader when it names a file, and owns the exit: when OpenInput fails the
// caller prints the error to standard error and exits 1, the file handling
// the encoding utilities' specifications put on them (srd088-encutil R3.2).
func OpenInput(filename string) (io.ReadCloser, error) {
	if filename == "" || filename == "-" {
		return os.Stdin, nil
	}
	return os.Open(filename)
}
