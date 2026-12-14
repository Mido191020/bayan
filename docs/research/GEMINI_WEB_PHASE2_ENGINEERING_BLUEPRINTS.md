# GEMINI WEB PHASE 2 MISSION: ENGINEERING BLUEPRINTS, CONFORMANCE SPECS & TEST CORPUS FOR `BAYAN`

**Purpose:** Phase 2 (Actionable Engineering Specifications & Test Data) for `Mido191020/bayan` (Pure Go 1.24, `CGO_ENABLED=0`, zero external dependencies)  
**Context:** Phase 1 (`M1`–`M7`) established the physics, prior-art graveyard, and **Option E (Explicit Split-Guarantee Architecture)**. While our local coding agent (`AGY`) audits `C:\dev\bayan` and runs live Windows/ConPTY experiments (`EXP-001`..`EXP-014`), your job is to produce the **deep, implementation-ready technical specifications, Unicode tables, Win32 ConPTY blueprints, and 100+ adversarial test vectors** that do not require local filesystem access.  
**Target Output Destination:** Save all 6 modules + index into a new Google Drive folder named **`Bayan-RTL-Phase2-Blueprints/`** and bundle the raw `.md` files as a `.zip` archive (`Bayan-RTL-Phase2-Blueprints.zip`) ready to unzip into `C:\dev\_research\gemini_web_phase2_blueprints\`.  
**Language:** English  
**Hard Rule:** Zero fluff, zero generic advice, zero unverified APIs. Every Win32 struct/constant, Unicode codepoint range, VT sequence, and conformance rule MUST trace to official Microsoft Docs, Unicode 16/17 specs, ECMA-48 / VT500 state machine, or primary repo code.

---

## DELIVERABLE STRUCTURE (Google Drive: `Bayan-RTL-Phase2-Blueprints/`)

```text
Google Drive/Bayan-RTL-Phase2-Blueprints/
  00_PHASE2_BLUEPRINTS_INDEX.md
  W1_unicode_uax9_and_shaping_conformance_spec.md
  W2_win32_conpty_and_vt_state_machine_spec.md
  W3_adversarial_test_corpus_100_cases.md
  W4_terminal_compatibility_matrix_and_bayan_doctor_spec.md
  W5_upstream_ttwg_and_2027_future_proofing.md
  W6_honest_oss_positioning_and_architecture_docs.md
```

---

## MODULE W1 — Pure-Go Unicode UAX #9 & Arabic/Persian Shaping Conformance Spec
**Save to:** `Bayan-RTL-Phase2-Blueprints/W1_unicode_uax9_and_shaping_conformance_spec.md`  
**Goal:** Give `AGY` an exact, bug-free specification to audit and harden `internal/bidi/` without adding CGO or third-party dependencies.

Include:
1. **UAX #9 Edge-Case Checklist for Pure-Go Implementations:**
   - Exact mechanics and minimal failing inputs for: `X1`–`X8` (explicit isolates `LRI`/`RLI`/`FSI`/`PDI`), `W1`–`W7` (especially `W2` Arabic-digit date/version trap, `W4`/`W5` numeric separators like `1,000.50`, `2026-12-13`, `v0.3.1`), `N0` (BPA paired brackets `()[]{}` and canonical equivalents), `L1` (resetting trailing whitespace/tabs to paragraph level — critical for terminal alignment!), `L2` (run reversal), and `L3` (combining marks must follow their base visually after reversal!).
   - How to consume official Unicode **`BidiTest.txt`** and **`BidiCharacterTest.txt`** in Go table-driven tests (exact file format, license terms under Unicode License v3, and which subset applies to terminal lines).
2. **Complete Arabic + Persian Contextual Shaping Spec (Zero-Dep Pure Go):**
   - Exact Unicode codepoint mapping table for **Arabic Presentation Forms-B (`U+FE70–U+FEFF`)** AND **Persian/Extended Arabic Presentation Forms-A (`U+FB50–U+FDFF`)** covering `پ (U+067E)`, `چ (U+0686)`, `ژ (U+0698)`, `گ (U+06AF)`, `ک (U+06A9)`, `ی (U+06CC)`, `ة`, `ى`, `أ إ آ ؤ ئ ء`, `Tatweel (U+0640)`.
   - Exact **`ZWNJ` (`U+200C`)** and **`ZWJ` (`U+200D`)** joining-break rules (e.g., Persian `می‌روم`, `کتاب‌ها`) — including whether `ZWNJ` should be stripped or kept after shaping to prevent blank-box/cell-width corruption in Windows Terminal.
   - Exact **`Lam-Alef` 4-variant ligature rules** (`لا لأ لإ لآ`, isolated + final forms) AND the exact **`Harakat`/`Tashkeel` (`U+064B–U+065F`, `U+0670`)** transparent-joining rule (a diacritic between `ل` and `ا`, e.g., `لَا`, MUST still ligate or handle transparently without breaking joining!).
   - Exact **Wrap-First -> Shape -> Reorder** pipeline specification with per-rune metadata preservation (SGR style ID, OSC 8 link ID, original logical byte offset).

---

## MODULE W2 — Win32 ConPTY Hardening & VT500 State Machine Engineering Spec
**Save to:** `Bayan-RTL-Phase2-Blueprints/W2_win32_conpty_and_vt_state_machine_spec.md`  
**Goal:** Give `AGY` an exact systems-engineering blueprint for `internal/pty/conpty_windows.go` and `internal/bidi/ansi_stream.go` using pure-Go `syscall.NewLazyDLL` (`CGO_ENABLED=0`).

Include:
1. **Win32 ConPTY Production Hardening Blueprint (Pure-Go `syscall`):**
   - Exact Win32 API signatures, struct layouts (64-bit & 32-bit alignment!), and constant values for:
     - **Win32 Job Objects** (`CreateJobObjectW`, `SetInformationJobObject`, `JOBOBJECT_EXTENDED_LIMIT_INFORMATION`, `JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE = 0x2000`, `AssignProcessToJobObject`) to eliminate ConPTY fast-close orphan leaks (`microsoft/terminal#21045`).
     - **`STARTF_USESTDHANDLES` (`0x100`)** + `STARTUPINFOEXW` + `PROC_THREAD_ATTRIBUTE_PSEUDOCONSOLE` (`0x00020016`) exact lifecycle & teardown order (close `hPC` -> drain `hOutput` -> wait process -> close handles) to prevent deadlocks (`#4585`, `#15814`).
     - **Bundled `conpty.dll` v1.22+ (`VtIo`) vs inbox `kernel32.dll` (`CreatePseudoConsole`):** Exact trade-offs, DLL search order, and whether a pure-Go single-binary tool should detect/report ConPTY version rather than bundling a C++ DLL.
     - **Non-blocking `DSR`/`CPR` (`\x1b[6n`, `\x1b[5n`) & `DA1`/`DA2` passthrough:** Exact stream-filter rule so ConPTY startup/resize queries NEVER deadlock behind a line buffer (`microsoft/terminal#19621`).
2. **Paul Williams VT500-Based Streaming State Machine for `StreamFilter`:**
   - Exact state table (`Ground`, `Escape`, `CSI Entry/Param/Intermediate`, `OSC String`, `DCS/APC/PM/SOS Passthrough`) handling arbitrary chunk splits (1-byte reads, split UTF-8 sequences, split CSI/OSC sequences).
   - Exact **Alt-Screen & Full-Screen TUI Auto-Bypass Rules:**
     - Enter bypass on: `\x1b[?1049h`, `\x1b[?1047h`, `\x1b[?47h` (and optionally detect heavy cursor-addressed TUI frames like `CUP` `\x1b[r;cH` + `SM ?2026h` Synchronized Output).
     - Exit bypass cleanly on: `\x1b[?1049l`, `\x1b[?1047l`, `\x1b[?47l`.
     - Flush semantics when switching between normal and bypass mode so zero bytes are lost or reordered.
   - Exact **Per-Character SGR & OSC 8 Preservation Algorithm** across UAX #9 visual reordering (preventing broken escape sequences and leaking colors across RTL/LTR boundaries).

---

## MODULE W3 — 100-Case Adversarial Test Corpus (Ready for Go Table-Driven Tests)
**Save to:** `Bayan-RTL-Phase2-Blueprints/W3_adversarial_test_corpus_100_cases.md`  
**Goal:** Provide a rigorous, categorized **100-case adversarial test dataset** covering every nasty real-world input that breaks terminal RTL renderers.

Organize into 10 categories (10 cases each):
1. Pure Arabic prose + `Lam-Alef` (all 4 variants + `لَا` with diacritic between Lam and Alef)
2. Heavy `Harakat` / `Tashkeel` + Shadda + Quranic/formal Arabic marks
3. Persian (`پ چ ژ گ ک ی`) + `ZWNJ` half-space (`می‌خواهم`, `برنامه‌نویسی`) + Urdu edge cases
4. Hebrew pure BiDi (zero shaping) mixed with English/code/numbers
5. Technical tokens inside Arabic: Windows paths (`C:\Users\dev\bayan\main.go`), UNC paths, Unix paths, URLs with query strings, CLI flags (`--bidi-mode=auto`), Git hashes, SemVer (`v0.3.1`), ISO dates (`2026-12-13`), negative numbers, IPv4/IPv6
6. SQL, JSON, Regex, and inline Markdown code spans inside Arabic sentences
7. Nested & asymmetric paired brackets (`(status: [200])`, `قال (مرحبا [world])`, unmatched parens)
8. ANSI SGR (16-color, 256-color, TrueColor RGB, bold/underline/reset mid-word!) + OSC 8 hyperlinks (BEL & ST terminated) + ConPTY `\x1b[<N>C` cursor advances
9. Multi-line wrapped paragraphs (width 40 / 80), Markdown tables (`| col1 | col2 |`), blockquotes, bullet lists, fenced code blocks
10. Stream-fragmentation & state attacks: UTF-8 split mid-rune, CSI split mid-sequence, `\r` progress bar overwrite, `\x1b[?1049h` alt-screen enter/exit, `DSR \x1b[6n` mid-line, double-pipe idempotence (`bayan | bayan`)

For each case, specify: `ID`, `Input (Logical UTF-8)`, `Target Width`, `Key Invariant Tested`, `Expected Failure Mode in Naive Renderers`, and `Expected Correct Behavior`.

---

## MODULE W4 — Terminal Compatibility Matrix & `bayan doctor` Diagnostic Spec
**Save to:** `Bayan-RTL-Phase2-Blueprints/W4_terminal_compatibility_matrix_and_bayan_doctor_spec.md`  
**Goal:** Design the exact compatibility policy and CLI UX so `bayan` NEVER double-reverses a user's screen.

Include:
1. **12-Terminal Behavior Matrix:** Stock Windows Terminal (`AtlasEngine`), `WindowsTerminal-RTL`, Legacy `conhost.exe`, VS Code Integrated Terminal (`xterm.js`), GNOME Terminal / VTE, WezTerm (default vs `bidi_enabled = true`), Kitty (`<=0.x` vs `master` `CSI 8 h`), Ghostty, Alacritty, Konsole, iTerm2, and `tmux` / `screen`.
2. **Exact `--bidi-mode=auto|force|off` & `BAYAN_BIDI_MODE` Decision Tree:**
   - What `auto` should do given `$WT_SESSION`, `$TERM_PROGRAM`, `$VTE_VERSION`, `$KONSOLE_VERSION`, `$TMUX`, `$KITTY_WINDOW_ID`, `$WEZTERM_EXECUTABLE`, `$GHOSTTY_RESOURCES_DIR`, and `NO_COLOR`.
   - Why `auto` must NEVER send unsafe `DA1`/`DECRQM` probes inside `tmux` or Ghostty (`tmux#5530`, `ghostty#14225`).
   - How to warn users on undetectable forks (`WindowsTerminal-RTL` sharing `$WT_SESSION`).
3. **`bayan doctor` Subcommand Spec:**
   - Exact checks to run (OS/ConPTY version, active terminal guess, PowerShell `[Console]::OutputEncoding`, font capability hints, `tmux` detection, visual calibration test line where the user can immediately see if double-reversal is happening).

---

## MODULE W5 — Upstream Ecosystem Strategy & 2027 Future-Proofing
**Save to:** `Bayan-RTL-Phase2-Blueprints/W5_upstream_ttwg_and_2027_future_proofing.md`  
**Goal:** Ensure `bayan` is not rendered obsolete in 2027 when Ghostty, Kitty, and Windows Terminal advance native BiDi.

Investigate & specify:
1. **Unicode Text Terminal Working Group (`L2/23-107`, `L2/25-263`, `L2/26-151`)** concrete proposals and timeline.
2. **Kitty `CSI 8 h` (`#2109`) & Ghostty 2027 Core BiDi (`#1442`):** How `bayan` can emit standards-compliant `CSI 8 h` / directional isolates (`FSI`/`PDI`) when running on BiDi-native terminals, while falling back to Presentation-Form shaping on stock Windows Terminal (`AtlasEngine`).
3. **Permanent Value Moat for `bayan` (Even After Native Terminal BiDi Arrives):**
   - Mixed technical-token isolation (paths, SQL, flags, dates — which raw UAX #9 *still* mangles without semantic `LRI`/`PDI` wrapping!).
   - RTL-aware Markdown & AI-agent transcript TUI (`bayan watch` / `bayan render`) with lossless logical clipboard.
   - Cross-terminal RTL verification & regression suite (`bayan doctor` / test corpus).

---

## MODULE W6 — Honest OSS Positioning & Architecture Documentation Pack
**Save to:** `Bayan-RTL-Phase2-Blueprints/W6_honest_oss_positioning_and_architecture_docs.md`  
**Goal:** Draft reusable, brutally honest, staff-engineer-grade documentation templates for `Mido191020/bayan` (ready for `AGY` to adapt after local verification):
1. **"What Bayan Guarantees vs. Explicit Non-Goals" Table** (for `README.md` — clearly explaining the Option E Split-Guarantee boundary so users and reviewers immediately trust the project).
2. **Architecture Explainer ("Why Arabic in Terminals Is Hard — And Where Bayan Sits")** with an ASCII data-flow diagram separating Child Process, ConPTY, `bayan`, and Terminal Emulator.
3. **OSS Grant / Maintainer Credibility Narrative:** How framing `bayan` around primary-source standards (UAX #9, `terminal-wg`, ConPTY hygiene, zero-dep pure Go, fuzzing, and honest architectural boundaries) elevates it above every naive wrapper repo.

---

## FINAL HANDOFF (`00_PHASE2_BLUEPRINTS_INDEX.md`)
Summarize all 6 blueprints, list exact Go implementation priorities (`P0`–`P3`) for `bayan v0.4.0`, and bundle all 7 `.md` files into `Bayan-RTL-Phase2-Blueprints.zip` in Google Drive for direct download to `C:\dev\_research\gemini_web_phase2_blueprints\`.
