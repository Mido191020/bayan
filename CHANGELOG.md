# Changelog

All notable changes to **`bayan`** will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Fixed
- Linked the AI contribution policy from the pull request template using the full repository URL.

## [0.4.2] - 2026-12-15

### Added
- `bayan doctor --fix` safe JSONC font repair for Windows Terminal and VS Code with `[y/N]` confirmation and `.bayan.bak` backups.
- Embedded Windows application manifest (`.syso`), 10-point `bayan doctor` diagnostics, `--a11y` flag registration, and OSS governance files (`AI_POLICY.md`, Dependabot).
- Real terminal screenshots (`docs/assets/before-after.png`, `docs/assets/showcase.png`).

### Fixed
- Hardened VT500/OSC 52/C1/UTF-8 stream parsing, ConPTY shutdown races, DLL loader hardening, and piped multi-line preservation (`BAYAN_ACTIVE=1`).
- Multi-row wrapped table cells, narrow table clamping, and nested OSC fragment isolation.
- Upgraded `goreleaser/goreleaser-action`.

## [0.4.1] - 2026-12-14

### Changed
- Decomposed `StreamFilter`, VT parser, and sync probe into modular files with expanded BiDi/PTY/term parity tests and `docs/VERIFICATION_MATRIX.md`.

### Fixed
- Blocked ESC-aborted and ASCII-line OSC 52 clipboard bypasses.
- Added Mintty native-BiDi bypass, 3-path/fallback font detection in `bayan doctor`, and `install.ps1` hardening.

## [0.4.0] - 2026-12-13

### Added
- **Option E Hardening (`M1`):**
  - Win32 Job Object lifecycle management (`JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE`, `CREATE_SUSPENDED`, compile-time `144 B` / `112 B` `unsafe.Sizeof` assertions), `ReleasePseudoConsole` feature detection, and deadlock-free `ClosePseudoConsole` teardown in `internal/pty/`.
  - 3-mode Paul Williams VT500 `StreamFilter` (`ModeAppendProse`, `ModeInlineRedrawBypass`, `ModeAltScreenBypass`) with `?1049h`/`?1047h`/`?47h` alt-screen bypass, `?2026h` speculative inline-redraw probe (`4 KiB`/`150ms`), `25ms` bare-CR guard, non-blocking `DSR`/`CPR`/`DA1`/`DA2` passthrough, `ST`-terminated OSC 8 (`vtOSCEscape`), SWAR `0`-alloc ASCII fast path, `64 KiB` line DoS cap, and binary stream circuit breaker.
  - Passive `internal/termcap` detection with `--bidi-mode=auto|force|off`, `BAYAN_BIDI_MODE`, `--accessible`, and `BAYAN_ACCESSIBLE=1`.
- **BiDi, Persian/Urdu/Hebrew & Structured Output (`M2`):**
  - Token-level BiDi reordering & bracket mirroring in `line.go` / `ansi_stream.go`, plus a standalone Unicode UAX #9 conformance module (`internal/bidi/uax9.go`: `P2`–`I2`, `L1`–`L4`, `BD16` 63-bracket stack, `125`-depth isolate stack).
  - Persian/Urdu Forms-A (`ٹ ڈ ڑ ں ہ ھ`), `ZWNJ`/`ZWJ` joining & compat-visual stripping, `لَا` transparent Harakat ligation, Hebrew pure BiDi (zero shaping), logical wrap-before-reorder (`EXP-009`), and raw ANSI preservation in `RenderTerminalMarkdown` (`EXP-011`).
  - `TransformStructuredLine` (`internal/bidi/structure.go`) for box/Markdown tables with `Lam-Alef` deficit padding, `git diff` gutter pinning, tree prefix pinning, and progress-bar `LRI`/`PDI` isolation.
- **Bulletproof Input & Lossless Clipboard (`M3`):**
  - Layout-independent `Ctrl+Y` detection (`Vk=0x59`, `!AltGr`) for Win32 `ReadConsoleInputW`, `win32-input-mode`, Kitty `CSI u` (`base-layout-key=121`), and `0x19` fallback.
  - Leak-free Win32 `CF_UNICODETEXT` clipboard (`runtime.LockOSThread`, 20-retry backoff, strict `HGLOBAL` ownership), plain `OSC 52` (`74,994 B` cap, opt-in `BAYAN_TMUX_PASSTHROUGH=1`), and Layer-0 `sanitize.ForClipboard` (`internal/sanitize/`) with Presentation Forms-A/B reverse-normalization.
- **Diagnostics, 2D VT Oracle & Fuzz CI (`M4`):**
  - `bayan doctor` (`internal/doctor/`) with pure-Go OpenType `cmap`/`post`/`hmtx`/`name` font parser, Windows Terminal `settings.json` checks, codepage/ConPTY checks, and `[A]`/`[B]` visual calibration.
  - Isolated nested `test/vtharness/` 2D VT cell-grid golden oracle (`charmbracelet/x/vt`) and expanded fuzz smoke tests in `.github/workflows/ci.yml`.
- **100-Case Real-World Corpus, 1,000-Case Stress Harness & Live ConPTY Batch Tests (`M7`):**
  - Added `internal/bidi/testdata/adversarial_100.json` + `internal/bidi/adversarial_100_test.go` (`T001`–`T100` across 10 categories) verifying `RenderTerminalMarkdown`, `StreamFilter` (1-byte chunking), `TransformANSILine` idempotence, and `sanitize.ForClipboard`.
  - Added deterministic seeded (`20261213`) 1,000-case stress harness (`internal/bidi/stress_1000_test.go`) and live Windows ConPTY `pwsh` batch stress tests (`internal/pty/stress_conpty_windows_test.go`).

### Fixed
- **CLI & Markdown Structured Rendering (`M6` / `M7`):**
  - Validated `--bidi-mode`, `--width`, `-n`, and `--conversation` before reading `os.Stdin` or loading files/sessions across all subcommands (`render`, `last`, `watch`, `run`, `agy`), failing fast with exit code `2`.
  - Wired `TransformStructuredLine` into `RenderTerminalMarkdown` (`internal/bidi/terminal.go`) so `git diff` hunks, tree views (`├──`/`└──`), and progress bars (`███░░░ 45%`, `[=====> ]`) stay line-preserved and LTR-pinned.
  - Fixed longest-match technical token locking (`SELECT COUNT(*) FROM users;`), percentage token locking (`75%`), and quoted RTL direction classification inside LTR sentences (`Error: "..." at 42`) in `internal/bidi/bidi.go`.
  - Blocked oversized OSC 52 clipboard bypasses (`internal/bidi`) and adjusted `-race` DoS budget (`internal/bidi`).

## [0.3.1] - 2026-12-13

### Added
- Community and governance documentation (`CONTRIBUTING.md`, `CHANGELOG.md`, `SECURITY.md`, `CODE_OF_CONDUCT.md`, GitHub issue and PR templates).
- Before/after Windows Terminal SVG demo (`docs/demo-before-after.svg`).
- GitHub Actions CI workflow (`.github/workflows/ci.yml`) running `gofmt`, `go vet`, tests, and cross-platform builds on Windows, Linux, and macOS.
- Automated cross-platform release workflow (`.github/workflows/release.yml`) gated on Windows ConPTY tests with SHA256 checksums for version tags (`v*.*.*`).

### Changed
- Polished `README.md` with badges, installation options, architecture overview, and roadmap.
- Replaced personal local example paths in demo/tests with generic paths and formatted all Go source files with `gofmt`.

### Fixed
- `VisibleWidth` now skips ANSI OSC sequences (including BEL- and ST-terminated OSC 8 hyperlinks), fixing right-alignment on Arabic lines containing clickable links.
- `stripCtrlY` now strips Windows Terminal win32-input-mode Ctrl+Y sequences without dropping adjacent keystrokes bundled in the same read buffer.
- Eliminated a concurrent `stdout` write race during `Ctrl+Y` clipboard title updates via mutex-protected `StreamFilter.WriteRaw`, and added buffer compaction in `StreamFilter.Write`.
- Added defensive guards for `attrSize == 0` in `ConPTY` process creation and `max <= 0` in `truncateRunes`.

## [0.3.0] - 2026-11-25

### Added
- Single-window Win32 `ConPTY` (`CreatePseudoConsole`) in-place wrapper (`bayan agy` and `bayan run <cmd>`) in `internal/pty`.
- Real-time VT/ANSI line-buffered stream transformer (`StreamFilter` in `internal/bidi/ansi_stream.go`) preserving ANSI colors, `ConPTY` `\x1b[<N>C` cursor movement, OSC 8 hyperlinks, and raw interactive `> ` prompts.
- `Ctrl+Y` hotkey inside `bayan agy` / `bayan run` to copy the latest assistant Markdown turn in pure logical Unicode to the Windows Clipboard.
- End-to-end Windows ConPTY test (`TestConPTYArabicAndColoredPillEndToEnd`) and byte-by-byte ANSI streaming tests.

## [0.2.0] - 2026-11-25

### Added
- Pure-Go contextual Arabic shaper (`internal/bidi/shaper.go`) with Isolated/Initial/Medial/Final forms, 1-cell Lam-Alef ligatures, and zero-width Harakat/Shadda preservation.
- Technical token isolation and UAX #9 BiDi line reordering (`internal/bidi/line.go`, `internal/bidi/terminal.go`) with paired bracket mirroring and double-pipe idempotence.
- Flicker-free alternate-screen split-pane TUI (`bayan` / `bayan watch`) with session switcher, live auto-follow, `RAW`/`BiDi` toggle, and lossless clipboard copy (`c`, `1`–`9`).
- PowerShell CLI commands: `bayan last`, `bayan render`, `bayan demo`, `bayan init pwsh`, and stdin pipeline filtering.

### Removed
- Local browser/HTTP web companion (`internal/server`) in favor of a 100% pure-terminal workflow.

## [0.1.0] - 2026-11-25

### Added
- Initial release of `bayan` with AGY transcript discovery, JSONL parsing, path-traversal validation, and initial BiDi direction classification.

[Unreleased]: https://github.com/Mido191020/bayan/compare/v0.4.2...HEAD
[0.4.2]: https://github.com/Mido191020/bayan/releases/tag/v0.4.2
[0.4.1]: https://github.com/Mido191020/bayan/releases/tag/v0.4.1
[0.4.0]: https://github.com/Mido191020/bayan/releases/tag/v0.4.0
[0.3.1]: https://github.com/Mido191020/bayan/releases/tag/v0.3.1
[0.3.0]: https://github.com/Mido191020/bayan/releases/tag/v0.3.0
