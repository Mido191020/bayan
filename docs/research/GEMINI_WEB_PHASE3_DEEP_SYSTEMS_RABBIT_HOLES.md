# GEMINI WEB PHASE 3 MISSION: DEEP SYSTEMS RABBIT HOLES (KERNEL, DIRECTWRITE, FONTS, INPUT ABYSS & NON-ENGLISH ARCHIVES)

**Purpose:** Phase 3 (Ultra-Deep Systems & Historical Excavation) for `Mido191020/bayan`  
**Prerequisite:** Do **NOT** repeat Phase 1 (`M1`–`M7`) or Phase 2 (`W1`–`W6`). This mission digs **3 layers deeper** into C++/C source internals, monospace font cmaps, interactive input physics, non-English historical archives (`Arabeyes`, `FarsiWeb`, `Hamakor`, CJK `wcwidth`), and formal terminal verification harnesses.  
**Target Output Destination:** Save all 5 modules + index into a Google Drive folder named **`Bayan-RTL-Phase3-Deep-Rabbit-Holes/`** and package all raw `.md` files into **`Bayan-RTL-Phase3-Deep-Rabbit-Holes.zip`** ready to unzip into `C:\dev\_research\gemini_web_phase3_rabbit_holes\`.  
**Language:** English  
**Dig-Deeper Directive:** Go past issue summaries — trace **actual source files, C/C++ function names, commit hashes, RFC/mailing-list archives, font OpenType tables (`cmap`/`GSUB`/`GPOS`), and non-English primary communities**. Whenever you find a lead, follow its citations 2–3 hops deeper before writing.

---

## DELIVERABLE STRUCTURE (Google Drive: `Bayan-RTL-Phase3-Deep-Rabbit-Holes/`)

```text
Google Drive/Bayan-RTL-Phase3-Deep-Rabbit-Holes/
  00_PHASE3_DEEP_RABBIT_HOLES_INDEX.md
  D1_directwrite_atlasengine_and_font_cmap_forensics.md
  D2_interactive_input_ime_and_line_editor_abyss.md
  D3_math_algorithms_and_bidi_engine_source_comparison.md
  D4_non_english_archives_arabeyes_farsiweb_hamakor_cjk.md
  D5_formal_terminal_test_harnesses_and_verification.md
```

---

## MODULE D1 — DirectWrite, `AtlasEngine` C++ Internals & Developer Font `cmap` Forensics
**Save to:** `Bayan-RTL-Phase3-Deep-Rabbit-Holes/D1_directwrite_atlasengine_and_font_cmap_forensics.md`  
**Dig-Deeper Targets:**
1. **End-to-End C++ Trace Inside `microsoft/terminal`:**
   - Trace the exact C++ call path from `ConPTY` (`VtIo` / `TerminalDispatch`) → `TextBuffer` / `ROW` / `DbcsAttribute` / `TextAttribute` → `AtlasEngine` (`BackendD3D`, `AtlasEngine.r.cpp`, `IDWriteTextAnalyzer1::GetGlyphs`, `MapCharacters()`, glyph atlas caching).
   - Pinpoint the exact C++ invariants that break when an app emits: (a) logical Arabic, (b) Presentation Forms-A/B (`U+FB50–U+FDFF`, `U+FE70–U+FEFF`), (c) `ZWNJ` (`U+200C`) / `ZWJ` (`U+200D`), (d) `Harakat` (`U+064B–U+065F`), and (e) `Lam-Alef` (`U+FEFB` vs `U+0644 U+0627`).
   - Trace how Windows **Font Fallback** (`IDWriteFontFallback`) interacts with monospace cell grids when the primary developer font lacks Arabic or Presentation Forms glyphs (causing wider fallback glyphs, clipping, or tofu boxes).
2. **Forensic Audit of 10 Major Monospace Developer Fonts for Arabic/Persian/Hebrew:**
   - Audit: `Cascadia Mono`, `Cascadia Code`, `Consolas`, `Courier New`, `DejaVu Sans Mono`, `Vazir Code` / `Vazirmatn`, `JetBrains Mono`, `Noto Sans Mono`, `Iosevka`, `Sarasa Gothic / Nerd Fonts`.
   - For each font, verify from primary repo/release/issue evidence:
     - Native Arabic block (`U+0600–U+06FF`) coverage?
     - Persian extended (`پ چ ژ گ ک ی`) coverage?
     - Presentation Forms-A (`U+FB50–U+FDFF`) & Forms-B (`U+FE70–U+FEFF`) `cmap` coverage?
     - OpenType `GSUB` (`init`/`medi`/`fina`/`rlig`) & `GPOS` (mark-to-base Harakat) support?
     - Known Windows Terminal rendering bugs / fallback traps?
   - **Deliverable:** Font Survival Matrix (which fonts actually work with Presentation Forms vs OpenType-only, and which fonts `bayan doctor` should recommend or warn against).

---

## MODULE D2 — The Interactive Input, IME & Line-Editor Abyss
**Save to:** `Bayan-RTL-Phase3-Deep-Rabbit-Holes/D2_interactive_input_ime_and_line_editor_abyss.md`  
**Goal:** Explain from first principles why **typing & editing** Arabic/RTL in a terminal is 10x harder than displaying static output.
**Dig-Deeper Targets:**
1. **Input Protocol Stack Trace (Windows & POSIX):**
   - `ReadConsoleInputW` → Windows Terminal `win32-input-mode` (`CSI Vk ; Sc ; Uc ; Kd ; Cs ; Rc _`) vs Kitty Keyboard Protocol (`CSI u`) vs legacy VT input.
   - How Windows IME / Arabic-101 / Persian keyboard layouts emit surrogate pairs, dead keys, `Shift+B` (`لا` single-keystroke dual-codepoint `U+0644 U+0627`!), and `Ctrl+Y` / `Ctrl+C` when the active keyboard layout is Arabic! (Wait: does `Ctrl+Y` fail when the user's keyboard is switched to Arabic layout? Investigate!)
2. **Keystroke-by-Keystroke Failure Trace in Interactive Line Editors:**
   - Trace `PSReadLine`, `GNU Readline`, `linenoise`, `crossterm`, `Ink` (Claude Code), `Ratatui` (Codex), and `Bubble Tea / textinput` on: `Left Arrow`, `Right Arrow`, `Backspace` inside a `Lam-Alef` or `Harakat` cluster, `Home`/`End`, `Ctrl+Left/Right` word jump, and text selection in mixed `"شغّل git status الآن"`.
3. **How Real Editors Solved (or Compromised on) Interactive BiDi (C Source Level):**
   - **GNU Emacs (`src/bidi.c`, Eli Zaretskii):** How Emacs maintains logical buffer offsets while computing visual cursor coordinates incrementally without re-scanning the entire file.
   - **Vim / Neovim (`src/arabic.c`, `set arabic`):** Exact design of Vim's `arabicshape` + `rightleft` mode, why it only works for whole-window RTL (not mixed LTR/RTL paragraphs), and how it caused Windows Terminal `#18659`.
   - **Zsh (`ZLE`) / Fish / PowerShell (`PSReadLine`):** Why shell line editors fundamentally cannot compute visual cursor columns without knowing the host terminal's exact BiDi state.

---

## MODULE D3 — Algorithmic & Source-Level Comparison of BiDi/Shaping Engines + Cell-Grid Proofs
**Save to:** `Bayan-RTL-Phase3-Deep-Rabbit-Holes/D3_math_algorithms_and_bidi_engine_source_comparison.md`  
**Dig-Deeper Targets:**
1. **Source-Level Comparison of 5 Real BiDi/Shaping Engines:**
   - **FriBidi** (`fribidi-bidi.c`, `fribidi-arabic.c`, `fribidi-joining.c`)
   - **ICU** (`ubidi.cpp`, `ushape.cpp`)
   - **HarfBuzz** (`hb-ot-shape-complex-arabic.cc`)
   - **Rust `unicode-bidi`** (Servo/WezTerm ecosystem)
   - **Go `golang.org/x/text/unicode/bidi`** (exact limitations: what it implements vs what it omits from UAX #9!)
   - Compare: UAX #9 version compliance, BPA (`N0`) support, Isolate (`X5a`–`X6a`) support, `L3` combining-mark handling, shaping architecture, memory/allocation profile, and known terminal-relevant bugs.
2. **Formal Architectural Proofs (Why Certain Approaches Hit Hard Mathematical Walls):**
   - **Proof 1 (The `O(1)` Cell-Update vs Paragraph-Scope Conflict):** Why a VT100 `CUP` (`\x1b[r;cH`) overwriting 1 character in the middle of an RTL line invalidates the entire line's BiDi embedding levels and contextual joining of neighboring cells.
   - **Proof 2 (The Font-Blind Shadow Grid Impossibility):** Why Option B (Shadow Grid / Virtual VT Emulator inside a CLI wrapper) still desynchronizes from the host terminal whenever the host terminal's width oracle (`vintage` vs `wcwidth` vs `grapheme`, `unicode-width#88`, `ucs-detect` 23 dialects) differs by even 1 cell on `Lam-Alef`, emoji, or combining marks.

---

## MODULE D4 — Non-English Primary Archives (`Arabeyes`, `FarsiWeb`, `Hamakor`) & CJK `wcwidth` Parallels
**Save to:** `Bayan-RTL-Phase3-Deep-Rabbit-Holes/D4_non_english_archives_arabeyes_farsiweb_hamakor_cjk.md`  
**Goal:** Excavate 25 years of buried institutional memory from non-English systems communities so `bayan` never repeats a 2002–2015 dead end.
**Dig-Deeper Targets:**
1. **Arabeyes Project (`arabeyes.org`, 2001–2015):**
   - Excavate `Akka`, `BiCon`, `mlterm` Arabic patches, `Vim` Arabic patch (Nadim Shaikli / Mohammed Elzubeir), `PuTTY` Arabic/BiDi patches (Ahmad Khalifa's famous PuTTY BiDi implementation!), and Arabeyes mailing-list postmortems explaining why Arabic terminal efforts eventually stalled or fragmented.
2. **FarsiWeb / Persian Computing (`farsiweb.info`, Behdad Esfahbod, Roozbeh Pournader):**
   - Excavate the exact history of `FriBidi`, `BiCon` (`HISTORY.farsi`), `acon`, and Persian Linux console/terminal hacks — what worked in 2004 on Linux `fbcon`/VT and why it broke when modern VT/TUI apps arrived.
3. **Hebrew Community (`Hamakor`, `linux-il`, `ivrix`, `bidiv`, `culmus`, `PuTTY` Hebrew):**
   - Excavate `bidiv` (Nadav Har'El's classic BiDi CLI viewer!), `ivrix`, and Israeli developer debates on why `bidiv` worked for static pipes (`cat | bidiv`) while interactive shells stayed broken for 20+ years.
4. **CJK (`Chinese / Japanese / Korean`) Fixed-Grid Terminal Parallels:**
   - Why East Asian `2-cell` wide characters (`UAX #11`, `wcwidth == 2`) suffered the *exact same* cell-grid wrapping, cursor-desync, `PSReadLine` crash, and `tmux` border-drift failures as Arabic `Lam-Alef` (`2 -> 1` collapse) — and what survival patterns CJK CLI tools (and `ucs-detect` / `Mode 2027`) converged on that `bayan` can steal directly!

---

## MODULE D5 — Formal Terminal Verification Harnesses & Anti-Hallucination Testing Architecture
**Save to:** `Bayan-RTL-Phase3-Deep-Rabbit-Holes/D5_formal_terminal_test_harnesses_and_verification.md`  
**Goal:** Solve the #1 reason AI coding agents fail on terminal RTL (**zero visual/grid feedback loop**) by designing a real, deterministic verification architecture.
**Dig-Deeper Targets:**
1. **Survey Real Terminal Verification Harnesses:**
   - `vttest`, `esctest` (George Nachman / iTerm2), `ucs-detect` (Jeff Quast), `libvterm` unit/screen tests, Windows Terminal `FeatureTests` / `ScreenBuffer` tests, `Ghostty` VT parser fuzzers, `Kitty` test harness, `charmbracelet/x/vt` (Go headless VT emulator!).
2. **Design a Deterministic Verification Architecture for `bayan` (Zero Visual Guesswork):**
   - How `bayan` can feed its ConPTY/stream output into a **headless VT emulator test harness** (in tests only — keeping production `go.mod` zero-dependency or isolated in a test module!) to assert **exact 2D cell-grid snapshots** (cell rune, cell width, SGR attributes, cursor `(row, col)`, alt-screen state) instead of just regex-checking raw strings.
   - How to run **differential fuzzing** against official Unicode `BidiCharacterTest.txt` + Go's native `testing.F` fuzzer (`FuzzTransformANSILine`, `FuzzStreamFilterChunkSplits`) to catch panics, lost bytes, broken ANSI escapes, and idempotence violations automatically.
   - How to automate **Windows Terminal screenshot/pixel regression** (optional CI/local harness) to close the gap between "cells the terminal thinks it has" and "pixels DirectWrite actually painted."

---

## FINAL HANDOFF (`00_PHASE3_DEEP_RABBIT_HOLES_INDEX.md`)
Synthesize the top 10 deepest discoveries from `D1`–`D5` (especially any **surprise findings** like Arabic-layout `Ctrl+Y` breakage, `PuTTY` BiDi lessons, `bidiv` lessons, font `cmap` traps, and headless VT testing), and package all 6 `.md` files into **`Bayan-RTL-Phase3-Deep-Rabbit-Holes.zip`** in Google Drive.
