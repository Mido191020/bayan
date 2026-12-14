# GEMINI WEB MULTI-HOUR DEEP RESEARCH MISSION: ARABIC, HEBREW & PERSIAN IN TERMINALS (RARE-TOKEN EDITION)

**Purpose:** Phase 1 (External Deep Research) of the Hybrid R&D Pipeline for `Mido191020/bayan`  
**Target Output Destination:** Save/export every completed module into a dedicated Google Drive folder named **`Bayan-RTL-Deep-Research/`** (using the exact filenames below so the local coding agent `AGY` can ingest them directly after download).  
**Language:** English  
**Methodology:** Rare-Token Discovery (6 Expanding Rings) + Primary-Source Verification + Cross-Script Forensics

---

## 0. HOW TO RUN THIS FOR HOURS ON GEMINI WEB (READ FIRST)

A single Gemini Web Deep Research prompt typically finishes in 10–25 minutes and compresses too much if asked to cover everything at once. **To get genuine multi-hour, exhaustive, primary-source depth**, execute this mission as **7 sequential Deep Research Modules (`M1` through `M7`)** — either via **Gemini Scheduled Tasks** or back-to-back **Deep Research** runs — exporting each finished report into the same Google Drive folder:

```text
Google Drive/Bayan-RTL-Deep-Research/
  00_MASTER_INDEX_AND_SYNTHESIS.md   (or Google Doc exported as .md/.docx)
  M1_windows_terminal_conpty_and_powershell.md
  M2_terminal_emulators_and_standards_postmortem.md
  M3_prior_art_wrappers_and_abandoned_attempts.md
  M4_cross_script_hebrew_persian_urdu_ecosystems.md
  M5_expert_quotes_papers_and_mailing_lists.md
  M6_protocol_double_processing_and_capability_detection.md
  M7_why_ai_agents_fail_and_architecture_tradeoffs.md
```

**Execution Rule:** Do **NOT** wait for user approval between sections inside a module. Produce exhaustive, citation-dense, non-generic technical reports.

---

## 1. CENTRAL RESEARCH QUESTION & DEDUPLICATION BOUNDARY

### The Central Question
> **Why do almost all attempts to render and interact with Arabic (and RTL) text in terminals fail — and where is the exact architectural boundary between what an application-layer stream transformer (like `bayan`) can solve vs. what ONLY a terminal emulator can own?**

### ALREADY KNOWN — DO NOT WASTE SPACE EXPLAINING BASICS
We already have a local knowledge base covering the fundamentals. **Skip introductory explanations** of:
- What UTF-8 is or basic UAX #9 overview ("logical vs visual order").
- Basic Arabic 4-form contextual shaping (Isolated/Initial/Medial/Final) or basic `Lam-Alef` definition.
- `microsoft/terminal#538` historical summary (we already know `DxEngine` v1.18 reversed odd runs in `CustomTextLayout.cpp` and `AtlasEngine` v1.19+ skipped `IDWriteTextAnalyzer::AnalyzeBidi`).
- Why naive string reversal (`rev`) breaks clipboard copy-paste.

**Start immediately at the deep, non-consensus, primary-source frontier.**

---

## 2. MANDATORY RARE-TOKEN RESEARCH RULES (ZERO SEO FLUFF)

1. **Banned Sources:** Do **NOT** cite shallow SEO blogs, Medium/Dev.to tutorials, AI content farms, or generic "how to reverse Arabic in Python/Go" StackOverflow answers.
2. **Required Primary & High-Signal Sources:**
   - Official standards: **Unicode UAX #9, UAX #11, UAX #14, UAX #29, `ArabicShaping.txt`**, **ECMA-48 / ISO 6429** (`SPD`, `SDS`, `SRS`, `SIMD`), **FreeDesktop `terminal-wg` BiDi in Terminal Emulators** (Egmont Koblinger).
   - Real source code, GitHub Issues, closed/rejected/wontfix PRs, commit messages, and maintainer comments.
   - Academic papers (ACM, IEEE, arXiv, university theses on BiDi layout, complex scripts in fixed-grid terminals, HarfBuzz/FriBidi architecture).
   - Mailing lists & deep practitioner engineering blogs (`unicode@unicode.org`, `emacs-devel`, `terminal-wg`, Hacker News / Lobste.rs maintainer threads, Persian/Hebrew/Arabic systems dev forums).
3. **6-Ring Rare-Token Search Discipline:** For every topic, search by:
   - *Ring 1:* Exact symbols, escape sequences, filenames, issue numbers (`"CSI 8 l"`, `"DECSM"`, `"AnalyzeBidi"`, `"CustomTextLayout.cpp"`, `"STARTF_USESTDHANDLES"`, `"SPD"`, `"SDS"`, `"DECRQM"`).
   - *Ring 2:* Technical synonyms (`ConPTY` / `CreatePseudoConsole` / `AtlasEngine` / `wcwidth` / `ZWNJ` / `grapheme cluster` / `cell grid`).
   - *Ring 3:* Cross-script communities (Hebrew, Persian/Farsi, Urdu, Arabic).
   - *Ring 4:* Standards & academic papers.
   - *Ring 5:* Negative evidence (`wontfix`, `rejected`, `abandoned`, `regression`, maintainer pushback).
   - *Ring 6:* Independent cross-validation (verify whether a claim is still true in current versions).
4. **Evidence Labeling (Mandatory on Every Major Claim):**
   - `[VERIFIED FACT]` — Direct primary spec, source code, or maintainer statement with exact URL/section.
   - `[STRONG HYPOTHESIS]` — Supported by indirect evidence, needs local testing.
   - `[OPEN QUESTION]` — Unresolved in upstream / conflicting evidence.
   - `[CONTRADICTION]` — Source A says X, Source B says Y (explicitly state the boundary condition / **Switching Value** where behavior flips).
5. **The 5 Mandatory Forensic Questions (Answer for EVERY Project, Emulator, or Attempt):**
   1. **How far did they get?** (Exact shipped capabilities)
   2. **Where did they stop / hit the wall?** (Exact technical failure / Switching Value)
   3. **Why didn't they continue / why did it stall?** (Architectural wall, maintainer rejection, performance/grid invariant, protocol ambiguity, OS API limit, or abandonment)
   4. **What solutions or workarounds came out of it?** (And what each breaks in return)
   5. **What do the top experts & maintainers say?** (Direct quotes + links)

---

## 3. THE 7 DEEP RESEARCH MODULES (EXECUTE SEQUENTIALLY & SAVE TO GOOGLE DRIVE)

### MODULE M1 — Windows Terminal, ConPTY & PowerShell Deep Verification
**Save to:** `Bayan-RTL-Deep-Research/M1_windows_terminal_conpty_and_powershell.md`  
**Exact Rare-Token Queries & Targets:**
- `site:github.com/microsoft/terminal 18659 OR 20302 OR 19076` — Read the **actual maintainer comments** (Leonard Hecker, Dustin Howett, Mike Griese, etc.). Specifically verify: why was logical ordering intentionally adopted (e.g., Vim Arabic mode) while display-order support remains missing?
- Current status of `AtlasEngine` + DirectWrite shaping/BiDi in the latest Windows Terminal releases (check recent PRs/issues in 2025–2026).
- **ConPTY (`CreatePseudoConsole`) architecture:** Exact boundary between child process, ConPTY VT translator, host process, and Windows Terminal renderer. How does ConPTY handle resize, alternate screen, cursor positioning (`\x1b[<N>C`, CUP), and cell-width mismatches when a wrapper intercepts stdout?
- **PowerShell & PSReadLine (`PowerShell/PSReadLine#5166` and related):** Separate shell UTF-8 encoding vs PSReadLine interactive editing vs terminal rendering vs clipboard.
- **Deliverable:** Exact ownership boundary table separating Child Process vs ConPTY vs Wrapper (`bayan`) vs Windows Terminal vs PowerShell.

---

### MODULE M2 — Terminal Emulators & Standards Forensic Postmortem
**Save to:** `Bayan-RTL-Deep-Research/M2_terminal_emulators_and_standards_postmortem.md`  
**Investigate every emulator & standard below, answering all 5 Forensic Questions + Switching Values:**
1. **ECMA-48 / ISO 6429 BiDi sequences (`SPD`, `SDS`, `SRS`, `SIMD`):** Why did ECMA-48 define bidirectional terminal controls decades ago, and why did almost no modern terminal implement them as written?
2. **FreeDesktop `terminal-wg` BiDi Spec (Egmont Koblinger) & `GNOME/vte`:** Implicit vs Explicit mode (`CSI 8 l` / `DECSM`), paragraph vs line reflow, autodetection, shaping, cursor placement. Why is it considered the gold standard, yet why did adoption stall in other terminals?
3. **WezTerm (`wez/wezterm`):** How Wez Furlong implemented BiDi + HarfBuzz shaping, exact config flags, and what still breaks in TUIs (`vim`, `htop`, `tmux`).
4. **Kitty (`kovidgoyal/kitty`):** Kovid Goyal's exact architectural stance on BiDi/RTL, ligatures, cell-grid invariants, and why he rejected or scoped RTL requests.
5. **Ghostty (`ghostty-org/ghostty`):** Mitchell Hashimoto's technical statements, issues, and architectural tradeoffs regarding RTL/BiDi and complex shaping.
6. **Alacritty (`alacritty/alacritty`):** Christian Duerr's maintainer rejections/issues on BiDi and shaping (GPU grid performance & scope arguments).
7. **Konsole (`KDE/konsole`) & `mlterm` & `iTerm2` & `xterm.js`:** How early BiDi implementations work, where they fail on modern cursor-addressed TUIs, and why `xterm.js#701` has remained open for years.
8. **GNU Emacs (`Eli Zaretskii`) vs `Vim` Arabic mode:** Why Emacs succeeded at full native interactive BiDi inside a text editor while terminal emulators struggle — and what the exact structural difference is.
9. **`tmux` & GNU `screen`:** Why multiplexers cause catastrophic double-reordering, split-pane bleeding, and broken cursor math when combined with BiDi-aware terminals or apps.

---

### MODULE M3 — Prior-Art Wrappers, Hacks & Abandoned Attempts
**Save to:** `Bayan-RTL-Deep-Research/M3_prior_art_wrappers_and_abandoned_attempts.md`  
**Forensic audit (source code, issues, PRs, limitations — DO NOT copy code) of:**
1. `ofekbetzalel/claude-code-cli-rtl` (Hebrew/RTL CLI wrapper)
2. `MohammedSaud404/rtl-terminal` (Arabic terminal project)
3. `RustNegar/dosu` (Persian/RTL terminal tool)
4. `AmirAliManzar/WindowsTerminal-RTL` (Windows Terminal fork/patch)
5. `behdad/bicon` (Behdad Esfahbod's classic PTY-level BiDi console wrapper — why PTY interception broke modern TUIs, colors, and selection)
6. **Any additional GitHub repos, forks, PowerShell modules, Node/Python/Rust/Go CLI wrappers** discovered via rare-token search (`"CreatePseudoConsole" arabic OR rtl`, `"fribidi" terminal wrapper`, `"presentation forms" terminal`, `"claude code" rtl OR hebrew OR arabic`).
- **Deliverable:** Full comparison matrix (`Project | Layer Modified | BiDi Algorithm | Shaping Method | Interactive TUI? | Cursor Math? | Wrapping/Resize? | Copy/Paste? | How Far They Got | Where & Why They Stopped | Switching Value`).

---

### MODULE M4 — Cross-Script Investigation: Hebrew, Persian (Farsi) & Urdu
**Save to:** `Bayan-RTL-Deep-Research/M4_cross_script_hebrew_persian_urdu_ecosystems.md`  
**Goal:** Separate *BiDi grid problems* from *Arabic shaping problems* by comparing sister RTL scripts:
- **Hebrew (Pure BiDi, ZERO cursive shaping):** Collect real Hebrew developer discussions, GitHub issues, and tools. Prove which terminal failures happen **even with zero shaping** (cursor desync, line wrapping, ANSI escape splitting, mixed English/code/brackets, copy-paste, AI CLI tools like Claude Code / Codex in Hebrew).
- **Persian / Farsi (BiDi + Cursive Shaping + `ZWNJ` Half-Space `U+200C` + Extended Glyphs `پ چ ژ گ ی ک`):** Investigate how `ZWNJ` interacts with `wcwidth()`, terminal cells, HarfBuzz vs Presentation Forms, and what the Persian FOSS/Linux/Windows community built and abandoned.
- **Urdu / Syriac / Arabic Diacritics (`Harakat` / `Tashkeel`) & `Lam-Alef`:** Investigate `2 -> 1` cell compression (`Lam-Alef`), zero-width combining marks (`wcwidth == 0`), Nastaliq impossibility in fixed-cell grids, and font fallback breakage.
- **Deliverable:** Cross-script failure isolation matrix proving which problems are universal to ALL RTL scripts in VT100 grids vs script-specific.

---

### MODULE M5 — Top Experts, Maintainer Debates & Academic Papers Digest
**Save to:** `Bayan-RTL-Deep-Research/M5_expert_quotes_papers_and_mailing_lists.md`  
**Hunt specifically for:**
- **Verbatim or closely-cited technical positions (with exact URLs/dates)** from:
  - Egmont Koblinger, Behdad Esfahbod, Leonard Hecker, Dustin Howett, Mike Griese, Kovid Goyal, Wez Furlong, Mitchell Hashimoto, Christian Duerr, Nicholas Marriott, Eli Zaretskii, Roozbeh Pournader.
- **Academic papers, RFCs & technical reports:**
  - Papers on Unicode BiDi in fixed-width/monospace grids, Arabic shaping pipelines, HarfBuzz design papers (e.g., Behdad Esfahbod's *State of Text Rendering* 2009 & 2024!), terminal emulator architecture papers.
- **Mailing lists & deep engineering threads:**
  - `unicode@unicode.org`, `emacs-devel`, FreeDesktop `terminal-wg`, Hacker News / Lobste.rs threads discussing why terminal BiDi is still unsolved after 30+ years.
- **Deliverable:** Structured Expert Consensus & Disagreement Table (where experts agree vs where they fundamentally disagree, and why).

---

### MODULE M6 — Protocol Layer, Double-Processing & Capability Detection Trap
**Save to:** `Bayan-RTL-Deep-Research/M6_protocol_double_processing_and_capability_detection.md`  
**Deep technical analysis of:**
1. **ANSI / VT Sequence Interleaving:** What breaks when SGR colors (`\x1b[31m`), OSC 8 hyperlinks, cursor advances (`\x1b[<N>C`), erase (`\x1b[K`), and carriage returns (`\r`) intersect with BiDi reordering and shaping.
2. **The Double-Shaping & Double-Reordering Paradox:** Exact mechanics when an app shapes+reorders text AND the host terminal (VTE, Konsole, WezTerm, mlterm, WindowsTerminal-RTL) or `tmux` ALSO runs BiDi/shaping.
3. **Terminal Capability Detection Audit:** Evaluate every possible detection mechanism — `$TERM`, `$TERM_PROGRAM`, `$WT_SESSION`, `DA1/DA2`, `XTGETTCAP`, `DECRQM` (querying BiDi modes `CSI ? ... $ p` / `CSI 8 $ p`), cursor-position probing (`DSR`/`CPR`) — and document the exact failure mode / fragility of each.
4. **Unicode Presentation Forms (`U+FE70–U+FEFF`) Trade-offs:** Why Unicode Consortium discourages them, what they break (clipboard, search, accessibility/screen readers, font fallback, HarfBuzz double-shaping), and why terminal wrappers still resort to them.

---

### MODULE M7 — Why AI Coding Agents Get Stuck & Architecture Options Synthesis
**Save to:** `Bayan-RTL-Deep-Research/M7_why_ai_agents_fail_and_architecture_tradeoffs.md`  
**Deliver two high-signal syntheses:**
1. **Forensic Breakdown of Why AI Coding Agents Loop & Fail on Terminal RTL:**
   - The naive string-reversal fallacy (`reverse(shape(s))` vs stateful 2D VT protocol)
   - Zero pixel/visual feedback loop (unit tests green while screen renders gibberish)
   - `wcwidth` / `Lam-Alef` / combining mark / cursor-desync blindness
   - Whack-a-mole terminal matrix (fixing Windows Terminal breaks VTE/Alacritty/VS Code)
   - Scope drift (accidentally trying to build a terminal emulator inside a line filter)
2. **Evidence-Backed Comparison of 5 Materially Different Architectures** (for the local `AGY` agent to stress-test against `C:\dev\bayan`'s actual code):
   - **Option A:** Stream-level ANSI/line transformer (current `bayan` design — define its exact hard theoretical ceiling)
   - **Option B:** Stateful VT parser + Virtual 2D Screen Buffer (Shadow Grid)
   - **Option C:** Decoupled Static/Block/Transcript Renderer (full UAX #9 + shaping on owned surfaces only)
   - **Option D:** Terminal-Emulator Ownership (contributing to Windows Terminal / adopting WezTerm / fork / custom renderer)
   - **Option E:** Explicit Split-Guarantee Architecture (high-correctness owned TUI/transcript renderer + honest, fail-safe, capability-aware ConPTY wrapper that bypasses full-screen TUIs)

---

## 4. FINAL HANDOFF DOCUMENT (SAVE TO GOOGLE DRIVE)

After completing `M1`–`M7`, create **`Bayan-RTL-Deep-Research/00_MASTER_INDEX_AND_SYNTHESIS.md`** containing:
1. Executive answer to the Central Question (with confidence labels).
2. The Sieve Table: `Mainstream Myth | Rare-Token Reality | Primary Proof URL`.
3. Top 10–15 Rare Tokens discovered across `M1`–`M7` (each with Provenance, Mechanism, and Switching Value).
4. Explicit list of **Open Questions that ONLY the local `AGY` coding agent can verify** by auditing `C:\dev\bayan` and running live Windows Terminal / ConPTY experiments (`EXP-001`..`EXP-014`).
5. Complete bibliography of primary sources (URLs, issue numbers, papers, maintainer names).
