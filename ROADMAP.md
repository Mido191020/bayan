# Bayan Roadmap

## v1.0 (Current)
- Pure-stdlib Go 1.24 UAX #9 BiDi engine (`pkg/bidi`), Arabic Presentation Forms-B shaper (`pkg/shaper`), and VT500/OSC parser (`pkg/vt`).
- Zero-dependency ConPTY / POSIX PTY wrapper (`bayan run`) with alt-screen & sync-output pass-through.
- 10-point `bayan doctor` diagnostics + `--fix` for Windows Terminal font/profile configuration.
- Interactive TUI reader (`bayan tui`) and `bayan record` / `bayan init pwsh`.

## v1.1 (Next)
- Enhanced Persian, Urdu, and Hebrew contextual shaping & UCD conformance coverage.
- Dedicated golden test vectors for Persian/Farsi (`پ`, `چ`, `ژ`, `گ`, `ک`, `ی`) and `docs/i18n/fa/` quickstart.
- Expanded `bayan doctor` font/cmap diagnostics for `.ttc` collections and Linux/macOS terminal profiles.
- Additional shell integrations (`zsh`, `bash`, `fish`) alongside `pwsh`.

## v1.2 (Future)
- Optional PGO (Profile-Guided Optimization) release builds for high-throughput PTY streams.
- Broader terminal emulator verification matrix and automated visual regression harness.
