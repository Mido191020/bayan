# AUTONOMOUS R&D MISSION: FIRST-PRINCIPLES ANALYSIS OF ARABIC TEXT IN TERMINALS

**Target Repository:** `C:\dev\bayan`  
**Output Directory:** `C:\dev\bayan\_research\arabic_terminal_rd\`  
**Execution Mode:** FULLY AUTONOMOUS (Zero-Approval Loop)  
**Methodology:** Rare Token Discovery Method + Multi-Cycle Deep Search  

---

## 0. OPERATING DIRECTIVES (READ BEFORE DOING ANYTHING)

You are operating in **Unattended Autonomous R&D Mode**. The user is studying and will NOT respond, approve steps, or answer clarifying questions.

### Hard Rules
1. **DO NOT WAIT FOR APPROVAL.** Proceed seamlessly from Phase 0 through all Research Cycles until every deliverable in Section 5 is complete and verified.
2. **NO CODE SLOP / NO FOLDER REORGANIZATION.** Do **NOT** refactor, rename, or reorganize existing source files in `C:\dev\bayan`. You are strictly in **Read-Only mode** on existing source code and **Write-Only mode** inside `C:\dev\bayan\_research\arabic_terminal_rd\`.
3. **BANNED SOURCES (ZERO SEO FLUFF).** Do NOT cite Medium blogs, Dev.to summaries, generic StackOverflow answers, or surface-level tutorials. Every claim MUST trace to a **Primary Source**:
   - Unicode Technical Standards (UAX #9 BiDi, UAX #11 East Asian Width, UAX #29 Grapheme Clusters, Arabic Shaping `ArabicShaping.txt`)
   - Terminal specs & proposals (ECMA-48, VT100/VT520, Egmont Koblinger's *BiDi in Terminal Emulators* specification)
   - Actual source code, GitHub Issues, PRs, and architectural postmortems of: `VTE`, `Windows Terminal / ConPTY`, `WezTerm`, `Kitty`, `Alacritty`, `Konsole`, `mlterm`, `bicon`, `FriBidi`, `HarfBuzz`, `tmux`, `Bubble Tea / Lipgloss / go-runewidth`
4. **PROVENANCE OR DELETE.** If you cannot cite the exact file, commit, spec section, issue number, or maintainer comment backing a claim, mark it `[UNVERIFIED]` or discard it.
5. **SELF-EDITING SCRATCHPAD.** After EVERY cycle, rewrite `_research\arabic_terminal_rd\scratchpad.md` to prune dead ends, inject newly discovered primary leads, and log contradictions.

---

## 1. CORE RESEARCH QUESTIONS

Your mission is to answer these five questions from **first principles**, uncovering hidden mechanics ("Rare Tokens") that mainstream developers and AI agents miss:

1. **Why do almost all attempts to render/handle Arabic text in terminals fail?**
2. **Why is this problem fundamentally complex?** (Break down the exact mathematical, architectural, and protocol-level collisions between the VT100 cell-grid model and the Arabic script.)
3. **What have people tried before, and where exactly did each approach break?** (Forensic postmortem of historical and modern implementations.)
4. **Why do AI coding agents specifically get stuck and loop endlessly when trying to solve this?** (Identify the exact blind spots, feedback-loop failures, and architectural traps.)
5. **What is the exact R&D roadmap for `C:\dev\bayan`?** (Based on what `bayan` currently does vs. the hard physical/protocol limits discovered, what is actually solvable, what is impossible without terminal cooperation, and what is the optimal architecture?)

---

## 2. PHASE 0: LOCAL WORKSPACE AUDIT & SEED MAPPING

Before running any external searches, execute the following steps:

### Step 0.1: Audit `C:\dev\bayan`
Inspect the repository thoroughly:
- Read `README.md`, `go.mod`, all `.go` files, tests, and any existing docs/issues.
- Document in `scratchpad.md`:
  - What `bayan` is currently trying to solve (CLI wrapper? TUI library? Pipe filter? Shaping/BiDi engine?).
  - Current dependencies (e.g., `go-runewidth`, `lipgloss`, `bubbletea`, `fribidi`, custom shaping tables).
  - Every implicit assumption `bayan` makes about the host terminal, cursor width, ANSI escape codes, and BiDi reordering.

### Step 0.2: Initialize Source Matrix
Populate your search topology in `scratchpad.md` using these high-signal layers:

| Source Layer | Exact Targets | Expected Signal |
| :--- | :--- | :--- |
| **Standards & Specs** | Unicode UAX #9 (BiDi), UAX #29 (Grapheme), ECMA-48, Egmont Koblinger's `terminal-wg` BiDi spec | Exact rules for implicit vs. explicit mode, shaping, and cell-grid invariants |
| **Terminal Emulators (Code & Issues)** | `GNOME/vte`, `microsoft/terminal` (ConPTY/AtlasEngine), `wez/wezterm`, `kovidgoyal/kitty`, `alacritty/alacritty`, `KDE/konsole`, `arakiken/mlterm` | Maintainer rejections, architectural blockers, shaping/BiDi regressions, performance/grid tradeoffs |
| **Legacy & Wrapper Attempts** | `behdad/bicon`, `fribidi/fribidi`, `tmux/tmux`, `ncurses` | Why PTY wrappers and naive pipe filters break interactive TUIs, cursor math, and line wrapping |
| **Go / TUI Ecosystem** | `charmbracelet/lipgloss`, `charmbracelet/bubbletea`, `mattn/go-runewidth`, `rivo/uniseg` | How Go TUI frameworks calculate visual width and why Arabic ligatures/harakat break layout engines |

---

## 3. MULTI-CYCLE DEEP RESEARCH EXECUTION PLAN

Execute these cycles sequentially. **Do not rush.** Spend deep effort tracing primary issues, reading actual source code snippets, and resolving contradictions. Update `scratchpad.md` at the end of every cycle.

### CYCLE 1: First-Principles Collision (The VT100 Grid vs. Arabic Script)
Investigate and document the exact mechanical conflicts:
- **Fixed-Cell Grid vs. Proportional/Contextual Script:** How terminals map codepoints to `(row, col)` cells via `wcwidth()`, and why Arabic breaks the 1-codepoint-to-1-cell assumption.
- **Contextual Shaping & Ligatures:** Isolated, Initial, Medial, Final forms; `Lam-Alef` (ل + ا -> لا) reducing 2 logical codepoints into 1 visual glyph (and what that does to cursor column math, backspace, and text selection).
- **Combining Marks (Harakat / Tashkeel) & Zero-Width Characters:** How `wcwidth == 0` combining marks interact with terminal cell storage, overstriking, and font rendering engines (HarfBuzz vs. bitmap/legacy rasterizers).
- **BiDi (UAX #9) vs. Line Wrapping:** Why reordering must happen *after* line wrapping, yet wrapping depends on shaped visual width—creating a circular dependency when apps and terminals disagree on who owns wrapping.

### CYCLE 2: The Graveyard of Prior Art (Forensic Postmortem)
Analyze at least **7 concrete implementations** and document their exact architecture, what they got right, and their **Switching Value** (the exact condition where they break):
1. **Egmont Koblinger's Spec & GNOME VTE:** Explicit vs. Implicit BiDi mode, `CSI 8 l` / `DECSM`, why it's considered the gold standard spec, and why adoption stalled across other terminals.
2. **Windows Terminal / ConPTY:** How Windows' legacy console APIs, ConPTY translation layer, and DirectWrite/AtlasEngine handle (or mangle) Arabic shaping and BiDi.
3. **WezTerm & Kitty:** How modern GPU-accelerated terminals with HarfBuzz shaping handle Arabic, and why Kovid Goyal (Kitty) took specific architectural stances on BiDi/RTL.
4. **Alacritty:** Why Alacritty historically rejected BiDi/shaping (search actual GitHub issues/PRs and maintainer comments).
5. **Konsole & mlterm:** How they implemented BiDi/shaping years ago, and what edge cases still break in TUIs (e.g., `vim`, `htop`, `tmux`).
6. **BiCon (`behdad/bicon`):** How PTY-level interception works, and why it breaks modern cursor-addressed TUIs, ANSI colors, and copy-paste.
7. **Terminal Multiplexers (`tmux`, `screen`):** Why running an Arabic-aware app inside `tmux` inside an Arabic-aware terminal causes catastrophic double-reordering or corrupted panes.

### CYCLE 3: The Protocol, ANSI, and Double-Processing Trap
Deep-dive into the invisible layer between the CLI app and the screen:
- **ANSI Escape Sequences (SGR colors, hyperlinks, cursor movement):** What happens when you pass a string containing `\x1b[31m...\x1b[0m` through a BiDi/shaping algorithm? (Reversing escape sequences, splitting color spans across RTL/LTR runs, resetting styles).
- **The Double-Shaping & Double-Reordering Paradox:** If `bayan` shapes and reverses Arabic in software, and the user runs it in Windows Terminal, Konsole, or GNOME Terminal (which *also* does BiDi/shaping), the text gets reversed *back* to backwards gibberish or shaped twice.
- **Terminal Capability Detection:** Is there a reliable, non-fragile way to detect whether the host terminal supports BiDi/shaping (e.g., `$TERM`, `$WT_SESSION`, `XTGETTCAP`, `DA1/DA2`, `CSI` queries, or environment heuristics)? What are the failure modes of each detection method?
- **Copy-Paste & Accessibility Corruption:** Why replacing logical Arabic Unicode characters with Unicode Presentation Forms-B (`U+FE70–U+FEFF`) destroys searchability, clipboard copy-paste, and screen readers.

### CYCLE 4: Why AI Coding Agents Get Stuck on This Problem
Conduct a root-cause analysis of why LLMs/Agents repeatedly fail when asked to "fix Arabic in the terminal":
- **The Naive String-Manipulation Fallacy:** Agents treat terminal output as a static string problem (`reverse(shape(text))`) instead of a stateful, interactive 2D grid protocol problem.
- **Zero Visual Feedback Loop:** Agents run `go test` or read stdout bytes, which look "correct" in UTF-8 logical order or Presentation Forms, completely blind to how the host terminal's font rasterizer and BiDi engine actually paint the pixels.
- **The TUI Framework Impedance Mismatch:** Agents try to patch `lipgloss` / `bubbletea` / `fmt.Printf` without realizing the underlying layout engine measures width using `go-runewidth` before shaping, causing broken borders, misaligned tables, and overlapping boxes.
- **The Whack-a-Mole Terminal Matrix:** Fixing rendering on Windows Terminal breaks it on Alacritty/macOS Terminal/VS Code Integrated Terminal, causing agents to oscillate endlessly between contradictory hacks.

### CYCLE 5: Deep Audit of `C:\dev\bayan` Against Rare-Token Findings
Map everything discovered in Cycles 1–4 directly onto `C:\dev\bayan`:
- List every current architectural assumption in `bayan` that will break under real-world conditions.
- Identify which parts of `bayan` are **genuinely solvable** at the application layer vs. which parts are **fundamentally impossible** without terminal emulator support.
- Identify the exact **Switching Values** (e.g., plain stdout pipe vs. interactive TUI vs. mixed Arabic/English + ANSI codes vs. `tmux`).

### CYCLE 6: R&D Architecture & Falsifiable Engineering Plan for `bayan`
Design a concrete, evidence-backed R&D plan for `C:\dev\bayan`:
- **Architecture Decision Records (ADRs):** Compare 2–3 viable architectural paths (e.g., Terminal-Aware Adaptive Pipeline vs. Strict Explicit-Mode Emulation vs. Presentation-Form Fallback with Capability Matrix).
- **Terminal Compatibility Matrix:** Define exact behavior profiles for Windows Terminal, VS Code Terminal, Alacritty, Kitty, WezTerm, GNOME Terminal/VTE, macOS Terminal/iTerm2, and `tmux`.
- **Automated Verification & Test Harness Design:** How can `bayan` be tested deterministically (golden byte tests, ANSI-preserving BiDi property tests, PTY harness, headless terminal emulator snapshots)?
- **Phased Implementation Roadmap:** Break the future work into small, self-contained, testable milestones (no code written yet—pure engineering design).

---

## 4. MANDATORY TEMPLATES

### A. Scratchpad Template (`_research\arabic_terminal_rd\scratchpad.md`)
Rewrite this file after every cycle:

```markdown
# Scratchpad: Arabic Text in Terminals & Bayan R&D
_Last rewritten: YYYY-MM-DD, Cycle N_

## Core Question
Why do attempts to solve Arabic text in terminals fail, and what is the first-principles architecture for `C:\dev\bayan`?

## Phase 0: Local Audit & Search Topology
- **Bayan Current State Summary:** ...
- **Initial Seeds:** ...
- **Source Matrix:** ...

## Current Priorities
1. <Highest-signal lead to investigate next>

## Deprioritized Leads (and Why)
- <Lead> — <SEO fluff / dead end / low signal>

## New Seeds Injected This Cycle
- <Exact GitHub issue / spec section / maintainer / repo>

## Working Hypotheses & Contradictions
- H1: <Claim> — evidence for / against
- Contradiction: <Source A says X, Source B says Y -> exact boundary condition?>

## Next Action (Exactly One)
<The single file, spec, issue, or repo to trace next>
```

### B. Final Dossier Template (`_research\arabic_terminal_rd\rare_token_arabic_terminal.md`)
Produce this file after Cycle 5:

```markdown
---
title: "Rare Token Dossier: Arabic Text in Terminals"
type: rare-token-research
date: YYYY-MM-DD
cycles: N
status: complete
tags: [rare-tokens, terminals, arabic, bidi, unicode, bayan]
---

# Rare Token Dossier: Arabic Text in Terminals

## Phase 0: Seed Mapping & Search Topology
- **Core Question:** ...
- **Initial Seeds:** ...
- **Source Matrix:** ...

## 1. Executive Summary
- 5 counter-intuitive, evidence-backed conclusions.

## 2. The Sieve: Mainstream Consensus vs. Rare-Token Reality
| Problem | Mainstream Consensus (The Trap) | Rare-Token Reality | Primary Proof Source |
| :--- | :--- | :--- | :--- |

## 3. Rare Tokens Found (With Provenance & Cycle Trail)
### Rare Token 1: <Title>
- **Provenance:** <Author, Year, Spec/Issue/Repo URL or File Path>
- **Root Source / Independence:** ...
- **Mechanism / Reality:** ...
- **Switching Value (When This Breaks/Flips):** ...
- **Why Mainstream (and AI Agents) Get It Wrong:** ...

(Repeat for all major Rare Tokens discovered — aim for 8–12 distinct, high-signal Rare Tokens.)

## 4. Deep Mechanics, Edge Cases & Resolved Contradictions
- Causal chain / ASCII architecture diagram of the Terminal Rendering Pipeline.
- Explicit resolution of competing claims (e.g., Presentation Forms vs. Logical Unicode, App-side BiDi vs. Terminal-side BiDi).

## 5. Why AI Agents Get Stuck (Forensic Breakdown)
- Exact failure modes and feedback-loop traps.

## 6. Primary References
- **Must study:** <Primary specs, GitHub issues, source files>
- **Avoid:** <Shallow SEO tropes, debunked myths>
```

---

## 5. FINAL DELIVERABLES & DEFINITION OF DONE

You are NOT done until all four of the following files exist inside `C:\dev\bayan\_research\arabic_terminal_rd\` and pass every quality check:

1. `scratchpad.md` — Showing the full evolution across Cycles 0–6.
2. `rare_token_arabic_terminal.md` — The complete Rare Token Dossier following Template B.
3. `bayan_gap_audit.md` — Line-by-line / module-by-module audit of `C:\dev\bayan` against the discovered Rare Tokens.
4. `bayan_rnd_plan.md` — The concrete Architecture Decision Records (ADRs), Terminal Compatibility Matrix, Test Harness Design, and Phased Engineering Roadmap.

### Final Self-Check Before Stopping
- [ ] Did I inspect `C:\dev\bayan` completely without modifying any existing source files?
- [ ] Are all claims backed by primary sources (specs, issues, repos, maintainer quotes) rather than generic blog posts?
- [ ] Did I explicitly address `Lam-Alef`, `Harakat`, `wcwidth`, `ANSI escape codes`, `Double-Reordering`, `tmux`, and `AI Agent failure modes`?
- [ ] Is `bayan_rnd_plan.md` falsifiable, concrete, and directly actionable?

**BEGIN PHASE 0 IMMEDIATELY.**