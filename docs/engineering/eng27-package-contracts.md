---
id: eng27-package-contracts
title: Package contracts
---

<!-- field: introduction -->
## Introduction

Each SRD's package contract, the exported symbols and the imports its package may use, and the packages it depends on. They moved here from the SRDs when the corpus became Markdown, as the SRD schema has no field for them (GH-5693). cobbler's analyzer reads them through the YAML view of the corpus.

<!-- section: srd001-testutils -->
## srd001-testutils

The package contract of srd001-testutils, pkg/testutils: Differential Testing Harness.

```yaml
package_contract:
  exports:
    - name: DiffTest
      signature: "type DiffTest struct { Name string; Args []string; Stdin []byte; Env []string; WorkDir string; ExitCode int; Normalize []NormalizeFunc; ExpectedFiles map[string][]byte }"
    - name: NormalizeFunc
      signature: "type NormalizeFunc = func([]byte) []byte"
    - name: RunDiffTests
      signature: "func RunDiffTests(t *testing.T, goBinary, refBinary string, tests []DiffTest)"
    - name: ComposeNormalizers
      signature: "func ComposeNormalizers(fns ...NormalizeFunc) NormalizeFunc"
    - name: TimestampNormalizer
      signature: "var TimestampNormalizer NormalizeFunc"
  imports:
    - testing
    - os
    - os/exec
  import_constraints:
    - "Must not import any cmd/ package."
    - "Must not import any other pkg/ package."
```

<!-- section: srd002-sys -->
## srd002-sys

The package contract of srd002-sys, pkg/sys: Syscall Abstractions.

```yaml
package_contract:
  exports:
    - name: FileInfo
      signature: "type FileInfo struct { Mode os.FileMode; Size int64; Nlink uint64; Uid uint32; Gid uint32; Rdev uint64; Dev uint64; Ino uint64; Blocks int64; Blksize int64; ModTime time.Time; AccessTime time.Time; ChangeTime time.Time; Info os.FileInfo }"
    - name: Stat
      signature: "func Stat(path string) (*FileInfo, error)"
    - name: Lstat
      signature: "func Lstat(path string) (*FileInfo, error)"
    - name: TerminalWidth
      signature: "func TerminalWidth() (int, error)"
    - name: IsTerminal
      signature: "func IsTerminal(fd uintptr) bool"
    - name: InstallSIGPIPEHandler
      signature: "func InstallSIGPIPEHandler()"
    - name: OnTerminalResize
      signature: "func OnTerminalResize(callback func(width int))"
  imports:
    - os
    - os/signal
    - syscall
    - time
    - golang.org/x/sys/unix
  import_constraints:
    - "Must not import any cmd/ package."
    - "Must not import any other pkg/ package."
```

<!-- section: srd003-format -->
## srd003-format

The package contract of srd003-format, pkg/format: Output Formatting.

```yaml
package_contract:
  exports:
    - name: HumanSizeOpts
      signature: "type HumanSizeOpts struct { Binary bool }"
    - name: HumanSize
      signature: "func HumanSize(bytes int64, opts HumanSizeOpts) string"
    - name: FileTypeColor
      signature: "func FileTypeColor(mode os.FileMode) string"
    - name: Reset
      signature: "func Reset() string"
    - name: ColorEnabled
      signature: "func ColorEnabled(w io.Writer) bool"
    - name: SetColorEnabled
      signature: "func SetColorEnabled(enabled bool)"
    - name: ResetColorEnabled
      signature: "func ResetColorEnabled()"
    - name: PadRight
      signature: "func PadRight(s string, width int) string"
    - name: PadLeft
      signature: "func PadLeft(s string, width int) string"
    - name: Columns
      signature: "func Columns(entries []string, termWidth int) [][]string"
  imports:
    - io
    - os
    - github.com/petar-djukic/go-unix-utils/pkg/sys
  import_constraints:
    - "Must not import any cmd/ package."
depends_on:
  - srd_id: srd002-sys
    symbols_used:
      - IsTerminal
```

<!-- section: srd018-head -->
## srd018-head

The package contract of srd018-head, cmd/head: Print the First Lines or Bytes of Files.

```yaml
package_contract:
  imports:
    - github.com/petar-djukic/go-unix-utils/pkg/sizeparse
    - github.com/petar-djukic/go-unix-utils/pkg/sys
```

<!-- section: srd030-md5sum -->
## srd030-md5sum

The package contract of srd030-md5sum, cmd/md5sum: Compute and Check MD5 Message Digests.

```yaml
package_contract:
  imports:
    - github.com/petar-djukic/go-unix-utils/pkg/hashutil
    - github.com/petar-djukic/go-unix-utils/pkg/sys
```

<!-- section: srd031-sha1sum -->
## srd031-sha1sum

The package contract of srd031-sha1sum, cmd/sha1sum: Compute and Check SHA-1 Message Digests.

```yaml
package_contract:
  imports:
    - github.com/petar-djukic/go-unix-utils/pkg/hashutil
    - github.com/petar-djukic/go-unix-utils/pkg/sys
```

<!-- section: srd032-sha256sum -->
## srd032-sha256sum

The package contract of srd032-sha256sum, cmd/sha256sum: Compute and Check SHA-256 Message Digests.

```yaml
package_contract:
  imports:
    - github.com/petar-djukic/go-unix-utils/pkg/hashutil
    - github.com/petar-djukic/go-unix-utils/pkg/sys
```

<!-- section: srd033-sha512sum -->
## srd033-sha512sum

The package contract of srd033-sha512sum, cmd/sha512sum: Compute and Check SHA-512 Message Digests.

```yaml
package_contract:
  imports:
    - github.com/petar-djukic/go-unix-utils/pkg/hashutil
    - github.com/petar-djukic/go-unix-utils/pkg/sys
```

<!-- section: srd055-tail -->
## srd055-tail

The package contract of srd055-tail, cmd/tail: Print the Last Lines or Bytes of Files.

```yaml
package_contract:
  imports:
    - github.com/petar-djukic/go-unix-utils/pkg/sizeparse
    - github.com/petar-djukic/go-unix-utils/pkg/sys
```

<!-- section: srd067-split -->
## srd067-split

The package contract of srd067-split, cmd/split: Split a File into Pieces.

```yaml
package_contract:
  imports:
    - github.com/petar-djukic/go-unix-utils/pkg/sizeparse
    - github.com/petar-djukic/go-unix-utils/pkg/sys
```

<!-- section: srd072-od -->
## srd072-od

The package contract of srd072-od, cmd/od: Octal and Other Format Dump.

```yaml
package_contract:
  imports:
    - github.com/petar-djukic/go-unix-utils/pkg/sizeparse
    - github.com/petar-djukic/go-unix-utils/pkg/sys
```

<!-- section: srd074-sha224sum -->
## srd074-sha224sum

The package contract of srd074-sha224sum, cmd/sha224sum: Compute and Check SHA-224 Message Digests.

```yaml
package_contract:
  imports:
    - github.com/petar-djukic/go-unix-utils/pkg/hashutil
    - github.com/petar-djukic/go-unix-utils/pkg/sys
```

<!-- section: srd075-sha384sum -->
## srd075-sha384sum

The package contract of srd075-sha384sum, cmd/sha384sum: Compute and Check SHA-384 Message Digests.

```yaml
package_contract:
  imports:
    - github.com/petar-djukic/go-unix-utils/pkg/hashutil
    - github.com/petar-djukic/go-unix-utils/pkg/sys
```

<!-- section: srd076-b2sum -->
## srd076-b2sum

The package contract of srd076-b2sum, cmd/b2sum: Compute and Check BLAKE2 Message Digests.

```yaml
package_contract:
  imports:
    - github.com/petar-djukic/go-unix-utils/pkg/hashutil
    - github.com/petar-djukic/go-unix-utils/pkg/sys
```

<!-- section: srd079-base32 -->
## srd079-base32

The package contract of srd079-base32, cmd/base32: Base32 Encode and Decode.

```yaml
package_contract:
  imports:
    - github.com/petar-djukic/go-unix-utils/pkg/encutil
    - github.com/petar-djukic/go-unix-utils/pkg/sys
```

<!-- section: srd080-base64 -->
## srd080-base64

The package contract of srd080-base64, cmd/base64: Base64 Encode and Decode.

```yaml
package_contract:
  imports:
    - github.com/petar-djukic/go-unix-utils/pkg/encutil
    - github.com/petar-djukic/go-unix-utils/pkg/sys
```

<!-- section: srd081-basenc -->
## srd081-basenc

The package contract of srd081-basenc, cmd/basenc: Encode and Decode with Multiple Alphabets.

```yaml
package_contract:
  imports:
    - github.com/petar-djukic/go-unix-utils/pkg/encutil
    - github.com/petar-djukic/go-unix-utils/pkg/sys
```

<!-- section: srd083-truncate -->
## srd083-truncate

The package contract of srd083-truncate, cmd/truncate: Shrink or Extend File Size.

```yaml
package_contract:
  imports:
    - github.com/petar-djukic/go-unix-utils/pkg/sizeparse
    - github.com/petar-djukic/go-unix-utils/pkg/sys
```

<!-- section: srd086-hashutil -->
## srd086-hashutil

The package contract of srd086-hashutil, pkg/hashutil: Shared Hash Output and Verification Library.

```yaml
package_contract:
  exports:
    - name: HashConfig
      signature: "type HashConfig struct { Algorithm string; NewHash func() hash.Hash; DigestLen int }"
    - name: CheckOptions
      signature: "type CheckOptions struct { Warn bool; Quiet bool; Status bool }"
    - name: FormatGNU
      signature: "func FormatGNU(digest, filename string, binary bool) string"
    - name: FormatBSDTag
      signature: "func FormatBSDTag(algorithm, filename, digest string) string"
    - name: ComputeDigest
      signature: "func ComputeDigest(r io.Reader, cfg HashConfig) (string, error)"
    - name: ParseChecksumLine
      signature: "func ParseChecksumLine(line string, cfg HashConfig) (filename, expectedDigest string, binary bool, err error)"
    - name: VerifyChecksums
      signature: "func VerifyChecksums(checksumFile string, cfg HashConfig, opts CheckOptions, stdout, stderr io.Writer) (bool, error)"
    - name: DigestFiles
      signature: "func DigestFiles(files []string, cfg HashConfig, binary, tag bool, stdout, stderr io.Writer) int"
  imports:
    - hash
    - io
    - os
    - fmt
    - encoding/hex
    - bufio
    - strings
    - regexp
  import_constraints:
    - "Must not import any cmd/ package."
    - "Must not import any other pkg/ package."
```

<!-- section: srd087-sizeparse -->
## srd087-sizeparse

The package contract of srd087-sizeparse, pkg/sizeparse: Size String Parser with Unit Suffixes.

```yaml
package_contract:
  exports:
    - name: ParseOptions
      signature: "type ParseOptions struct { AllowSign bool; DefaultUnit int64 }"
    - name: Parse
      signature: "func Parse(s string) (int64, error)"
    - name: ParseWithOptions
      signature: "func ParseWithOptions(s string, opts ParseOptions) (int64, error)"
  imports:
    - fmt
    - strconv
    - strings
  import_constraints:
    - "Must not import any cmd/ package."
    - "Must not import any other pkg/ package."
```

<!-- section: srd088-encutil -->
## srd088-encutil

The package contract of srd088-encutil, pkg/encutil: Shared Encoding and Decoding Library.

```yaml
package_contract:
  exports:
    - name: EncoderConfig
      signature: "type EncoderConfig struct { Encode func([]byte) string; WrapCol int }"
    - name: DecoderConfig
      signature: "type DecoderConfig struct { Decode func(string) ([]byte, error); IgnoreGarbage bool }"
    - name: Encode
      signature: "func Encode(r io.Reader, w io.Writer, cfg EncoderConfig) error"
    - name: Decode
      signature: "func Decode(r io.Reader, w io.Writer, cfg DecoderConfig) error"
    - name: OpenInput
      signature: "func OpenInput(filename string) (io.ReadCloser, error)"
  imports:
    - io
    - os
    - bufio
    - strings
  import_constraints:
    - "Must not import any cmd/ package."
    - "Must not import any other pkg/ package."
```

<!-- section: srd089-chmod -->
## srd089-chmod

The package contract of srd089-chmod, cmd/chmod: Change File Mode Bits.

```yaml
package_contract:
  imports:
    - github.com/petar-djukic/go-unix-utils/pkg/sys
```

<!-- section: srd090-chgrp -->
## srd090-chgrp

The package contract of srd090-chgrp, cmd/chgrp: Change Group Ownership.

```yaml
package_contract:
  imports:
    - github.com/petar-djukic/go-unix-utils/pkg/sys
```

<!-- section: srd091-chown -->
## srd091-chown

The package contract of srd091-chown, cmd/chown: Change File Owner and Group.

```yaml
package_contract:
  imports:
    - github.com/petar-djukic/go-unix-utils/pkg/sys
```

<!-- section: srd092-mkfifo -->
## srd092-mkfifo

The package contract of srd092-mkfifo, cmd/mkfifo: Make FIFOs (Named Pipes).

```yaml
package_contract:
  imports:
    - github.com/petar-djukic/go-unix-utils/pkg/sys
```

<!-- section: srd093-mknod -->
## srd093-mknod

The package contract of srd093-mknod, cmd/mknod: Make Block or Character Special Files.

```yaml
package_contract:
  imports:
    - github.com/petar-djukic/go-unix-utils/pkg/sys
```

<!-- section: srd094-nice -->
## srd094-nice

The package contract of srd094-nice, cmd/nice: Run a Program with Modified Scheduling Priority.

```yaml
package_contract:
  imports:
    - github.com/petar-djukic/go-unix-utils/pkg/sys
```

<!-- section: srd095-nohup -->
## srd095-nohup

The package contract of srd095-nohup, cmd/nohup: Run a Command Immune to Hangups.

```yaml
package_contract:
  imports:
    - github.com/petar-djukic/go-unix-utils/pkg/sys
```

<!-- section: srd096-users -->
## srd096-users

The package contract of srd096-users, cmd/users: Print Login Names of Currently Logged-In Users.

```yaml
package_contract:
  imports:
    - github.com/petar-djukic/go-unix-utils/pkg/sys
```

<!-- section: srd097-who -->
## srd097-who

The package contract of srd097-who, cmd/who: Show Who Is Logged On.

```yaml
package_contract:
  imports:
    - github.com/petar-djukic/go-unix-utils/pkg/sys
```

<!-- section: srd098-pinky -->
## srd098-pinky

The package contract of srd098-pinky, cmd/pinky: Lightweight Finger Information Lookup.

```yaml
package_contract:
  imports:
    - github.com/petar-djukic/go-unix-utils/pkg/sys
```

<!-- section: srd099-shred -->
## srd099-shred

The package contract of srd099-shred, cmd/shred: Overwrite a File to Hide Its Contents, and Optionally Delete It.

```yaml
package_contract:
  imports:
    - github.com/petar-djukic/go-unix-utils/pkg/sys
    - github.com/petar-djukic/go-unix-utils/pkg/sizeparse
```

<!-- section: srd100-chroot -->
## srd100-chroot

The package contract of srd100-chroot, cmd/chroot: Run a Command with a Different Root Directory.

```yaml
package_contract:
  imports:
    - github.com/petar-djukic/go-unix-utils/pkg/sys
```

<!-- section: srd101-install -->
## srd101-install

The package contract of srd101-install, cmd/install: Copy Files and Set Attributes.

```yaml
package_contract:
  imports:
    - github.com/petar-djukic/go-unix-utils/pkg/sys
```

<!-- section: srd102-tsort -->
## srd102-tsort

The package contract of srd102-tsort, cmd/tsort: Topological Sort.

```yaml
package_contract:
  imports:
    - github.com/petar-djukic/go-unix-utils/pkg/sys
```

<!-- section: srd103-pathchk -->
## srd103-pathchk

The package contract of srd103-pathchk, cmd/pathchk: Check Whether File Names Are Valid or Portable.

```yaml
package_contract:
  imports:
    - github.com/petar-djukic/go-unix-utils/pkg/sys
```

<!-- section: srd104-test -->
## srd104-test

The package contract of srd104-test, cmd/test: Evaluate Conditional Expressions.

```yaml
package_contract:
  imports:
    - github.com/petar-djukic/go-unix-utils/pkg/sys
```

<!-- section: srd105-stty -->
## srd105-stty

The package contract of srd105-stty, cmd/stty: Change and Print Terminal Line Settings.

```yaml
package_contract:
  imports:
    - github.com/petar-djukic/go-unix-utils/pkg/sys
```

<!-- section: srd106-df -->
## srd106-df

The package contract of srd106-df, cmd/df: Report Filesystem Disk Space Usage.

```yaml
package_contract:
  imports:
    - github.com/petar-djukic/go-unix-utils/pkg/format
    - github.com/petar-djukic/go-unix-utils/pkg/sys
```

<!-- section: srd107-dir -->
## srd107-dir

The package contract of srd107-dir, cmd/dir: List Directory Contents.

```yaml
package_contract:
  imports:
    - github.com/petar-djukic/go-unix-utils/pkg/format
    - github.com/petar-djukic/go-unix-utils/pkg/sys
```

<!-- section: srd108-vdir -->
## srd108-vdir

The package contract of srd108-vdir, cmd/vdir: List Directory Contents Verbosely.

```yaml
package_contract:
  imports:
    - github.com/petar-djukic/go-unix-utils/pkg/format
    - github.com/petar-djukic/go-unix-utils/pkg/sys
```

<!-- section: srd109-dircolors -->
## srd109-dircolors

The package contract of srd109-dircolors, cmd/dircolors: Color Setup for ls.

```yaml
package_contract:
  imports:
    - github.com/petar-djukic/go-unix-utils/pkg/sys
```

<!-- section: srd110-pr -->
## srd110-pr

The package contract of srd110-pr, cmd/pr: Paginate or Columnate Files for Printing.

```yaml
package_contract:
  imports:
    - github.com/petar-djukic/go-unix-utils/pkg/sys
```

<!-- section: srd111-ptx -->
## srd111-ptx

The package contract of srd111-ptx, cmd/ptx: Produce a Permuted Index.

```yaml
package_contract:
  imports:
    - github.com/petar-djukic/go-unix-utils/pkg/sys
```

<!-- section: srd112-chronic -->
## srd112-chronic

The package contract of srd112-chronic, cmd/chronic: Run a Command Quietly Unless It Fails.

```yaml
package_contract:
  imports:
    - github.com/petar-djukic/go-unix-utils/pkg/sys
```

<!-- section: srd113-pee -->
## srd113-pee

The package contract of srd113-pee, cmd/pee: Tee Standard Input to Pipes.

```yaml
package_contract:
  imports:
    - github.com/petar-djukic/go-unix-utils/pkg/sys
```

<!-- section: srd114-vidir -->
## srd114-vidir

The package contract of srd114-vidir, cmd/vidir: Edit a Directory in a Text Editor.

```yaml
package_contract:
  imports:
    - github.com/petar-djukic/go-unix-utils/pkg/sys
```

<!-- field: references -->
## References

- docs/SPECIFICATIONS.yaml -- The index of the SRDs these contracts belong to
