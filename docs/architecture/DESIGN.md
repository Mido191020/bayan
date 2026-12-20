# BAYAN v1.0 — Core Design & Go Contracts

> Read only the section relevant to your active task. Do NOT edit mid-batch.

## 1. Attribute-Preserving Rune (`internal/pipeline/styled_rune.go`)
```go
package pipeline

type StyledRune struct {
	Rune      rune   // Logical (pre-shape) -> visual (post-shape/reorder)
	StyleID   uint16 // Index into per-line SGR style table
	LinkID    uint16 // Index into per-line OSC 8 link table (URI + shared id=)
	LogIndex  uint32 // Original logical rune offset
	CellWidth uint8  // 0=combining, 1=normal, 2+=wide
}
```
**Canonical Rule:** `fzf` highlights `ب` and `ن` inside `بيان` with SGR. Shape `بيان` as one logical word first → `ﺑﻴﺎﻥ`, keeping `StyleID` per glyph, then reorder → `ﻥﺎﻴﺑ` with SGR emitted only where `StyleID` changes.

## 2. Public BiDi & Shaper Contracts (`pkg/bidi`, `pkg/shaper`)
```go
// pkg/bidi
type Direction uint8
const (
	DirAuto Direction = iota
	DirLTR
	DirRTL
)
type Options struct {
	BaseDir     Direction
	IsolateTech bool // UTS #55 URLs, paths (C:\projects\app), JSON keys, CLI flags
	UseBarriers bool // Split on │ ┃ ║ vertical dividers before reordering
}
// ReorderIndices returns visual->logical index mapping (len == len(runes)).
func ReorderIndices(runes []rune, opts Options) []int

// pkg/shaper
type ShapedGlyph struct {
	Rune      rune
	LogIndex  int   // Maps back to input StyledRune (Lam-Alef maps to Lam's index)
	CellWidth uint8 // 0 for tashkeel/combining, 1 for standard
}
func ShapeLogical(runes []rune) []ShapedGlyph
```
**Lookup Tables:** Generated via `//go:generate` from UCD (`UnicodeData.txt`, `ArabicShaping.txt`, `BidiBrackets.txt`, `BidiMirroring.txt`) into 2-stage flat uint8/uint16 arrays (never `map[rune]`).
**Hard Limits:** UAX #9 `max_depth = 125`, Rule `N0` paired bracket stack `<= 63`.

## 3. VT Protocol State (`pkg/vt/protocols.go`)
```go
package vt

import "time"

type Zone uint8
const (
	ZoneUnknown Zone = iota
	ZonePrompt       // OSC 133;A -> 133;C (conservative, protect live editing)
	ZoneOutput       // OSC 133;C -> 133;D (full BiDi + logical ring)
)

type State struct {
	AltScreen     bool      // CSI ? 1049 h / 47 h -> bypass shaping
	SyncActive    bool      // CSI ? 2026 h -> buffer until 2026 l or SyncDeadline
	SyncDeadline  time.Time // Mandatory 1-second safety timeout
	Zone          Zone
	ActiveSGR     string
	ActiveLinkURI string
	ActiveLinkID  string    // Auto-assign id=bN when OSC 8 omits id= so split RTL links stay unified
	Passthrough   bool      // Inside DCS (Sixel), APC (Kitty Gfx), OSC 1337
}
```

## 4. Cross-Platform PTY Backend (`internal/pty/backend.go`)
```go
package pty

import (
	"context"
	"io"
)

const ActiveEnvSentinel = "BAYAN_ACTIVE"

type Config struct {
	Command string
	Args    []string
	Env     []string
	Cols    uint16
	Rows    uint16
}

type Backend interface {
	io.ReadWriteCloser
	Resize(cols, rows uint16) error
	Wait(ctx context.Context) (exitCode int, err error)
}
```
- **Windows:** `STARTF_USESTDHANDLES` + `runtime.Pinner` for `PROC_THREAD_ATTRIBUTE_PSEUDOCONSOLE`, 64 KB pipes, Win32 Job Object. Side-by-side `OpenConsole.exe` matches kernel arch; `conpty.dll` matches app arch.
- **Sentinel:** If `os.Getenv("BAYAN_ACTIVE") == "1"`, skip PTY wrapping and `exec` child directly (prevents Windows+WSL2 double-shaping).

## 5. Accessibility & Security (`internal/a11y`, `internal/security`)
```go
// internal/a11y
type Status struct {
	ScreenReaderActive bool
	Source             string // "SPI_GETSCREENREADER", "Narrator.exe", "env:BAYAN_A11Y", "flag:--a11y"
	HighContrast       bool
	NoColor            bool
}
func Detect(flagA11y bool) Status // MUST check SPI_GETSCREENREADER (0x0046) AND Narrator.exe!

// internal/security
type SanitizeResult struct {
	Runes          []rune
	StrippedTags   int  // U+E0000-U+E007F count
	ClosedOverride bool // Unbalanced RLO/LRO terminated at EOL
	CappedMarks    int  // Combining marks dropped beyond Zalgo cap (default 4)
}
func SanitizeLine(runes []rune, maxCombining int) SanitizeResult
```
