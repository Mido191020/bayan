# Contributing to `bayan`

Thank you for your interest in contributing to **`bayan`**! Contributions of all kinds—Arabic/Persian shaping edge cases, BiDi reordering tests, ConPTY improvements, POSIX PTY support, bug reports, and documentation fixes—are welcome.

## Prerequisites

- **Go 1.24+** (`CGO_ENABLED=0`; zero external Go dependencies)
- **Windows 10/11** with Windows Terminal & PowerShell (required to run live `ConPTY` tests in `internal/pty`; all `internal/bidi` and `internal/agy` tests run cross-platform on Linux, macOS, and Windows)
- **Python 3** (optional, used by `TestConPTYArabicAndColoredPillEndToEnd` on Windows to emit test ANSI output inside ConPTY)

## Local Development Setup

```powershell
git clone https://github.com/Mido191020/bayan.git
Set-Location bayan
$env:CGO_ENABLED = "0"
go build -o bayan.exe .\cmd\bayan
```

On Linux/macOS:

```bash
git clone https://github.com/Mido191020/bayan.git
cd bayan
CGO_ENABLED=0 go build -o bayan ./cmd/bayan
```

## Running Tests & Checks

Before submitting a pull request, ensure formatting, static analysis, and all tests pass:

```powershell
$env:CGO_ENABLED = "0"
gofmt -l .
go vet ./...
go test -v -count=1 ./...
```

You can also visually verify mixed Arabic/LTR terminal rendering with:

```powershell
.\bayan.exe demo
```

## Code Style & Architecture Guidelines

- **Zero external dependencies:** `bayan` is intentionally pure-Go standard library (`go.mod` has no third-party dependencies) so it compiles as a fast, single static binary (`CGO_ENABLED=0`). Please open an issue before proposing any external dependency.
- **Formatting:** All Go files must be formatted with `gofmt`.
- **Cross-platform builds:** Keep Windows-specific Win32 calls isolated in `*_windows.go` files with matching `//go:build !windows` fallbacks in `*_other.go`.
- **Test edge cases:** When fixing an Arabic shaping, Lam-Alef ligature, Harakat, ANSI escape sequence, or mixed LTR/RTL token bug, add a focused regression test in `internal/bidi/bidi_test.go` or `internal/bidi/ansi_stream_test.go`.

## Opening Issues

- Use the [Bug Report](.github/ISSUE_TEMPLATE/bug_report.md) template for rendering, shaping, or ConPTY bugs—include your OS, terminal emulator, font, and the exact raw input string.
- Use the [Feature Request](.github/ISSUE_TEMPLATE/feature_request.md) template for new capabilities or shell integrations.

## Submitting a Pull Request

1. Fork the repository and create a feature branch from `main` (e.g., `fix/lam-alef-harakat` or `feat/posix-pty`).
2. Keep commits focused and descriptive.
3. Add or update unit tests covering your changes.
4. Update `CHANGELOG.md` under `[Unreleased]` for user-visible changes.
5. Open a pull request using the PR template and ensure CI checks pass.
