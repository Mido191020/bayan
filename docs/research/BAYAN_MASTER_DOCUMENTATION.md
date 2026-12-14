# `bayan` (`v0.4.0`) Master Technical Documentation

**Single Source of Truth — Architecture, Impossibility Proofs, Win32/ConPTY/VT500 Internals, UAX #9/Shaping, Adversarial QA (`B1`–`B20`), Verification & Release Runbook**

- **Target Repository:** `C:\dev\bayan` (`github.com/Mido191020/bayan`)
- **Target Release:** `v0.4.0`
- **Primary Platform:** Windows 10/11 + Windows Terminal (`AtlasEngine`) + Win32 ConPTY (`CreatePseudoConsole`), with secondary Linux/macOS static/pipe support
- **Toolchain & Dependency Constraint:** Pure Go `1.24` standard library (`go.mod` -> `go 1.24`, `CGO_ENABLED=0`, zero external dependencies in root `go.mod`; `test/vtharness/go.mod` is an isolated nested module)
- **Repository Head Observed During Audit:** `feat/option-e-hardening` @ `5f20344` (M7), stacked directly on `387e590` (M6)

---

## Section 1: Executive Summary & First-Principles Architecture (ADR-001)

### 1.1 Project Evolution: Why `v0.3.0`/`v0.3.1` Blind Patching Failed
Through `v0.3.1` (`e6f3cc5`, `4d3f081`), `bayan` operated as a single-mode PTY/stdout stream patcher: it buffered text, shaped Arabic into Presentation Forms, and reordered tokens before writing bytes to the host terminal. Empirical auditing across 14 deterministic Windows ConPTY experiments (`EXP-001`–`EXP-014` on `research/terminal-rtl-root-cause` @ `539b3da`) and 27 external R&D specifications (`C:\dev\_research\gemini_web_rtl_dossier\M1`–`M7` and `C:\dev\_research\bayan_rtl_master_corpus\` `W1`–`W6`, `D1`–`D5`, `E1`–`E5`) proved that a VT100-lineage terminal is **not** a 1D text renderer—it is a **split-ownership 2D distributed state machine** shared across the child process, ConPTY (`VtIo`), and the terminal emulator (`AtlasEngine`).

Blind stream patching in `v0.3.1` failed along five structural fault lines:
1. **Alternate-Screen Corruption (`EXP-012`):** `StreamFilter` transformed lines even after `\x1b[?1049h`, corrupting 2D cursor-addressed TUIs (`vim`, `less`, `OpenCode`, `Claude Code /tui fullscreen`).
2. **Inline-Redraw Scrollback Erasure (`E1`, `E2`):** AI CLIs on the main buffer (`Claude Code` Classic, `Codex CLI`, `Gemini CLI`, `Aider`) emit `CSI ?2026h` + `CSI <N> A` (`CUU`) + `CSI 0 J` (`ED`). `Lam-Alef` (`2 -> 1`) cell shrinkage or injected line wraps (`EXP-009`) causes `CUU` to overshoot into committed scrollback and delete history.
3. **ConPTY Fast-Close Orphan Leaks & `DSR` Deadlocks (`M1`, `W2`):** Closing `ClosePseudoConsole` within ~30 ms of `CreateProcessW` stranded `conhost.exe`/child trees (`microsoft/terminal#21045`), while line-buffering `\x1b[6n` (`DSR`/`CPR`) deadlocked startup (`microsoft/terminal#19621`).
4. **Silent Host-Terminal Double-Reversal (`EXP-014`):** Running `bayan` inside native-BiDi terminals (`GNOME Terminal` VTE >= 0.58, `Konsole`, `tmux`) caused double reordering without passive capability gating (`termcap`).
5. **Clipboard & Font Blindness (`D1`, `E4`):** Emitting Presentation Forms-B (`U+FE70–U+FEFF`) without inspecting font `cmap` coverage triggered DirectWrite fallback color bleed in `Cascadia Mono` (`microsoft/cascadia-code#717`, `microsoft/terminal#20890`), and mouse-dragging terminal cells copied reversed Presentation Forms.

### 1.2 Hard Engineering Constraints
- **Pure Go 1.24 Stdlib (`CGO_ENABLED=0`):** Root `C:\dev\bayan\go.mod` contains strictly `module github.com/Mido191020/bayan` and `go 1.24` with **zero** `require` blocks.
- **Why `test/vtharness` Is Isolated:** `C:\dev\bayan\test\vtharness\go.mod` is a nested Go module (`go 1.24.2`, `replace github.com/Mido191020/bayan => ../..`) that imports `github.com/charmbracelet/x/vt v0.1.2` solely for headless 2D cell-grid oracle testing (`grid_oracle_test.go`), keeping root `go.mod` dependency-free (`D5_formal_terminal_test_harnesses_and_verification.md`).

### 1.3 Formal Architecture Decision Record (ADR-001)
Source: `research/terminal-rtl-root-cause:_research/arabic_terminal_rd/08_architecture_options_and_adr.md`.

| Option | Architecture | Score (/40) | Rejection / Selection Rationale |
| :--- | :--- | :---: | :--- |
| **Option A** | Hardened Stream Filter (pre-v0.4 status quo) | 22 | Fails on `?1049h` TUIs, inline redraws, and double-reversal. |
| **Option B** | Shadow Grid (Virtual 2D VT Emulator) | 16 | Provably impossible without font-width agreement (Proof 2); pane bleed and async ConPTY desync. |
| **Option C** | Owned Static/Transcript Renderer Only | 36 | Cleanest correctness, but abandons live `bayan run` / `bayan agy` ConPTY wrapping. |
| **Option D** | Terminal Emulator / Windows Terminal Fork | 28 | Requires C++/DirectWrite (`CGO_ENABLED=0` violation) and continuous rebasing against `microsoft/terminal`. |
| **Option E** | **Explicit Split-Guarantee Hybrid (ADOPTED)** | **34** | **Best practical architecture:** Splits owned static/transcript rendering from fail-safe, capability-aware ConPTY passthrough. |

**Contract of Option E:**
1. **Mode 1 — Owned High-Correctness Renderer (`bayan render`, `bayan last`, `bayan watch`, stdin pipe):** Owns full logical-first wrapping (`EXP-009`), Arabic/Persian/Urdu contextual shaping + `Lam-Alef` + `ZWNJ` continuity, Hebrew/Arabic BiDi reordering, ANSI SGR/`OSC 8` preservation (`EXP-011`), `TransformStructuredLine` isolation (tables, `git diff`, trees, progress bars), and lossless logical clipboard export (`c`, `1`–`9`, `--copy`, `Ctrl+Y`, `OSC 52`).
2. **Mode 2 — Fail-Safe, Capability-Aware ConPTY Wrapper (`bayan run`, `bayan agy`):** Runs a 3-mode VT500 `StreamFilter` (`ModeAppendProse`, `ModeInlineRedrawBypass`, `ModeAltScreenBypass`) with automatic `?1049h`/`?1047h`/`?47h` bypass, speculative `?2026h` probe (`4 KiB` / `150 ms`), `25 ms` bare-CR guard, Win32 Job Objects (`JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE`), immediate `DSR`/`CPR` (`\x1b[6n`) passthrough, and passive `--bidi-mode=auto|force|off` + `--accessible`.

---

## Section 2: Hard Technical Boundaries & Mathematical Impossibility Proofs

### 2.1 Complete Ownership Boundary Matrix
Sources: `M1_windows_terminal_conpty_and_powershell.md` §6, `M2_terminal_emulators_and_standards_postmortem.md`, `08_architecture_options_and_adr.md`.

| Capability / Problem | Owner in `bayan v0.4.0` Ecosystem | `bayan v0.4.0` Action |
| :--- | :--- | :--- |
| Static Markdown, logs, AI transcripts (`render`/`last`/`watch`) | **`bayan` (Mode 1)** | **Solved:** Logical wrap -> Shape -> Reorder + E3 isolation + lossless clipboard. |
| Main-buffer append-only CLI prose (`bayan run`, `Aider`, `Codex` history) | **`bayan` (Mode 2)** | **Solved:** `ModeAppendProse` with SWAR ASCII fast path & `width=0` (no line-splitting wraps that break `CUU`). |
| Full-screen alt-screen TUIs (`?1049h`: `vim`, `less`, `OpenCode`, `Claude /tui`) | **Child TUI / Terminal Emulator** | **Deliberately Bypassed:** Immediate raw 1:1 passthrough in `ModeAltScreenBypass`. |
| Inline-redrawing spinners/composers (`?2026h` + `CUU`/`ED`, bare `\r`) | **Child CLI / Terminal Emulator** | **Deliberately Bypassed:** `ModeInlineRedrawBypass` protects scrollback from `CUU` overshoot. |
| Interactive prompt editing & cursor math (`←`/`→`, Backspace) | **Shell (`PSReadLine#5166`) / Terminal** | **Not Owned:** Intercepting interactive line editors causes `ReallyRender` crashes. |
| Stock Windows Terminal mouse-drag logical copy | **Terminal Emulator (`AtlasEngine` `#538`)** | **Not Owned:** Mitigated via `Ctrl+Y`, `bayan watch`, `bayan last --copy`, and `OSC 52`. |
| Post-emit scrollback reflow on window resize | **Terminal Emulator (`AtlasEngine`)** | **Not Owned:** `StreamFilter.SetWidth` applies only to future lines; `bayan watch` reflows transcripts. |

### 2.2 The 2 Mathematical Impossibility Proofs (`D3`)
Source: `C:\dev\_research\bayan_rtl_master_corpus\phase3_rabbit_holes\D3_math_algorithms_and_bidi_engine_source_comparison.md` §2.

1. **Proof 1 — The $O(1)$ Cell-Update vs. Paragraph-Scope Conflict:**
   - **Theorem:** A VT100 terminal updates its 2D grid via $O(1)$ cursor-addressed (`CUP`, `\x1b[r;cH`) single-cell overwrites, whereas UAX #9 BiDi resolution and Arabic contextual joining are non-local functions over an entire logical paragraph of length $n$.
   - **Mechanism:** Overwriting 1 rune in the middle of an RTL line (e.g., changing Latin `a` to Arabic `ع`) flips the strong directional context across UAX #9 Rules `W2` (European numbers after `AL` become `AN`), `N0` (paired bracket resolution), and `L4` (mirroring), altering resolved levels across $\Omega(n)$ cells. Simultaneously, changing a rune alters adjacent Arabic joining classes across arbitrary chains of `Transparent` (`T`) Harakat/tashkeel marks.
   - **How `bayan` Evades Proof 1:** `bayan` never attempts $O(1)$ per-cell BiDi patching on 2D grids. It processes complete lines in `ModeAppendProse` and drops immediately to raw 1:1 passthrough on `ModeAltScreenBypass` (`?1049h`) and `ModeInlineRedrawBypass` (`?2026h` + `CUU`/`ED`).

2. **Proof 2 — The Font-Blind Shadow Grid Impossibility:**
   - **Theorem:** Any PTY/ConPTY middlebox maintaining a virtual 2D Shadow Grid (Option B) with a fixed width oracle $W_S$ inevitably desynchronizes from the host terminal's physical cursor `(cx, cy)` across real-world terminals.
   - **Mechanism:** `ucs-detect` empirically measured **23 distinct `WIDE` width dialects** across terminal emulators, and `unicode-width#88` documents the `1`-vs-`2` cell ambiguity of `Lam` + `Alef` (`U+0644 U+0627`). Because ConPTY/VT streams carry no font-metric oracle back to the middlebox, $W_S(c) \neq W_{\text{host}}(c)$ causes cumulative column drift, breaking `CUU`/`ED` and corrupting scrollback.
   - **How `bayan` Evades Proof 2:** `bayan` maintains **zero Shadow Grid** and shapes `Lam` + `Alef` into single-codepoint Presentation Forms-B (`U+FEFB`/`U+FEFC`, `U+FEF5`–`U+FEFC`), collapsing the `2`-vs-`1` ambiguity into a canonical single codepoint whose `wcwidth == 1` invariant holds across all 23 `WIDE` dialects.

### 2.3 Switching Values Table (Exact Engagement, Degradation & Bypass Thresholds)

| Trigger / Threshold | Exact Switching Value | Behavior Flip in `bayan v0.4.0` | Provenance |
| :--- | :--- | :--- | :--- |
| **Alt-Screen Enter/Exit** | `\x1b[?1049h` / `?1047h` / `?47h` vs `l` | Enters `ModeAltScreenBypass` (1:1 raw); exits back to `ModeAppendProse`. | `internal/bidi/stream_filter.go:1098` |
| **Sync Output Probe (`?2026h`)** | `> 4096 B` (`maxSyncProbeBytes`) OR `> 150 ms` (`defaultSyncTimout`) OR `CUU`/`CPL`/`ED`/`EL`/`CUP`/`HVP` inside probe | Aborts speculative probe (`abortSyncProbeToBypass`) -> `ModeInlineRedrawBypass`. Clean `\n`-only frames commit via `commitCleanSyncProbe`. | `internal/bidi/stream_filter.go:51-52, 223, 748` |
| **Bare-CR Guard** | `\r` not followed by `\n` within `25 ms` (`defaultCRTimeout`) | Flushes `\r` raw and enters `ModeInlineRedrawBypass(1)`. | `internal/bidi/stream_filter.go:53, 206-216` |
| **Inline Bypass Recovery** | `cleanLinesNeeded` (`1` for CR, `2` for cursor motion) decrements on untainted `\n`; reset if `savedCursorDepth > 0` | Returns to `ModeAppendProse` once untainted prose lines complete. | `internal/bidi/stream_filter.go:937-1015` |
| **SWAR ASCII Fast Path** | `binary.LittleEndian.Uint64(b[i:]) & 0x8080808080808080 == 0` | Zero-alloc (`0 B/op`, `0 allocs/op`) direct `outBuf` copy; skips BiDi/shaping. | `internal/bidi/stream_filter.go:60, 1050-1055` |
| **DoS Line / Seq Caps** | `MaxLineBytes = 64 KiB`, `MaxOSCBytes = 4 KiB`, `MaxCSIBytes = 256 B` | Overflow triggers `rawLine = true` flush or sequence abort (`vtGround`). | `internal/bidi/stream_filter.go:48-50` |
| **Binary Circuit Breaker** | `NUL` (`0x00`) OR `>= 25%` C0 over `512 B` (`binaryProbeWindow`) | Enters `binaryPassthrough`; recovers after `64 B` (`binaryRecoveryRun`) with `< 5%` C0 (`binCleanC0*20 < binCleanBytes`). | `internal/bidi/stream_filter.go:55-58, 808-850` |
| **Render Input Cap** | `maxRenderInputBytes = 32 MiB` | `bayan render` rejects/caps unbounded stdin (`B10` fix). | `cmd/bayan/main.go` |
| **Passive `termcap` Bypass** | `TMUX!=""`, `STY!=""`, `VTE_VERSION>=5800`, `KONSOLE_VERSION!=""`, `--accessible`, `BAYAN_ACCESSIBLE=1`, `--bidi-mode=off` | Sets `Transform = false` (raw logical passthrough). | `internal/termcap/detect.go:42-90` |

---

## Section 3: Complete 4-Phase R&D Corpus & 14 Empirical Experiments

### 3.1 Phase 1 (`M1`–`M7`): Ecosystem, `AtlasEngine`, ConPTY & Prior Art
Source: `C:\dev\_research\gemini_web_rtl_dossier\M1`–`M7`.
- **`AtlasEngine` & `microsoft/terminal` (`M1`):** `AtlasEngine.cpp` intentionally omits `IDWriteTextAnalyzer::AnalyzeBidi` to preserve logical cell ordering for `vim -A` (`#18659`, Leonard Hecker `lhecker`). `#538` was locked on March 30, 2026 (`#20302`, Mike Griese `zadjii-msft`), and `DHowett` confirmed no fallback renderer exists (`#18873`, advise `conhost.exe` for legacy behavior). DirectWrite `IDWriteFontFallback::MapCharacters()` also splits runs around `U+200D` (`ZWJ`) before shaping (`#18167`).
- **ConPTY `VtIo` Paradigm Shift (`M1`, `#17510`):** Windows Terminal v1.22 removed the out-of-process `VtEngine` snapshot-differ in favor of direct synchronous Console API -> VT translation (`VtIo`) + VT passthrough (`OpenConsole.exe` / `conpty.dll`). Legacy inbox `kernel32!CreatePseudoConsole` on older OS builds still spawns inbox `conhost.exe`.
- **Cross-Emulator Matrix (`M2`):**
  - **GNOME `VTE` (>= 0.58):** Implicit BiDi (`CSI 8 h`) on by default; display-only over logical ring buffer; unfinished on leading `LRM`/`RLM`/`FSI` controls.
  - **Kitty (`#2109`, Dec 2026):** Merged 14-commit FriBidi series (`@noamsto`); strictly opt-in (`CSI 8 h` + `CSI ? 2501 h`), zero non-BiDi throughput regression (`-2.2%` to `+3.1%`), isolates capped at 32/paragraph.
  - **Ghostty (`#1442`):** Mainline has zero BiDi; external PRs (`#9774`, `#11079`, `#13598`) closed Nov 2026 for core-team 2027 design; cannot inspect Kitty code due to GPL vs MIT license boundary (`@trag1c`).
  - **WezTerm (`#784`, `#8341`, `#8342`):** Computes BiDi on post-wrapped physical lines (not paragraphs), unmapped cursor, erased-row 2-cell shift (`#8341`), and resize `BidiMode` loss (`#8342`).
  - **tmux (`#5470`, `#5530`):** Unconditional `DECRQM ?2026` reply and 1-second hard BSU timeout (`tmux 3.7+`).
- **Prior-Art Postmortems (`M3`):** `behdad/bicon` (`HISTORY.farsi`, `fcon.c` broke on ANSI escapes as paragraph terminators and `mc` crashed under `fconso.c`); `RustNegar/dosu` (alt-screen passthrough, Linux/macOS Shadow Grid, stalled at `v0.2.1`); `AmirAliManzar/WindowsTerminal-RTL` (DirectWrite patch hit `wcifs` container ACL wall on `WindowsApps`, dropped L3/L4); `MohammedSaud404/rtl-terminal` (Claude Code `LRM`/`RLM` pinning, Windows-only); `Har2yQn78/rtlwrap` (dual-mode Go PTY proxy, double-reverses on VTE/Konsole).
- **Cross-Script & Protocol Traps (`M4`–`M7`):** Persian requires `U+200C` (`ZWNJ`) preservation in logical text and joining break + strip in Presentation Forms; Urdu requires 7 Forms-A characters (`ٹ ڈ ڑ ں ے ہ ھ`); Hebrew (`U+0590–U+05FF`) has zero Presentation Forms (making `bayan | bayan` idempotence undecidable from codepoints alone). `M6` proves active `DA1`/`DECRQM` probing in `auto` mode causes startup stalls and garbage echoes over ConPTY/nested multiplexers.

### 3.2 Phase 2 (`W1`–`W6`): Conformance, 100-Case Corpus & 2027 TTWG Moat
Source: `C:\dev\_research\bayan_rtl_master_corpus\phase2_blueprints\W1`–`W6` and `MASTER_KNOWLEDGE_DIGEST.md` §4.
- **Pipeline Order Resolution (`W1` vs `W5`/`W6`):** `Lam-Alef` (`2 -> 1`) and `ZWNJ` stripping alter cell width, so `bayan` MUST shape in logical order *before* wrapping, then run UAX #9 `L1`–`L4` per wrapped line (`Analyze -> Shape -> Wrap -> Reorder`).
- **7 Reconciled Spec Contradictions (`MASTER_KNOWLEDGE_DIGEST.md` §4):** (1) Shape before wrap (`W1`); (2) `vtOSCEscape` sub-state for `ST`-terminated `\x1b]8;;...\x1b\\`; (3) zero active `DECRQM` probes in `v0.4.0` `auto` mode; (4) 7 Urdu Forms-A letters included in `shaper.go`; (5) core UAX #9 kept 100% conformant while semantic `LRI`/`PDI` token isolation protects `2026-12-13` above it; (6) `BidiBrackets.txt` (`N0`) kept strictly separate from `BidiMirroring.txt` (`L4` `<`/`>`); (7) `kernel32.dll` inbox loading without conflicting `LoadLibraryExW` flags.
- **2027 Unicode TTWG Moat (`W5`):** Positions `bayan` as an explicit-mode (`Option E`) bridge until Unicode Terminal Text Working Group (`L2/26-151`) and `microsoft/terminal#538` ship native cooperative BiDi.

### 3.3 Phase 3 (`D1`–`D5`): DirectWrite `cmap` Forensics, Input/IME & Proofs
Source: `C:\dev\_research\bayan_rtl_master_corpus\phase3_rabbit_holes\D1`–`D5`.
- **DirectWrite Fallback Color Bleed (`D1`):** When a font's `cmap` omits `U+FE70–U+FEFF`, `IDWriteFontFallback::MapCharacters()` substitutes a proportional system font (e.g., `Segoe UI`), causing glyphs to overhang cell boundaries and triggering `BackendD3D.cpp` `overlapSplit` foreground color bleed (`microsoft/terminal#20890`).
- **10-Font `cmap` Survival Matrix (`D1`):**

| Font | Monospace | Arabic `0600–06FF` | Forms-A (`FB50–FDFF`) | Forms-B (`FE70–FEFF`) | Verdict in `bayan doctor` |
| :--- | :---: | :---: | :---: | :---: | :--- |
| **`DejaVu Sans Mono`** | Yes | Yes | Partial (Persian OK) | **Yes (141/141)** | **Tier 1 Recommended** |
| **`Courier New`** (`cour.ttf` v6.92) | Yes | Yes | Partial | **Yes** | **Tier 2 Stock Windows Inbox** |
| **`Vazir Code`** (archived) | Yes | Yes | Partial | Partial (**no `FEF5–FEFC`**) | **WARN (`FONT_MISSING_LAM_ALEF`)** |
| **`Cascadia Mono` / `Code`** | Yes | Yes | No | **No (`#717`)** | **WARN (`FONT_MISSING_FORMS_B`)** |
| **`Vazirmatn`** | **No (Prop.)** | Yes | Yes | Yes | **ERROR (`FONT_NOT_MONOSPACE`)** |
| **`Nerd Fonts < v3.0.0`** | Inherits | Inherits | **CORRUPTED (MDI icons `#478`)** | Inherits | **ERROR (`FONT_NERD_V2_COLLISION`)** |
| **`Consolas` / `JetBrains Mono` / `Noto Sans Mono` / `Iosevka`** | Yes | No | No | No | **WARN (`FONT_NO_ARABIC_CMAP`)** |

- **Arabic-101 Input Traps (`D2`):** Under Arabic-101, physical `Ctrl+Y` keeps `wVirtualKeyCode = 0x59` (`VK_Y`) while `UnicodeChar` becomes `0` or `U+063A` (`غ`), and Kitty `CSI u` sends `CSI 1594;5u` unless `base-layout-key` (`121`) is checked. Additionally, `Shift+B` (`لا`) emits **2 `WCHAR`s** (`{0x0644, 0x0627}`) from 1 keystroke.
- **Why `golang.org/x/text/unicode/bidi` Is Rejected (`D3`):** Beyond violating zero-dep `go.mod`, it omits `L2` in-run reversal, `L3`, `L4`, hides levels, and has open nested-isolate (`golang/go#69819`) and `DefaultDirection` (`golang/go#71809`) bugs.

### 3.4 Phase 4 (`E1`–`E5`): AI CLIs, Inline Redraws, Structured Output & Perf
Source: `C:\dev\_research\bayan_rtl_master_corpus\phase4_ai_clis\E1`–`E5`.
- **6 AI CLIs Rendering Audit (`E1`):**
  - `Aider` (`Rich` + `prompt_toolkit`): 100% main-screen; **NEVER** inject `TERM=xterm-256color` on Win32 ConPTY (triggers `prompt_toolkit#6089` `NoConsoleScreenBufferError`).
  - `Codex CLI` (`Ratatui`): Finalized history pushes with `OSC 8` hyperlinks; alt-screen overlays auto-bypassed.
  - `Claude Code` (`Ink` Classic) & `Gemini CLI` (forked `Ink`, `useAlternateBuffer: false` `#13632`): Main-buffer `?2026h` + `CSI A` + `CSI 2K` inline redraws; `Claude Code /tui fullscreen` uses `?1049h` (auto-bypassed).
  - `OpenCode` (`OpenTUI` SolidJS + Zig 0.15.2): Mandatory `?1049h` (`#53533`) + `OSC 66` + `CPR` (`opentui#1383`) -> mandatory auto-bypass.
  - `Bubble Tea v2 / Ultraviolet`: Cell-diffing (`ECH`/`REP`/`ICH`/`DCH`) -> auto-bypassed; Go TUI authors should import `bayan/internal/bidi` in-process.
- **UCD Box-Drawing & Structured Output (`E3`):** All 128 Box Drawing (`U+2500–U+257F`) and 32 Block Elements (`U+2580–U+259F`) have `Bidi_Class=ON` and `Bidi_Mirrored=No`, while `+`/`-` are `ES`. `TransformStructuredLine` isolates cells and compensates `Lam-Alef` `2 -> 1` collapse with `deficit = origW - shapedW` space padding.

### 3.5 Local Repo Audit & `EXP-001`–`EXP-014`
Source: `research/terminal-rtl-root-cause:_research/arabic_terminal_rd/experiments/README.md` (Windows 11 Build 26100, WT 1.22.11141.0, Go 1.27.3, Bayan `4d3f081`).

| ID | Input / Test Case | Raw ConPTY / Direct Observation | Architectural Consequence for `v0.4.0` |
| :--- | :--- | :--- | :--- |
| `EXP-001` | Pure Arabic Prose | ConPTY emits `\x1b[?9001h\x1b[?1004h\x1b[2J\x1b[H` + logical UTF-8. | `StreamFilter` must strip/handle VT prefix and shape prose cleanly. |
| `EXP-002` | Arabic + English Mixed | Mixed inline English tokens isolated LTR inside RTL prose. | Keep inline LTR token isolation. |
| `EXP-003` | Arabic + Windows Paths | `C:\Users\dev\Projects\bayan` protected as single LTR token. | Regex technical-token isolation in `bidi.go` / `line.go`. |
| `EXP-004` | Arabic + SQL | `SELECT COUNT(*) FROM users;` preserved LTR. | Protect SQL/code clauses as LTR islands. |
| `EXP-005` | Numbers & ISO Dates | `2026-12-13` isolated LTR (prevents UAX #9 Rule `W2` reversal to `13-12-2026`). | Apply semantic `LRI`/`PDI` isolation above core UAX #9. |
| `EXP-006` | Punctuation & Brackets | `(...)` and `[...]` around LTR content stay unflipped. | Maintain separate `N0` bracket vs `L4` mirroring tables. |
| `EXP-007` | Harakat & Persian `ZWNJ` | `ZWNJ` (`U+200C`) fell into `segNeutral`, splitting Persian words into 2 `segRTL` tokens. | Fixed in `shaper.go`: `ZWNJ` breaks joining inside cluster run and is stripped in compat-visual output. |
| `EXP-008` | `Lam-Alef` Variants (`2 -> 1`) | Logical `لا` `VisibleWidth=2` vs shaped `ﻻ` `VisibleWidth=1`. | Emit single-codepoint `U+FEF5–U+FEFC` (`wcwidth=1`) + `deficit` padding in tables (`E3`). |
| `EXP-009` | Long Lines & Soft-Wrap | `bayan run` (`TransformANSILine`) did not wrap -> terminal soft-wrap inverted line order. | `bayan render`/`watch` wrap logical-first; `bayan run` passes `width=0` to avoid `CUU` desync (`B14`/Q6). |
| `EXP-010` | Multi-Paragraph & Blank Lines | Paragraphs separated by blank lines reorder independently. | Preserve paragraph boundary resets. |
| `EXP-011` | ANSI SGR + `OSC 8` Hyperlinks | `RenderTerminalMarkdown` treated raw ANSI CSI as plain text (`FAIL` in `v0.3.1`). | Fixed in `d4716c2`: ANSI-aware `RenderTerminalMarkdown` + `VisibleWidth` CSI/OSC skipping. |
| `EXP-012` | Interactive Prompts, `\r`, `?1049h` | No `?1049h` alt-screen bypass in `v0.3.1` (`FAIL`). | Fixed in `0f93621`: 3-mode `StreamFilter` with `?1049h`/`?1047h`/`?47h` bypass. |
| `EXP-013` | Live Resize While Streaming | `StreamFilter.SetWidth` updates future lines only; scrollback never reflows. | Documented hard boundary in ADR-001 (terminal owns scrollback reflow). |
| `EXP-014` | Double-Processing (`bayan \| bayan`) | `IsAlreadyTerminalShaped` guards Presentation Forms, fails if host runs native BiDi. | Passive `termcap` (`TMUX`/`VTE_VERSION>=5800`/`KONSOLE_VERSION`) + `--bidi-mode=off`. |

---

## Section 4: `bayan v0.4.0` Codebase & Subsystems Deep Dive (M1–M4)

### 4.1 Package & File Map

| Package / Path | Files | Core Responsibilities & Key Symbols |
| :--- | :--- | :--- |
| `cmd/bayan/` | `main.go`, `doctor.go`, `main_test.go`, `qa_adversarial_test.go` | CLI router (`agy`, `run`, `watch`, `last`, `render`, `demo`, `init`, `doctor`), pre-stdin flag validation (`--bidi-mode`, `--width`, `-n`), `maxRenderInputBytes` (32 MiB) cap. |
| `internal/pty/` | `conpty_windows.go`, `conpty_other.go`, `job_windows.go`, `job_windows_64.go`, `job_windows_386.go`, `*_test.go` | Win32 `CreatePseudoConsole` lifecycle, Job Object (`KILL_ON_JOB_CLOSE`), `ReleasePseudoConsole`, 8ms `idleTimer` -> `StreamFilter.Tick()`, layout-independent `Ctrl+Y` (`matchCtrlYSeq`), `.bat`/`.cmd` guard. |
| `internal/bidi/` | `stream_filter.go`, `uax9.go`, `shaper.go`, `bidi.go`, `line.go`, `ansi_stream.go`, `structure.go`, `terminal.go`, `*_test.go`, `testdata/adversarial_100.json` | 3-mode VT500 `StreamFilter`, SWAR ASCII fast path, UAX #9 conformance core (`StyledRune`), Arabic/Persian/Urdu/Lam-Alef shaper, `LayoutLines`, `RenderTerminalMarkdown`, `TransformStructuredLine`. |
| `internal/termcap/` | `detect.go`, `detect_test.go` | Strictly passive capability resolver (`Resolve`, `detectAuto`, `ModeAuto`/`ModeForce`/`ModeOff`). |
| `internal/term/` | `console.go`, `console_windows.go`, `console_other.go`, `osc52.go`, `*_test.go` | `InitConsole` (`65001` + VT), `TerminalSize` (`CONOUT$` fallback), `CopyToClipboard` (`writeWin32Clipboard`, `FormatOSC52`), `IsCtrlYWin32KeyEvent`, `IsTruthyEnv`. |
| `internal/sanitize/` | `clipboard.go`, `clipboard_test.go`, `qa_adversarial_test.go` | Layer-0 `ForClipboard` (ANSI/C0/override strip + `presentationToLogical` reverse-normalization) and `stripANSI`. |
| `internal/doctor/` | `doctor.go`, `font.go`, `runtime_windows.go`, `runtime_other.go`, `*_test.go` | Pure-Go SFNT/TTC parser (`ParseFont`, `AnalyzeFont`), Windows Terminal `settings.json` inspection, codepage `65001` check, calibration `[A]`/`[B]` output. |
| `internal/agy/` | `discovery.go`, `transcript.go`, `types.go`, `*_test.go` | `os.OpenRoot(agyDir)` symlink-safe session discovery (`DiscoverSessions`, `IsValidConversationID`), JSONL transcript parser (`LoadConversation`, `ExtractUserPrompt`). |
| `internal/tui/` | `app.go`, `qa_adversarial_test.go` | Alternate-screen split-pane TUI viewer (`bayan watch`), `VisibleWidth`-aware `padOrClipRunes`, session switcher, logical `c`/`1`–`9` copy. |
| `test/vtharness/` | `go.mod`, `grid_oracle_test.go`, `testdata/snapshots/` | Isolated nested Go module using `charmbracelet/x/vt` as a headless 2D cell-grid oracle. |

### 4.2 Subsystem A — ConPTY Lifecycle & Win32 Job Objects (`0f93621`, `387e590`)
- **Job Object Struct Alignment (`internal/pty/job_windows_64.go`, `job_windows_386.go`):** `winJobExtLimits` enforces compile-time `unsafe.Sizeof` assertions: `var _ [144]byte = [unsafe.Sizeof(winJobExtLimits{})]byte{}` on `amd64`/`arm64`, and `var _ [112]byte = [unsafe.Sizeof(winJobExtLimits{})]byte{}` on `386` (via an explicit `pad386 uint32` field after `SchedulingClass` to align `IO_COUNTERS` `ULONGLONG` to an 8-byte boundary, preventing `ERROR_BAD_LENGTH` from `SetInformationJobObject`, `golang/go#41001`).
- **Process Creation Sequence (`internal/pty/conpty_windows.go`):**
  1. `exec.LookPath(cmdArgs[0])` + `.bat`/`.cmd` metacharacter guard (`&|<>^%!\r\n`) + explicit `lpApplicationName` (`appNamePtr`) passed to `CreateProcessW`.
  2. Create synchronous (non-overlapped) input/output pipes (`syscall.CreatePipe`), call `CreatePseudoConsole(packCoord(cols, rows), hInRead, hOutWrite, 0, &hPC)`, and immediately close parent duplicates `hInRead`/`hOutWrite`.
  3. Initialize `PROC_THREAD_ATTRIBUTE_LIST` with `PROC_THREAD_ATTRIBUTE_PSEUDOCONSOLE` (`0x00020016`), set `STARTF_USESTDHANDLES` (`#4585`), create child with `EXTENDED_STARTUPINFO_PRESENT | CREATE_SUSPENDED` (`0x00080000 | 0x00000004`).
  4. `assignProcessToJob(hJob, pi.Process)` (`JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE = 0x2000`) -> `ResumeThread(pi.Thread)` -> `ReleasePseudoConsole(hPC)` if `hasReleasePseudoConsole()` is true (Win11 24H2+, `#19112`).
- **Deadlock-Free Teardown (`#21045`, `#19112`):** On child exit or `ctx.Done()`, `stopCh` closes (cancelling stdin via `CancelIoEx`), `inFile.Close()` runs, and `ClosePseudoConsole(hPC)` executes in a **separate goroutine** with a 2-second timeout while `outDone` drains `hOutRead` (preventing pre-24H2 pipe-flush deadlocks), falling back to `CancelIoEx(hOutRead)` + `outFile.Close()`.

### 4.3 Subsystem B — 3-Mode VT500 `StreamFilter`, SWAR Fast Path & DoS Caps (`0f93621`, `387e590`)
- **14-State VT500 Parser (`internal/bidi/stream_filter.go:28-45`):** `vtGround`, `vtEscape`, `vtEscapeIntermediate`, `vtCSIEntry`, `vtCSIParam`, `vtCSIIntermediate`, `vtCSIIgnore`, `vtOSCString`, `vtOSCEscape`, `vtDCSEntry`, `vtDCSPassthrough`, `vtDCSEscape`, `vtSOSPMAPC`, `vtSOSPMAPCEscape`. `vtOSCEscape` ensures `0x1B 0x5C` (`ST`) terminates `OSC 8` cleanly while any other byte aborts OSC and dispatches `Escape`.
- **3 Operating Modes:**
  1. `ModeAppendProse`: Buffers logical lines up to `\n`. Uses `isPureASCII` SWAR (`binary.LittleEndian.Uint64(b[i:]) & 0x8080808080808080 != 0`) to copy pure-ASCII/non-RTL lines with `0 B/op`, `0 allocs/op`.
  2. `ModeInlineRedrawBypass`: Entered on `CUU`/`CPL`/`ED`/`EL`/`CUP`/`HVP`, bare `\r` (`> 25 ms`), `DECSC`/`DECRC` (`savedCursorDepth > 0`), or `?2026h` probe abort (`> 4096 B` or `> 150 ms`). Passes frames raw 1:1 until `cleanLinesNeeded` untainted `\n` lines complete.
  3. `ModeAltScreenBypass`: Entered immediately on `CSI ?1049h` / `?1047h` / `?47h`; bulk-forwards raw bytes until matching `l` reset.
- **Non-Blocking `DSR`/`CPR` & Passive `termcap`:** `\x1b[6n` (`DSR`/`CPR`) and `DA1`/`DA2` pass through immediately without waiting for `\n` (`#19621`). `internal/termcap/detect.go` performs zero active `DA1`/`DECRQM` probes in `auto` mode, checking only `TMUX`, `STY`, `VTE_VERSION >= 5800`, `KONSOLE_VERSION`, `WT_SESSION`, `KITTY_WINDOW_ID`, `GHOSTTY_RESOURCES_DIR`, `ALACRITTY_*`, and `TERM_PROGRAM`.
- **Live Tick Wiring:** `conpty_windows.go:297-323` drives an 8 ms `idleTimer` that invokes `filter.Tick(time.Now())` and `filter.FlushPartial(false)`, re-arming while `filter.HasPendingWork()` is true.

### 4.4 Subsystem C — Unicode UAX #9, Multi-Script Shaping & Structured Output (`d4716c2`, `5f20344`)
- **UAX #9 Conformance Core (`internal/bidi/uax9.go`):** Implements `BidiClass` (`ClassL`..`ClassPDI`), `uax9MaxDepth = 125`, `bpaMaxStack = 63` (`N0` paired brackets), `StyledRune` (56-byte value struct carrying `Rune`, `SGRStyleID`, `OSC8LinkID`, `LogicalOffset`, `Width`, `Level`, `OrigClass`, `Flags`), and strict separation of `BidiBrackets.txt` (`N0`) from `BidiMirroring.txt` (`L4`).
- **Multi-Script Shaper (`internal/bidi/shaper.go`):**
  - Maps standard Arabic Forms-B (`0x0621–0x064A`), Persian (`پ 0x067E`, `چ 0x0686`, `ژ 0x0698`, `گ 0x06AF`, `ک 0x06A9`, `ی 0x06CC`), and 7 Urdu Forms-A letters (`ٹ 0x0679`, `ڈ 0x0688`, `ڑ 0x0691`, `ں 0x06BA`, `ے 0x06D2`, `ہ 0x06C1`, `ھ 0x06BE`).
  - `shapeArabicClusters` attaches combining Harakat to the last non-stripped cluster (including transparent Harakat between `ل` and `ا` in `لَا`), treats `ZWNJ` (`U+200C`) as `Non_Joining` + stripped in compat-visual output, treats `ZWJ` (`U+200D`) as `Join_Causing` + stripped, and merges `LAM` (`0x0644`) + Alef (`0x0622/0x0623/0x0625/0x0627`) into single-cell `0xFEF5–0xFEFC`.
- **Logical Wrap, Semantic LTR Isolation & ANSI Markdown (`line.go`, `bidi.go`, `terminal.go`):**
  - `LayoutLines` protects technical LTR tokens (Windows/Unix paths, URLs, SQL, ISO dates `2026-12-13`, inline `` `code` ``) before logical wrapping (`EXP-009`), then shapes and reorders each wrapped line.
  - `RenderTerminalMarkdown` (`EXP-011`) preserves raw ANSI SGR and `OSC 8` hyperlinks across `VisibleWidth` calculations and routes `git diff` blocks, tree views (`├──`/`└──`/`│   `), and progress-bar lines through `TransformStructuredLine` (`5f20344`).
- **`TransformStructuredLine` (`internal/bidi/structure.go`):** Pins `git diff` `+`/`-`/`@@` gutters and tree prefixes on the left; splits box-drawing (`│`, `┃`, `║`) and Markdown (`|`) table cells while ignoring `CSI`/`OSC` and backtick spans; pads `deficit = origW - shapedW` spaces to compensate `Lam-Alef` `2 -> 1` shrinkage; and isolates progress bars (`███░░░ 45%`, `[=====> ]`) with `LRI`/`PDI` stripped before emission.

### 4.5 Subsystem D — Layout-Independent Input & Lossless Clipboard (`0c135cf`)
- **Layout-Independent `Ctrl+Y` (`internal/pty/conpty_windows.go:507-571`, `internal/term/osc52.go:60-73`):** `matchCtrlYSeq` matches three wire encodings:
  1. Legacy VT: raw `0x19`.
  2. Win32 `win32-input-mode` (`CSI Vk;Sc;Uc;Kd;Cs;Rc_`): calls `term.IsCtrlYWin32KeyEvent`, verifying `bKeyDown != 0 && vk == 0x59 && hasCtrl && !hasAlt` (rejecting `AltGr` = `RIGHT_ALT | LEFT_CTRL`, ignoring `UnicodeChar` `0`/`غ` under Arabic-101).
  3. Kitty `CSI u` (`CSI code[:shifted[:base]];mod u`): verifies `Ctrl && !Alt` and `base == 121 || (base == 0 && code == 121)`.
  - Uses `copyInFlight atomic.Bool` (`CompareAndSwap`) so rapid `Ctrl+Y` presses never spawn unbounded goroutines.
- **Win32 `CF_UNICODETEXT` (`internal/term/console_windows.go:143-206`):** Pins goroutine via `runtime.LockOSThread()`, normalizes `\n` -> `\r\n`, encodes UTF-16LE + NUL, allocates `GMEM_MOVEABLE` (`GlobalAlloc`), retries `OpenClipboard` up to 20 times (handling `Win+V` / `rdpclip.exe` `ERROR_ACCESS_DENIED`), calls `EmptyClipboard` + `SetClipboardData(13, hMem)`, and sets `owned = false` so `GlobalFree` is **never** called after ownership transfers to Windows.
- **OSC 52 (`internal/term/osc52.go:12-45`):** Caps raw UTF-8 payload at `MaxOSC52RawBytes = 74994` (`99,992` Base64 bytes, staying under xterm's `100,000 B` floor). Defaults to plain `\x1b]52;c;<b64>\x1b\\`; wraps in `\x1bPtmux;...\x1b\\` with doubled `\x1b` only when `BAYAN_TMUX_PASSTHROUGH=1`.
- **Layer-0 `sanitize.ForClipboard` (`internal/sanitize/clipboard.go:8-117`):** Strips ANSI CSI/OSC/DCS/APC, drops stray C0 (`< 0x20` except `\t`/`\r`), drops synthetic overrides/isolates (`U+202A–202E`, `U+2066–2069`) while preserving `ZWNJ`/`ZWJ`, and reverse-normalizes any leaked Presentation Forms-A/B (`presentationToLogical`, including `1 -> 2` `Lam-Alef` expansion) back to canonical `U+0600–U+06FF`.

### 4.6 Subsystem E — `bayan doctor` & Isolated 2D VT Oracle (`eacdb58`)
- **Pure-Go OpenType Parser (`internal/doctor/font.go`):** Parses SFNT (`TTF`/`OTF`) and `ttcf` headers (`cmap`, `post`, `hhea`, `hmtx`, `name` tables), enforcing `uint64` bounds checks on all `uint32` offsets/counts (`B7` fix). `AnalyzeFont` emits `FONT_NOT_MONOSPACE`, `FONT_NERD_V2_COLLISION`, `FONT_NO_ARABIC_CMAP`, `FONT_MISSING_FORMS_B` (`Cascadia Mono`), and `FONT_MISSING_LAM_ALEF` (`Vazir Code`).
- **Windows Terminal & Runtime Checks (`internal/doctor/doctor.go`, `runtime_windows.go`):** Inspects WT `settings.json` (with JSONC comment/BOM stripping), verifies codepage `65001`, and prints `[A]`/`[B]` calibration lines.
- **Isolated 2D VT Oracle (`test/vtharness/grid_oracle_test.go`):** Feeds `bayan` output into `charmbracelet/x/vt` and asserts exact `(x, y)` cell runes, widths, SGR attributes, cursor coordinates, and alt-screen state against golden snapshots in `test/vtharness/testdata/snapshots/`.

---

## Section 5: Adversarial QA Postmortem & Security Hardening (`M6`, `387e590`)

Source: `C:\dev\_research\BAYAN_V04_DEEP_AUDIT_REPORT.md` and commit `387e590` (`fix(m6): resolve QA P0-P2 bugs, security/leak hardening, deduplication, and v0.4.0 doc alignment`).

### 5.1 Bug & Vulnerability Register (`B1`–`B20`)

| ID | Sev | File / Symbol | Trigger / Failure Mode | Root Cause | Fix in `387e590` |
| :--- | :---: | :--- | :--- | :--- | :--- |
| **B1** | **P0** | `cmd/bayan/main.go` | `bayan nonexistent-subcommand` hung `go test -timeout=60s` waiting on stdin/TUI. | Missing `default:` branch in `os.Args[1]` switch. | Added `default:` rejecting unknown non-flag subcommands with stderr usage + `os.Exit(2)`. |
| **B2** | **P0** | `internal/pty/conpty_windows.go` | `25 ms` bare-CR & `150 ms` `?2026h` timeouts never fired when output paused. | `idleTimer` fired once at `8 ms` (`< 25 ms`) and was never re-armed. | Re-armed `idleTimer` in `case <-idleTimer.C:` while `filter.HasPendingWork()` is true. |
| **B3** | **P0** | `internal/bidi/stream_filter.go` | `ModeInlineRedrawBypass` never exited on ConPTY `\r\n` lines. | `\r` set `lineTainted = true` right before `\n` checked `!lineTainted`. | Set `lineTainted = true` only on bare `\r` (not `\r\n`). |
| **B4** | **P1** | `internal/bidi/stream_filter.go` | Interactive Arabic prompts without `\n` deadlocked indefinitely. | `FlushPartial(false)` returned `nil` whenever `ContainsArabic(partial)` was true. | Flush/transform (`width=0`) or pass through partial Arabic lines on idle timeout. |
| **B5** | **P1** | `internal/bidi/stream_filter.go` | `FlushPartial(true)` dropped up to 4 KiB in `probeBuf` and trailing `\r` on EOF. | Early return when `syncProbing == true` and skipped `pendingCR`. | Flushed `probeBuf` raw and emitted `pendingCR` when `force == true`. |
| **B6** | **P1** | `internal/bidi/stream_filter.go` | `ModeAppendProse` emitted DCS/APC opener out of order from body/`ST`. | Opener buffered in `buf` while body/`ST` went to `outBuf`. | Flushed/routed opener contiguously via `routeStringByte`. |
| **B7** | **P1** | `internal/doctor/font.go` | Malicious `.ttf` caused `windows/386` negative-`int` slice panic or ~2.8 GB OOM. | Unchecked `uint32` -> `int` casts (`offset`, `tOff+tLen`, `nGroups*12`). | Validated all `uint32` offsets/counts in `uint64` before `int` cast. |
| **B8** | **P1** | `internal/pty/conpty_windows.go` | `cmd.exe` `&`/`|`/`%VAR%` injection when wrapping `.bat`/`.cmd` (`agy.cmd`). | `CreateProcessW(0, ...)` with `syscall.EscapeArg` only. | Passed `lpApplicationName` (`appNamePtr`) and rejected `&|<>^%!\r\n` for `.bat`/`.cmd`. |
| **B9** | **P1** | `stream_filter.go`, `tui/app.go` | Untrusted child/transcript `OSC 52` (clipboard hijack) and `OSC 0/2` (title spoof) reached host. | Raw pass-through of `OSC` / `DCS` sequences from untrusted sources. | Stripped untrusted `OSC 52`, `OSC 0/2`, `DCS`, and cursor-CSI. |
| **B10** | **P1** | `cmd/bayan/main.go`, `bidi.go` | Unbounded `io.ReadAll` in `bayan render -` caused OOM/CPU DoS across 14 regexes. | No input size limit on `os.Stdin` read. | Capped `bayan render` stdin at `32 MiB` and bounded `LayoutLines`. |
| **B11** | **P1** | `internal/pty/conpty_windows.go` | `hPC`, `hInWrite`, `hOutRead` leaked if `createKillOnCloseJob()` failed. | Early `return 1, jobErr` without closing handles. | Closed `hPC`, `hInWrite`, and `hOutRead` on `jobErr != nil`. |
| **B12** | **P1** | `internal/pty/conpty_windows.go` | `io.Copy(inFile, stdin)` and `forwardHostStdin` blocked forever on `Read` after exit. | `os.Stdin.Read` ignored `stopCh`; `isConsole` misclassified pipes. | Checked `GetConsoleMode` and cancelled reads via `CancelIoEx` on `stopCh`. |
| **B13** | **P1** | `internal/agy/transcript.go` | `ExtractUserPrompt` pinned multi-MB `raw` backing arrays in TUI memory. | `strings.Trim(m[1], "\r\n")` sliced `raw` directly. | Wrapped returned slice in `strings.Clone(...)`. |
| **B14** | **P1** | `internal/bidi/structure.go` | Markdown `-`/`+` lists and single-`│` lines triggered `TransformANSILine(..., 0)`. | Over-broad diff/table detection disabled wrapping/alignment. | Tightened diff/table heuristics and preserved `width`. |
| **B15** | **P1** | `cmd/bayan/main.go`, `termcap/detect.go` | `--bidi-mode=invalid` silently fell back to `auto`; `extractBidiFlags` stole flags after `--`. | `parseMode` defaulted unknown strings; flag loop ignored `--`. | Rejected invalid `--bidi-mode` with exit `2`; stopped `extractBidiFlags` at `--`. |
| **B16** | **P1** | `internal/tui/app.go` | `padOrClipRunes` sliced by rune count instead of `VisibleWidth`; `viewH` overflowed small terminals. | Ignored `VisibleWidth` and clamped `viewH` at `4`. | Clipped/padded by `VisibleWidth`, clamped `viewH` to `max(1, rows-3)`, shaped header Arabic. |
| **B17** | **P2** | `conpty_windows.go`, `console_windows.go`, `runtime_windows.go` | Used `syscall.NewLazyDLL` (CWD search risk). | Legacy DLL loader call. | Replaced all 4 calls with `syscall.NewLazySystemDLL`. |
| **B18** | **P2** | `agy/discovery.go`, `transcript.go`, `main.go` | Symlink/NTFS junction escape on AGY reads; `runLast` skipped `IsValidConversationID`. | Unchecked `filepath.Join` reads. | Used Go 1.24 `os.OpenRoot(agyDir)` and validated `convID` in `runLast`. |
| **B19** | **P2** | `internal/pty/conpty_windows.go` | Eager `&attrBuf[0]` in `defer`; 2s `ClosePseudoConsole` leak; unbounded `Ctrl+Y` goroutines. | Missing closure/cancellation and missing concurrency gate. | Closure `defer` with `KeepAlive`; `CancelIoEx` on timeout; `atomic.Bool` `copyInFlight` lock. |
| **B20** | **P2** | `stream_filter.go`, `shaper.go` | Consecutive `0x1B` in OSC/DCS, missing C0 in `vtCSIParam`, `\n` reset binary recovery, Harakat after ZWNJ dropped. | Edge-case state transitions and cluster loop break. | Fixed VT transitions, preserved binary recovery across `\n`, attached Harakat to last non-stripped cluster. |

### 5.2 `Q4`, `Q5` & `Q7` Consolidation Summary
- **`Q4` (Deduplication & Dead Code):** Removed dead symbols (`pty.RunWrapped`, `shaper.ShapeArabicLogical`, `ansi_stream.reorderANSITokens`, `uax9.isX9RemovedClass`), replaced custom `minInt`/`maxInt` with Go 1.24 built-in `min`/`max`, reused `term.IsCtrlYWin32KeyEvent` in `conpty_windows.go`, and unified `IsTruthyEnv` / fence helpers.
- **`Q5` (Over-Engineering Critique):** Identified `stream_filter.go` (1,146+ LOC) and 3 parallel BiDi paths (`uax9.go` 890 LOC vs `ansi_stream.go` vs `line.go`) as prime post-`v0.4.0` refactoring targets; prevented `StreamFilter` from injecting `\n` wraps inside `bayan run`.
- **`Q7` (Doc Alignment):** Added `BenchmarkStreamFilter_ASCII` (`bidi_bench_test.go`), scoped `bayan | bayan` idempotence claims to Arabic/Persian/Urdu Presentation Forms (excluding pure Hebrew), clarified `bayan watch` / `doctor` Windows-only behavior (`conpty_other.go` / `console_other.go` stubs), and aligned `README.md`, `CHANGELOG.md`, and `AGENTS.md`.

---

## Section 6: Verification, Performance Benchmarks & Cross-Compilation Evidence

All verification commands below were executed against `C:\dev\bayan` on `feat/option-e-hardening`:

| Check | Exact Command | Observed Result |
| :--- | :--- | :--- |
| **Root Unit + Adversarial + Stress Tests** | `go test -C C:\dev\bayan -timeout=60s ./...` | **PASS (`9/9` packages):** `cmd/bayan` (`13.933s`), `internal/agy` (`4.329s`), `internal/bidi` (`6.112s`, incl. `100/100` corpus & `1000/1000` stress), `internal/doctor` (`3.367s`), `internal/pty` (`7.725s`, incl. live ConPTY), `internal/sanitize`, `internal/term`, `internal/termcap` (`3.110s`), `internal/tui` (`3.222s`). |
| **Isolated 2D VT Oracle** | `go test -C C:\dev\bayan\test\vtharness -timeout=60s ./...` | **PASS:** `ok github.com/Mido191020/bayan/test/vtharness 2.039s`. |
| **SWAR ASCII Benchmark** | `go test -C C:\dev\bayan -bench=BenchmarkStreamFilter_ASCII -benchmem ./internal/bidi` | **PASS:** `305930` iters, `3928 ns/op`, `0 B/op`, `0 allocs/op` (live run on i5-1135G7; M6 baseline also recorded `1,339 ns/op, 0 B/op, 0 allocs/op`). |
| **Go 1.24 Fuzzing (M4/M6)** | `go test -fuzz=Fuzz... -fuzztime=10s ./internal/bidi` | **PASS (`4/4` targets):** `FuzzTransformANSILine`, `FuzzStreamFilter`, `FuzzRenderTerminalMarkdown`, `FuzzShapeArabicVisual` (`1.2M+` total execs, 0 crashes). |
| **Cross-Compilation (M6/M7)** | `CGO_ENABLED=0` `go build` across 7 targets | **PASS (`7/7`):** `windows/amd64`, `windows/arm64`, `windows/386`, `linux/amd64`, `linux/arm64`, `darwin/amd64`, `darwin/arm64`. |
| **Live E2E Script** | `pwsh -NoProfile -ExecutionPolicy Bypass -File C:\dev\_research\test_bayan_v04_everything.ps1` | **PASS (`18 PASSED \| 0 FAILED`):** Pure-Go build, `bayan doctor`, `B1`/`B15` negative-width/invalid-mode exit 2, mixed-script `bayan render`, `git diff` gutter pinning, `--bidi-mode=off`/`--accessible`, `bayan \| bayan` idempotence, live `bayan run` ConPTY, `9/9` root Go packages, and `test/vtharness` (`2.803s`). (Prior M6 baseline before M7 was `15/18 PASS`.) |

---

## Section 7: Exact Current Repository State & `v0.4.0` Release Runbook

### 7.1 Git Topology & Branch Protection Gap
- **`feat/option-e-hardening` @ `5f20344` (HEAD):** Contains M1 (`0f93621`), M2 (`d4716c2`), M3 (`0c135cf`), M4 (`eacdb58`), M6 (`387e590`), and M7 (`5f20344`). Not yet pushed to `origin`.
- **`main` @ `4d3f081`:** Pre-Option-E `v0.3.1+` baseline (`origin/main`).
- **`research/terminal-rtl-root-cause` @ `539b3da`:** Contains `_research/arabic_terminal_rd/`, `ADR-001`, and `EXP-001`–`EXP-014`.
- **`qa/v04-adversarial-tests` @ `eacdb58`:** Pre-M6 QA branch.
- **GitHub Branch Protection Gap:** `protect-main` ruleset on `Mido191020/bayan` is not yet enabled.

### 7.2 M7 Completion Status (`5f20344`)
All three M7 deliverables have been implemented on `feat/option-e-hardening` (`5f20344`):
1. **Pre-stdin Flag Validation (`cmd/bayan/main.go`):** `bayan render --width=-5` and invalid `--bidi-mode` / `-n` flags now fail fast with exit code `2` before blocking on `os.Stdin`.
2. **`TransformStructuredLine` Wired into `RenderTerminalMarkdown` (`internal/bidi/terminal.go`):** `git diff` blocks, tree views (`├──`/`└──`/`│   `), and progress bars (`███░░░ 45%`, `[=====> ]`) are preserved line-by-line and isolated LTR.
3. **100-Case & 1,000-Case Suites + ConPTY Batch Tests:** `internal/bidi/adversarial_100_test.go` (`testdata/adversarial_100.json`, `100/100 PASS`), `internal/bidi/stress_1000_test.go` (seed `20261213`, `1000/1000 PASS`), and `internal/pty/stress_conpty_windows_test.go` all pass.

### 7.3 Step-by-Step `v0.4.0` Release Checklist
1. **Confirm Clean Working Tree & Gates:**
   ```powershell
   git -C C:\dev\bayan status -sb
   gofmt -l C:\dev\bayan
   $env:CGO_ENABLED = "0"
   go vet -C C:\dev\bayan ./...
   go test -C C:\dev\bayan -timeout=60s -count=1 ./...
   go test -C C:\dev\bayan\test\vtharness -timeout=60s -count=1 ./...
   ```
   *(Note: Remove temporary scratchpad `C:\dev\bayan\_research\doc_audit_scratchpad.md` or keep untracked outside release commits.)*
2. **Enable `protect-main` on GitHub (`Mido191020/bayan`):** Require pull request + green CI checks before merging into `main`.
3. **Push Feature Branch & Open PR:**
   ```powershell
   git -C C:\dev\bayan push -u origin feat/option-e-hardening
   gh pr create --repo Mido191020/bayan --base main --head feat/option-e-hardening --title "feat(v0.4.0): Option E Split-Guarantee Architecture, UAX #9, ConPTY Hardening & Adversarial QA"
   ```
4. **Verify Green CI Matrix:** Confirm Windows, Linux, and macOS jobs (`go vet`, `go test -race`, `test/vtharness`, 7-target build) pass on the PR.
5. **Merge & Tag `v0.4.0`:**
   ```powershell
   gh pr merge --repo Mido191020/bayan --merge
   git -C C:\dev\bayan checkout main && git -C C:\dev\bayan pull origin main
   git -C C:\dev\bayan tag -a v0.4.0 -m "Release v0.4.0: Option E Split-Guarantee Architecture"
   git -C C:\dev\bayan push origin v0.4.0
   ```
