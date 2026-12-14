# BAYAN v1.0 — System Architecture

> Read on demand when entering a new layer. Do NOT edit mid-batch.

## 1. Concurrency Topology (Lock-Free 3-Goroutine Model)
- **G1 (`stdin` loop):** Raw `stdin` → child PTY. Intercepts `Ctrl+Y` (logical copy). Preserves Bracketed Paste (`200~`/`201~`) and Kitty Keyboard colon subparameters (`CSI key:shifted:base;mods u`) byte-for-byte.
- **G2 (`stdout` pipeline):** Child PTY (64 KB pooled buffer) → 6-Stage Pipeline → single atomic `Write()` to host `stdout`. Owns the 1-second `DEC 2026` watchdog timer.
- **G3 (lifecycle/resize):** Propagates `ResizePseudoConsole` (Win32) or `SIGWINCH`/`TIOCSWINSZ` (Unix), manages Win32 Job Object (`KILL_ON_JOB_CLOSE`), forwards child exit code.

## 2. Six-Stage Output Pipeline (G2)
1. **Stage 0 — Ingress & Fast-Path (`internal/pipeline`):** 4-byte UTF-8 carryover ring (never splits multi-byte Arabic across reads). Pure ASCII + idle VT state → direct `stdout` write (`0 allocs/op`). Hard **1 MB unfinished-line ceiling** (flush raw on overflow).
2. **Stage 1 — VT500 & Protocol FSM (`pkg/vt`):** Parses `CSI`, `OSC`, `DCS`, `APC`, `ESC`. Tracks `CSI ? 1049 h/l` (Alt-Screen bypass), `CSI ? 2026 h/l` (Sync buffer + 1s timeout), `OSC 133;A/B/C/D` (Prompt vs. Output zone), `OSC 8` hyperlinks, `OSC 11;?` leak guard, and `DCS`/`APC`/`OSC 1337` pass-through.
3. **Stage 2 — A11y & Security Guard (`internal/a11y`, `internal/security`):** Auto-bypass to logical UTF-8 if `--a11y`, `SPI_GETSCREENREADER`, or `Narrator.exe` is active. Scrubs `U+E0000–U+E007F` LLM tag smuggling, closes unbalanced `RLO`/`LRO` at newline, caps Zalgo combining marks (default 4).
4. **Stage 3 — Logical Shaping (`pkg/shaper`):** Converts line to `[]StyledRune` (storing SGR + `OSC 8` per rune). Shapes Arabic/Persian/Urdu/Kurdish (Forms-A/B, `ZWNJ`, `ZWJ`, Lam-Alef, Tashkeel width=0, `U+FDFD` Basmala) on **logical order** before reordering.
5. **Stage 4 — UAX #9 BiDi & Barriers (`pkg/bidi`):** Splits on vertical Reorder Barriers (`│`, `┃`, `║`). Isolates URLs/paths/JSON/flags (`UTS #55`). Runs UAX #9 (`EN` Persian/Urdu vs. `AN` Arabic-Indic, `ALM` vs. `RLM`, N0 brackets ≤63, depth ≤125).
6. **Stage 5 — Atomic Emission & Logical Ring (`internal/pipeline`):** Stores original logical line in bounded ring buffer (`Ctrl+Y` / `OSC 52`). Emits minimal SGR diffs + unified `OSC 8` (`id=` grouped) + visual line in one `Write()`.

## 3. Target Package Map
```text
cmd/bayan/                  CLI router, Win32 UTF-8/longPathAware manifest
pkg/bidi/                   Public zero-dep UAX #9 + UCD 2-stage tables + barriers + UTS #55
pkg/shaper/                 Public zero-dep logical shaper (Forms-A/B, ZWNJ, Tashkeel, width)
pkg/vt/                     Public zero-alloc VT500 FSM (DEC 2026, OSC 133, OSC 8, 1049)
internal/pipeline/          6-stage engine, StyledRune, sync.Pool, logical ring, PGO benches
internal/pty/               Backend interface, ConPTY (Windows), creack/pty (Unix), BAYAN_ACTIVE
internal/a11y/              SPI_GETSCREENREADER + Narrator.exe + NO_COLOR / HighContrast
internal/security/          U+E0000 scrubber, RLO/LRO guard, Zalgo cap
internal/doctor/            10-point diagnostics (--json, --lang=ar|en, DECRPM probe)
internal/shell/             `bayan init pwsh|bash|zsh` generators
testdata/                   ucd/ (BidiTest.txt, BidiCharacterTest.txt), torture_100.json, golden_vt/
```
