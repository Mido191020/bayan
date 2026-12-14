# BAYAN COMPETITIVE LANDSCAPE & MARKET MOAT REPORT

**Date:** 2026-12-14  
**Database:** `C:\dev\_research\competitor_db\competitors.db` (18 projects, 195 capability checks, 25 lessons, 7 user reviews)  
**Cloned Repos Audited:** 12 repositories in `C:\dev\_research\competitor_repos\`  
**Target Baseline:** `bayan` v0.4.0 (`C:\dev\bayan` — kept strictly read-only)

---

## 1. EXECUTIVE VERDICT: IS `bayan` JUST ANOTHER WRAPPER?

**No — `bayan` occupies a completely uncontested, high-value wedge on Windows.**

After cloning and code-auditing 12 competing repositories:
1. **The Windows Terminal / VS Code / PowerShell ecosystem is STILL broken natively.** `microsoft/terminal#538` (open since 2019, updated 2026-08-28) and `PowerShell/PSReadLine#5166` (open) confirm stock Windows Terminal and PowerShell still ship zero RTL/BiDi support.
2. **Every serious competitor forces a painful switching cost:**
   - **`mirbehnam/RtlTerminal`** (107★, ~878 downloads): Requires abandoning Windows Terminal / VS Code for a heavy `.NET 10` WPF GUI app, uses a custom ~190-line BiDi heuristic (`SmartRtl.cs:138-334`) instead of full UAX #9, and lacks ConPTY Job Objects (`ConPtySession.cs:287`).
   - **`AmirAliManzar/WindowsTerminal-RTL`** (57★, 670+ downloads) & **`yousef0688/OpenConsole-Arabic-Terminal`** (5★): Real C++ DirectWrite/AtlasEngine engineering, **but** require patching signed `WindowsApps` binaries or running unsigned out-of-tree C++ forks that break on Microsoft Store updates.
   - **`omarallsharkawy/RTL-Terminal` (Twitty v4.2.0)** (2★): Serious Rust + WGPU + Cosmic-Text GUI emulator (AGPL-3.0), but asks users to switch terminal emulators entirely.
   - **`RustNegar/dosu`** (17★): Uses `NoopShaper` (`src/main.rs:17` — does NOT shape Arabic!), uses a Shadow Grid (vulnerable to `?2026h` + `CUU`/`ED` drift), and ships **zero Windows binaries**.
   - **`Har2yQn78/rtlwrap`** (3★): **Fails to compile on Windows** (`internal/wrap/wrap.go:41: undefined: syscall.SIGWINCH`) and documents Lam-Alef cursor drift (`internal/shape/shape.go:45-52`).
   - **`danielben3/agy-rtl`** (0★): Targets Antigravity CLI (`agy`), **but** has zero Arabic shaping and uses `stdio: 'pipe'` (`src/runner/agyProcess.ts:84`) instead of ConPTY.
   - **`Muhammad-Ayman/vscode-arabic-terminal-extension`** (3★): **5/5 AI Slop** — `shapeAndBidi(text)` is literally a no-op (`src/webview/renderer.js:31-34`).

**`bayan` is the ONLY zero-dependency, single-binary Windows ConPTY wrapper + owned Markdown renderer** that:
- Works **inside** the user's existing Windows Terminal, PowerShell, or VS Code integrated terminal without replacing their terminal or patching `WindowsApps`.
- Combines **true UAX #9** + **Arabic/Persian/Urdu/Lam-Alef shaping** + **Option E `?1049h`/`?2026h` bypass** + **Win32 Job Object lifecycle** + **lossless Layer-0 logical clipboard (`Ctrl+Y`)** + **`bayan doctor` OpenType `cmap` font diagnostics**.

---

## 2. SIDE-BY-SIDE FEATURE & ENGINEERING MATRIX

| Feature | bicon (behdad) | RtlTerminal (mirbehnam) | WindowsTerminal-RTL (AmirAliManzar) | dosu (RustNegar) | OpenConsole-Arabic-Terminal (yousef0688) | rtlwrap (Har2yQn78) | vscode-arabic-terminal-extension (Muhammad-Ayman) | Twitty / RTL-Terminal (omarallsharkawy) | bayan (v0.4.0) | agy-rtl (danielben3) |
|---|---|---|---|---|---|---|---|---|---|---|
| `uax9` | PASS | PARTIAL | PASS | PARTIAL | PASS | PASS | BROKEN | PASS | PASS | PASS |
| `lam_alef` | PASS | PASS | PASS | MISSING | PASS | BROKEN | BROKEN | PASS | PASS | MISSING |
| `persian_zwnj` | PARTIAL | PASS | PASS | MISSING | PASS | PARTIAL | BROKEN | PASS | PASS | MISSING |
| `urdu` | PARTIAL | PASS | PASS | MISSING | PASS | MISSING | BROKEN | PASS | PASS | MISSING |
| `hebrew` | PASS | PASS | PASS | PARTIAL | PASS | PASS | BROKEN | PASS | PASS | PASS |
| `alt_screen_1049h` | BROKEN | PASS | PASS | PASS | PASS | PARTIAL | BROKEN | PASS | PASS | BROKEN |
| `inline_redraw_2026h` | BROKEN | PASS | PASS | BROKEN | PASS | BROKEN | BROKEN | PASS | PASS | BROKEN |
| `conpty_job_object` | MISSING | MISSING | PASS | MISSING | PASS | BROKEN | MISSING | PARTIAL | PASS | MISSING |
| `ctrl_y_arabic101` | MISSING | N/A | N/A | MISSING | N/A | MISSING | MISSING | N/A | PASS | MISSING |
| `logical_clipboard` | BROKEN | PASS | PASS | N/A | PASS | BROKEN | N/A | PASS | PASS | N/A |
| `osc8_links` | BROKEN | PASS | PASS | PARTIAL | PASS | BROKEN | MISSING | PASS | PASS | PARTIAL |
| `osc52_filter` | MISSING | MISSING | PASS | MISSING | N/A | MISSING | MISSING | PASS | PASS | MISSING |
| `git_diff_tables` | MISSING | PARTIAL | PARTIAL | MISSING | PARTIAL | MISSING | MISSING | PARTIAL | PASS | MISSING |
| `zero_deps` | MISSING | MISSING | MISSING | PARTIAL | MISSING | MISSING | PARTIAL | MISSING | PASS | MISSING |
| `distribution` | PARTIAL | PASS | PARTIAL | PARTIAL | PARTIAL | MISSING | PARTIAL | PARTIAL | PARTIAL | PARTIAL |

---

## 3. AI-SLOP VS. REAL-ENGINEERING RANKING (0 = PURE ENGINEERING, 5 = PURE SLOP)

| Rank | Project | Lang | Stars | Arch | Slop Score (0-5) | Key Code Evidence |
|---|---|---|---|---|---|---|
| 1 | [bicon (behdad)](https://github.com/behdad/bicon) | C | 204 | `stream_filter` | **0/5** | Classic Linux C PTY wrapper (204★) by Behdad Esfahbod |
| 2 | [WindowsTerminal-RTL (AmirAliManzar)](https://github.com/AmirAliManzar/WindowsTerminal-RTL) | C++ | 57 | `renderer_patch` | **0/5** | Pure C++ engineering (0/5 slop) |
| 3 | [OpenConsole-Arabic-Terminal (yousef0688)](https://github.com/yousef0688/OpenConsole-Arabic-Terminal) | C++ | 5 | `renderer_patch` | **0/5** | Impressive C++ OpenConsole fork (0/5 slop) with AtlasEngine Arabic/Hebrew RTL, IconFont fallback for Nerd Fonts, auto-visual mode for claude |
| 4 | [Twitty / RTL-Terminal (omarallsharkawy)](https://github.com/omarallsharkawy/RTL-Terminal) | Rust | 2 | `gui_emulator` | **0/5** | Serious Rust + WGPU + Cosmic-Text + alacritty_terminal native GUI emulator (0/5 slop) |
| 5 | [bayan (v0.4.0)](https://github.com/Mido191020/bayan) | Go | 0 | `stream_filter` | **0/5** | Reference baseline: Option E split-guarantee ConPTY wrapper + owned Markdown renderer; zero external runtime deps, 100-case adversarial corpus + 2D VT harness |
| 6 | [RtlTerminal (mirbehnam)](https://github.com/mirbehnam/RtlTerminal) | C# | 107 | `gui_emulator` | **1/5** | Strongest active Windows GUI competitor (107★, ~878 downloads on v1 |
| 7 | [dosu (RustNegar)](https://github.com/RustNegar/dosu) | Rust | 17 | `shadow_grid` | **1/5** | Clean Rust CLI wrapper (17★, ~183 Linux/macOS downloads) using dosu-core Shadow Grid (vte -> Grid -> reorder_grid -> Renderer) |
| 8 | [ClaudeCode-arabic (Abo-Eyad)](https://github.com/Abo-Eyad/ClaudeCode-arabic) | TypeScript | 5 | `stream_filter` | **1/5** | Claude Code plugin adding Arabic /config menu localization + terminal auto-detection (visual RTL vs native BiDi) |
| 9 | [RTLens (hesamkaveh)](https://github.com/hesamkaveh/RTLens) | Rust | 4 | `unknown` | **1/5** | Clever Tauri hotkey overlay HUD (0-1 slop) that fixes Persian/BiDi terminal selections & tables on demand, plus attaches to Antigravity's Electron window via Chrome DevTools Protocol (DevToolsActivePort) |
| 10 | [rtl-terminal (MohammedSaud404)](https://github.com/MohammedSaud404/rtl-terminal) | TypeScript | 4 | `stream_filter` | **1/5** | Claude Code plugin ( |
| 11 | [rtlwrap (Har2yQn78)](https://github.com/Har2yQn78/rtlwrap) | Go | 3 | `shadow_grid` | **2/5** | Go PTY wrapper using creack/pty (Unix-only; FAILS TO BUILD on Windows: syscall |
| 12 | [agy-rtl (danielben3)](https://github.com/danielben3/agy-rtl) | TypeScript | 0 | `stream_filter` | **2/5** | Node/TS CLI wrapper for Google Antigravity CLI (agy) |
| 13 | [vscode-arabic-terminal-extension (Muhammad-Ayman)](https://github.com/Muhammad-Ayman/vscode-arabic-terminal-extension) | JavaScript | 3 | `xterm_addon` | **5/5** | 5/5 AI Slop / Broken Claim: Literally replaced shapeAndBidi(text) with a no-op returning text unchanged after removing deps! Fake PS> prompt in WebView |

---

## 4. TOP 5 LESSONS TO ADOPT / STEAL FOR `bayan` v0.5.0+

1. **AI-Agent "Words Mode" (`BidiMode=3`) for Inline Text Boxes** *(from `yousef0688/OpenConsole-Arabic-Terminal`, commit `b810f1b`)*:
   When coding agents (`opencode`, `pi`, `claude`) redraw an input box while typing, full-line BiDi reordering makes words jump around on every keystroke. Offering a `--bidi-mode=words` option (shape each Arabic word RTL while preserving word order) solves live typing stability.
2. **AI-Agent Onboarding & `doctor` UX + WinGet** *(from `mirbehnam/RtlTerminal`, `Features/AI/DoctorService.cs`, `.github/workflows/winget.yml`)*:
   `RtlTerminal` got 878+ downloads by packaging a frictionless installer (`winget` + Setup.exe) and an AI-agent centric UX (detecting Claude/Codex/Aider/Antigravity). Adding a **`winget` + `scoop` manifest** for `bayan` will eliminate distribution friction.
3. **3-Leg Wire Tap Debugging (`BAYAN_DEBUG_DIR`)** *(from `RustNegar/dosu`, `src/main.rs:24-80`)*:
   Dumping `child_to_bayan.log`, `bayan_to_child.log`, and `bayan_to_terminal.log` makes diagnosing ConPTY/AI-CLI sequence bugs 10x faster for users filing GitHub issues.
4. **Soft-Wrapped Table Header Unwelding** *(from `hesamkaveh/RTLens`, commit `ca4a299`)*:
   When terminal output soft-wraps box-drawing table headers, unwelding segmented rules before `TransformStructuredLine` keeps Markdown/SQL tables intact.
5. **Zero-Friction AI CLI Hook/Plugin Channels** *(from `MohammedSaud404/rtl-terminal`, `.claude-plugin/plugin.json`)*:
   Shipping thin wrapper shims (`bayan init claude`, `bayan init agy`, `bayan init pwsh`) meets developers inside their existing AI CLI workflow.

---

## 5. `bayan`'S DEFENSIBLE MOAT & STRATEGIC WEDGE

- **Wedge:** *"Keep Windows Terminal & VS Code. Fix Arabic/Persian/Urdu & AI CLIs in 1 binary (`winget install bayan`)."*
- **Why Competitors Can't Easily Copy Option E:**
  - GUI emulators (`RtlTerminal`, `Twitty`) and `WindowsApps` forks (`WindowsTerminal-RTL`, `OpenConsole-Arabic-Terminal`) are trapped in **high switching cost** or **Microsoft Store signature walls**.
  - Naive wrappers (`rtlwrap`, `dosu`, `agy-rtl`, `bicon`) are trapped in **Shadow Grid drift** (`?2026h`+`CUU`/`ED`), **Unix-only PTYs**, or **missing shaping**.
- **Immediate `v0.5.0` Priorities:**
  1. Ship `winget` & `scoop` packages + signed release binaries.
  2. Add `BAYAN_DEBUG_DIR` 3-leg ConPTY wire tap for effortless bug reports.
  3. Add `bayan init pwsh` / `claude` / `agy` one-command shell/agent integration (with recursion guard, avoiding `dosu#6`).
  4. Evaluate `BidiMode=words` for live agent input boxes.
