# GEMINI WEB PHASE 4 MISSION: AI CODING CLIs, INLINE-REDRAWING TUIs, BOX-DRAWING, CLIPBOARD & PURE-GO PERFORMANCE

**Purpose:** Phase 4 (Real-World AI-CLI & Production Edge-Case Lab) for `Mido191020/bayan`  
**Prerequisite:** Do **NOT** repeat Phases 1–3 (`M1`–`M7`, `W1`–`W6`, `D1`–`D5`). This mission focuses specifically on **`bayan`'s #1 real-world battlefield**: wrapping modern streaming **AI coding CLIs** (`Claude Code`, `OpenAI Codex CLI`, `Gemini CLI`, `OpenCode`, `Aider`, `AGY`) and developer tools (`git diff`, `tree`, Markdown tables, progress bars) inside Windows Terminal + ConPTY.  
**Target Output Destination:** Save all 5 modules + index into a Google Drive folder named **`Bayan-RTL-Phase4-AI-CLIs-And-Edge-Cases/`** and bundle all raw `.md` files into **`Bayan-RTL-Phase4-AI-CLIs-And-Edge-Cases.zip`** ready to unzip into `C:\dev\_research\gemini_web_phase4_ai_clis\`.  
**Language:** English  
**Maximum-Depth Directive:** Do NOT cut corners or summarize high-level concepts. Trace exact ANSI/VT sequences, real open-source repository files/issues, exact edge cases, and concrete Go 1.24 engineering designs.

---

## DELIVERABLE STRUCTURE (Google Drive: `Bayan-RTL-Phase4-AI-CLIs-And-Edge-Cases/`)

```text
Google Drive/Bayan-RTL-Phase4-AI-CLIs-And-Edge-Cases/
  00_PHASE4_INDEX_AND_SYNTHESIS.md
  E1_ai_coding_clis_rendering_architecture_audit.md
  E2_inline_redraw_tuis_cuu_ed_and_sync_output.md
  E3_markdown_tables_git_diff_and_box_drawing_rtl.md
  E4_clipboard_osc52_win32_and_selection_forensics.md
  E5_pure_go_stream_performance_dos_and_fuzzing.md
```

---

## MODULE E1 — Forensic Rendering Audit of 6 Major AI Coding CLIs
**Save to:** `Bayan-RTL-Phase4-AI-CLIs-And-Edge-Cases/E1_ai_coding_clis_rendering_architecture_audit.md`  
**Audit the actual rendering pipelines & RTL/Arabic/Hebrew GitHub issues of:**
1. **Claude Code** (`anthropics/claude-code` — `Ink` / React-in-terminal)
2. **OpenAI Codex CLI** (`openai/codex` — `Ratatui` / Rust inline viewport)
3. **Gemini CLI** (`google-gemini/gemini-cli` — `Ink` + RTL PRs like `#25243` / `#25478`)
4. **OpenCode** (`opencode-ai/opencode` / `sst/opencode` — `Bubble Tea` / Go or SolidJS TUI)
5. **Aider** (`Aider-AI/aider` — Python `Rich` + `prompt_toolkit`)
6. **Charmbracelet `Bubble Tea v2` / `Ultraviolet` / `Lipgloss`** (used by modern Go CLIs)

For each CLI, document with primary source citations:
- Main screen inline viewport vs alternate screen (`?1049h`)?
- Exact ANSI sequences emitted during token streaming, spinners, tool-call boxes, and prompt editing?
- Known RTL/Arabic/Hebrew bugs, PRs, and maintainer stances?
- What happens when `bayan run <cli>` wraps it via ConPTY?

---

## MODULE E2 — The Inline-Redrawing TUI Problem (`CSI A` / `CSI J` / `\r` / `?2026h`)
**Save to:** `Bayan-RTL-Phase4-AI-CLIs-And-Edge-Cases/E2_inline_redraw_tuis_cuu_ed_and_sync_output.md`  
**Why This Is Critical:** Modern AI CLIs (`Claude Code`, `Codex`, `npm`, `cargo`, `docker`) often do **NOT** use alternate screen (`?1049h`). Instead, they stay on the main buffer and emit **inline viewport redraws** (`\x1b[?2026h` Begin Synchronized Update → `\x1b[<N>A` Cursor Up → `\x1b[0J` Erase to End of Display → redraw N lines → `\x1b[?2026l`).
Investigate:
1. Exact failure mechanics when a line-buffered stream transformer (`bayan`) transforms lines inside an inline-redraw frame (line-count drift, wrapped-line miscalculation causing `CSI <N> A` to erase the wrong scrollback rows!).
2. How `Synchronized Output` (`DEC private mode ?2026`, `BSU`/`ESU`) works in Windows Terminal, WezTerm, Kitty, Ghostty, and `tmux` — and how `bayan`'s `StreamFilter` can use `?2026h/l` + `CUU`/`ED` heuristics to distinguish append-only prose from live inline-redraw frames!
3. Concrete state-machine strategy for handling inline-redraw frames safely without corrupting scrollback.

---

## MODULE E3 — Box-Drawing Borders, `git diff`, Markdown Tables & Tree Views in RTL
**Save to:** `Bayan-RTL-Phase4-AI-CLIs-And-Edge-Cases/E3_markdown_tables_git_diff_and_box_drawing_rtl.md`  
**Deep Dive into Developer Visual Structures:**
1. **Box-Drawing Characters (`U+2500–U+257F`: `─ │ ┌ ┐ └ ┘ ╭ ╮ ╰ ╯ ├ ┤`):** Why UAX #9 treats box-drawing chars as `ON` (Other Neutral), causing right borders `│` to jump to the wrong side of mixed Arabic/English table cells!
2. **Exact Segment-Isolated Table & Box Algorithm:** How to split a line on box-drawing structural delimiters (`│`, `┃`, `║`, `|`), apply BiDi/shaping **strictly inside each cell**, and pad each cell accurately accounting for `Lam-Alef` (`2 -> 1` collapse) and zero-width `Harakat` so vertical borders stay 100% laser-straight!
3. **`git diff` & Unified Diffs (`+`, `-`, `@@ -12,4 +12,5 @@`):** Why diff markers jump to the right side of Arabic lines and how to pin diff gutters strictly LTR while rendering Arabic line payloads cleanly.
4. **Tree Views (`├──`, `└──`) & Progress Bars (`███░░░ 45%`):** Exact isolation rules so tree hierarchy and progress bars never mirror backwards.

---

## MODULE E4 — Clipboard, Selection & Accessibility Forensics (`CF_UNICODETEXT`, `OSC 52`, `UIAutomation`)
**Save to:** `Bayan-RTL-Phase4-AI-CLIs-And-Edge-Cases/E4_clipboard_osc52_win32_and_selection_forensics.md`  
**Deep Dive:**
1. **Win32 Clipboard (`OpenClipboard`, `SetClipboardData(CF_UNICODETEXT)`):** Real-world failure modes in Windows (clipboard lock contention by Clipboard History / RDP / password managers requiring bounded retry loops, UTF-16LE NUL-termination, `GlobalAlloc(GMEM_MOVEABLE)` ownership rules so memory never leaks or double-frees).
2. **`OSC 52` (`\x1b]52;c;<base64>\x07`) Across Terminals & Multiplexers:** Exact support, payload size limits, security prompts, and `tmux` `set-clipboard` / DCS passthrough quirks across Windows Terminal, SSH, WSL, WezTerm, Kitty, Ghostty, and iTerm2.
3. **Lossless Logical Sanitization:** Exact pipeline to guarantee that any text copied via `bayan` (`Ctrl+Y`, `bayan last --copy`, TUI `c`/`1`–`9`) strips ANSI/OSC escapes and **never** leaks Presentation Forms (`U+FB50–U+FDFF`, `U+FE70–U+FEFF`) or synthetic padding spaces into the user's clipboard.

---

## MODULE E5 — Pure-Go 1.24 Stream Performance, Memory Safety & DoS-Proofing Playbook
**Save to:** `Bayan-RTL-Phase4-AI-CLIs-And-Edge-Cases/E5_pure_go_stream_performance_dos_and_fuzzing.md`  
**Goal:** Make `bayan`'s `StreamFilter` rock-solid under hostile/high-throughput terminal workloads (e.g., `cat 50MB.json`, `find /`, binary garbage accidentally `cat`-ed to terminal).
Specify:
1. **Bounded-Buffer DoS Protection:** What happens if a child process writes a 10 MB single line with no `\n` (minified JSON/JS) or binary garbage? Design an exact max-line-buffer cap + automatic raw-passthrough flush so `bayan` never OOMs or stalls streaming latency.
2. **Latency & Throughput Budget:** Target sub-millisecond per-line transform latency in pure Go (`CGO_ENABLED=0`), avoiding per-rune heap allocations, regex recompilation, and lock contention between ConPTY reader, resize watcher, and `Ctrl+Y` hotkey handler (`go test -race`).
3. **Differential & Property-Based Fuzzing Targets for Go 1.24 (`testing.F`):**
   - Exact invariants to assert in `FuzzStreamFilter`, `FuzzTransformANSILine`, `FuzzShaper`, and `FuzzLogicalClipboard`:
     - Zero panics on arbitrary byte slices & invalid UTF-8
     - Exact byte conservation in alt-screen bypass mode (`output == input`)
     - Non-Arabic pure-ASCII lines pass through with zero mutation (fast path!)
     - Idempotence (`Transform(Transform(x)) == Transform(x)`)
     - Arbitrary chunk-size invariance (`Write(all)` == `Write(1 byte at a time)`)

---

## FINAL HANDOFF (`00_PHASE4_INDEX_AND_SYNTHESIS.md`)
Synthesize the most critical discoveries from `E1`–`E5` (especially inline-redraw AI CLI handling and box-drawing cell isolation), and package all 6 `.md` files into **`Bayan-RTL-Phase4-AI-CLIs-And-Edge-Cases.zip`** in Google Drive.
