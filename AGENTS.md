# Repository Guidelines for AI Agents (`AGENTS.md`)

**`bayan`** (بيان) is a pure-Go (`CGO_ENABLED=0`), zero-external-dependency terminal toolkit that fixes Arabic Right-to-Left (RTL) shaping and BiDi rendering in place inside Windows Terminal and PowerShell via Win32 `ConPTY` (`CreatePseudoConsole`), a live split-pane TUI, and pipeline filters.

## Project Layout

```text
cmd/bayan/
  main.go                   CLI entrypoint & subcommand routing (agy, run, watch, last, render, demo, init)
  main_test.go              CLI flag & subcommand end-to-end tests
internal/bidi/
  shaper.go                 Pure-Go contextual Arabic/Persian shaper & 1-cell Lam-Alef ligatures
  bidi.go                   Direction classification (ClassifyDirection) & technical LTR token patterns
  line.go                   Inline Markdown tokenizer, logical line wrapper, UAX #9 BiDi reorderer, VisibleWidth
  terminal.go               Terminal Markdown renderer (headings, lists, tables, code boxes, blockquotes)
  ansi_stream.go            Streaming VT/ANSI line-buffered transformer (StreamFilter, TransformANSILine)
internal/pty/
  conpty_windows.go         Win32 ConPTY (CreatePseudoConsole) wrapper, resize watcher, Ctrl+Y handler
  conpty_other.go           POSIX fallback (!windows)
internal/term/
  console.go                Cross-platform keyboard/event types & pipe detection
  console_windows.go        Windows console UTF-8/VT mode, TerminalSize, CF_UNICODETEXT clipboard, input reader
  console_other.go          POSIX terminal stub & OSC 52 clipboard fallback (!windows)
internal/tui/
  app.go                    Alternate-screen split-pane TUI viewer & session switcher
internal/agy/
  discovery.go              Read-only conversation discovery & path-traversal validation
  transcript.go             JSONL transcript parser, <USER_REQUEST> extractor, fenced code block extractor
  types.go                  Data models for sessions, turns, code blocks, and tool summaries
docs/
  demo-before-after.svg     Before/after Windows Terminal comparison visual
```

## Core Engineering Invariants

1. **Zero external dependencies (`CGO_ENABLED=0`):** `go.mod` must remain pure Go standard library. Never introduce CGO or third-party dependencies without explicit maintainer approval.
2. **Cross-platform builds:** Keep Win32 syscalls isolated in `*_windows.go` files with matching `//go:build !windows` implementations in `*_other.go`. All 6 targets (`windows`/`linux`/`darwin` × `amd64`/`arm64`) must compile with `CGO_ENABLED=0`.
3. **Preserve ANSI & OSC 8 sequences:** `TransformANSILine`, `StreamFilter`, and `VisibleWidth` must keep ANSI SGR colors, `ConPTY` `\x1b[<N>C` cursor advances, and BEL/ST-terminated OSC 8 hyperlinks intact without miscounting visible width.
4. **Isolate technical LTR tokens:** Windows/Unix paths, URLs, ISO dates, decimals, CLI flags, inline code, and SQL expressions must stay strictly LTR inside RTL prose, and `bayan | bayan` must remain idempotent (`IsAlreadyTerminalShaped`).
5. **Lossless logical clipboard & read-only transcripts:** `Ctrl+Y`, `c`, `1`–`9`, and `bayan last --copy` must copy untouched logical Unicode (never visual Presentation Forms). `internal/agy` must remain strictly read-only and reject invalid conversation IDs (`IsValidConversationID`).

## Build, Format, Vet & Test Commands

```powershell
$env:CGO_ENABLED = "0"
gofmt -l .
go vet ./...
go test -v -count=1 ./...
go test -fuzz=FuzzTransformANSILine -fuzztime=10s ./internal/bidi
go build -ldflags="-s -w" -o bayan.exe .\cmd\bayan
```
