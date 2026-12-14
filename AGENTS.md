# Repository Guidelines for AI Agents (`AGENTS.md`)

**`bayan`** (بيان) is a pure-Go (`CGO_ENABLED=0`), zero-external-dependency terminal toolkit that fixes Arabic Right-to-Left (RTL) shaping and BiDi rendering in place inside Windows Terminal and PowerShell via Win32 `ConPTY` (`CreatePseudoConsole`), a live split-pane TUI, and pipeline filters.

## Project Layout

```text
cmd/bayan/
  main.go, doctor.go         CLI entrypoint & subcommands (agy, run, watch, last, render, demo, init, doctor)
  main_test.go               CLI flag & subcommand end-to-end tests
internal/bidi/
  shaper.go, bidi.go, uax9.go  Arabic/Persian/Urdu shaper, tech-token protector, UAX #9 conformance module
  line.go, terminal.go       Markdown tokenizer/renderer, logical line wrapper, VisibleWidth
  ansi_stream.go, stream_filter.go, structure.go  3-mode VT500 StreamFilter & E3 structured output isolation
internal/pty/
  conpty_windows.go, job_windows*.go  Win32 ConPTY + Job Object wrapper & layout-independent Ctrl+Y
  conpty_other.go            POSIX exec passthrough stub (!windows)
internal/termcap/
  detect.go                  Passive terminal capability & --bidi-mode / --accessible resolver
internal/sanitize/
  clipboard.go               Layer-0 clipboard sanitizer & Presentation Forms reverse-normalizer
internal/doctor/
  doctor.go, font.go         Pure-Go OpenType font parser & Windows Terminal diagnostics
internal/term/
  console*.go, osc52.go      Console VT mode, Ctrl+Y key event, CF_UNICODETEXT & OSC 52 clipboard
internal/tui/
  app.go                     Alternate-screen split-pane TUI viewer & session switcher
internal/agy/
  discovery.go, transcript.go, types.go  Read-only conversation discovery & JSONL parser
test/vtharness/
  go.mod, grid_oracle_test.go  Isolated 2D VT cell-grid oracle (zero deps in root go.mod)
docs/
  demo-before-after.svg     Before/after Windows Terminal comparison visual
```

## Core Engineering Invariants

1. **Zero external dependencies (`CGO_ENABLED=0`):** `go.mod` must remain pure Go standard library. Never introduce CGO or third-party dependencies without explicit maintainer approval.
2. **Cross-platform builds:** Keep Win32 syscalls isolated in `*_windows.go` files with matching `//go:build !windows` implementations in `*_other.go`. All 6 targets (`windows`/`linux`/`darwin` × `amd64`/`arm64`) must compile with `CGO_ENABLED=0`.
3. **Preserve ANSI & OSC 8 sequences:** `TransformANSILine`, `StreamFilter`, and `VisibleWidth` must keep ANSI SGR colors, `ConPTY` `\x1b[<N>C` cursor advances, and BEL/ST-terminated OSC 8 hyperlinks intact without miscounting visible width.
4. **Isolate technical LTR tokens:** Windows/Unix paths, URLs, ISO dates, decimals, CLI flags, inline code, and SQL expressions must stay strictly LTR inside RTL prose, and `bayan | bayan` must remain idempotent for Arabic/Persian/Urdu Presentation Forms (`IsAlreadyTerminalShaped`).
5. **Lossless logical clipboard & read-only transcripts:** `Ctrl+Y`, `c`, `1`–`9`, and `bayan last --copy` must copy untouched logical Unicode (never visual Presentation Forms). `internal/agy` must remain strictly read-only and reject invalid conversation IDs (`IsValidConversationID`).
6. **Branch discipline (`feat/v1.0`):** All v1.0 development, docs, and commits MUST happen on branch `feat/v1.0` (never commit directly to `main`).

## Build, Format, Vet & Test Commands

```powershell
$env:CGO_ENABLED = "0"
gofmt -l .
go vet ./...
go test -v -count=1 ./...
go test -fuzz=FuzzTransformANSILine -fuzztime=10s ./internal/bidi
go build -ldflags="-s -w" -o bayan.exe .\cmd\bayan
```
