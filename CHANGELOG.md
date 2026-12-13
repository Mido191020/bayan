# Changelog

All notable changes to **`bayan`** will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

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

[Unreleased]: https://github.com/Mido191020/bayan/compare/v0.3.1...HEAD
[0.3.1]: https://github.com/Mido191020/bayan/releases/tag/v0.3.1
[0.3.0]: https://github.com/Mido191020/bayan/releases/tag/v0.3.0
