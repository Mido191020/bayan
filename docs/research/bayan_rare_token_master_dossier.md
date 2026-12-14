# Bayan — Complete Rare Token Discovery Master Dossier (2026)

**Date:** 2026-12-14  
**Scope:** Structural Gaps (Interactive AI CLIs, UAX #9 Conformance, Presentation Forms Limits), Full 2026 Competitive Landscape (12+ Active Projects), Strategic Path Stress Test (Path A / B / C), Layer-3 to Layer-5 Windows/Terminal Internals, and Ready-to-Ship UX & Distribution Pack.  
**Methodology:** Iterative Rare Token Discovery grounded exclusively in primary sources (GitHub Issues/PRs, Unicode UTC #188/#189 & UAX #9/#44 specs, Microsoft Learn docs, Go/Rust/Terminal source code, and practitioner threads).

---

## Section 1: Executive Summary & The Sieve

| Domain | Mainstream Assumption (The Trap) | Rare-Token Reality (Primary-Source Verified) | Root Primary Sources |
| :--- | :--- | :--- | :--- |
| **1. Interactive AI CLIs** | "Disable alt-screen (`--no-alt-screen`) or wrap the CLI in ConPTY to fix Arabic." | Codex `--no-alt-screen` still issues fullscreen redraw primitives (`CUP`, `2J`, `3J`, `EL`, `DECSTBM`, `RI`) in the main buffer; Claude Code's Ink/Yoga layer scrambles RTL even inside native-BiDi terminals (VTE 0.76, Apple Terminal). | [`openai/codex#20063`](https://github.com/openai/codex/issues/20063), [`anthropics/claude-code#34446`](https://github.com/anthropics/claude-code/issues/34446), [`#34134`](https://github.com/anthropics/claude-code/issues/34134) |
| **2. UAX #9 & Arabic Shaping** | "100 custom tests + Go `unicode` stdlib + `ArabicShaping.txt` = Unicode conformant." | Go 1.24 ships Unicode `15.0.0`; UTC #189 proved UAX #9 §5.1's own fast-path fails on `bc=AN` (`AN ON AN`) and logged 5 bugs in Unicode's C/Java reference engines; UTC #188 deprecated parsing raw `ArabicShaping.txt` directly in favor of `DerivedJoiningType.txt`. | [`L2/26-235` (UTC #189)](https://www.unicode.org/L2/L2026/26235-utc189-properties-recs.pdf), [`L2/26-151` (UTC #188)](https://www.unicode.org/L2/L2026/26151.htm), [`DerivedJoiningType.txt`](http://www.unicode.org/Public/UNIDATA/extracted/DerivedJoiningType.txt) |
| **3. Presentation Forms** | "Map Arabic to `U+FE70–FEFF` and terminals will render Arabic cleanly." | Arabic Supplement (`0750–077F`), Extended-A (`08A0–08FF`), Extended-B (`0870–089F`), and Extended-C (`10EC0–10EFF`) have zero Presentation Forms; combining Harakat lack GPOS anchors on `FE70–FEFF`; `AtlasEngine` violates paragraph-scope shaping. | [`L2/26-151` (`[188-A28]`)](https://www.unicode.org/L2/L2026/26151.htm), [`r12a.io`](https://r12a.github.io/scripts/arab/presentation-forms.html), [`microsoft/terminal#16132`](https://github.com/microsoft/terminal/issues/16132), [`#18167`](https://github.com/microsoft/terminal/issues/18167) |
| **4. Competitive Moat** | "Having Arabic shaping in a terminal wrapper is enough to win." | 12+ active competitors exist across 5 categories; however, every PTY wrapper (`rtlwrap`, `dosu`, `rtlfix`) is Linux/WSL/macOS-only, `WindowsTerminal-RTL` fails enterprise/admin lockouts and omits L3/L4, and `RtlTerminal` forces abandoning WT/VS Code. | [`mirbehnam/RtlTerminal`](https://github.com/mirbehnam/RtlTerminal), [`AmirAliManzar/WindowsTerminal-RTL`](https://github.com/AmirAliManzar/WindowsTerminal-RTL), [`Har2yQn78/rtlwrap`](https://github.com/Har2yQn78/rtlwrap), [`VahidJbrl/rtlfix`](https://www.reddit.com/r/ClaudeWorkflows/comments/1xibfr6/workflow_fix_righttoleft_rtl_text_rendering_in/) |
| **5. Windows Distribution & UX** | "Ship `winget` + `ScoopInstaller/Main` + `$PROFILE` edit + `Ctrl+E` bracketed paste." | `ScoopInstaller/Main` rejects repos under 100–500 stars; `winget` has unwaivable ESRP Defender `Wacatac.H!ml` blocks on unsigned Go `.exe`; editing `$PROFILE` triggers `ExecutionPolicy=Restricted` errors; `PSReadLine` and Codex break naive bracketed paste; Windows Terminal **JSON Fragment Extensions + Comma-Separated Font Fallback** bypass all of these cleanly. | [`ScoopInstaller/Main#7642`](https://github.com/ScoopInstaller/Main/issues/7642), [`owenlamont/ryl#342`](https://github.com/owenlamont/ryl/issues/342), [`PowerShell/PSReadLine#1471`](https://github.com/PowerShell/PSReadLine/issues/1471), [`openai/codex#14099`](https://github.com/openai/codex/issues/14099), [`WT JSON Fragments`](https://learn.microsoft.com/en-us/windows/terminal/json-fragment-extensions) |

---

## Section 2: Gap 1 Forensics — Interactive AI CLIs & Structured Wire Protocols

### 2.1 Why ConPTY Stream Wrapping Provably Cannot Fix Interactive AI TUIs
1. **Codex `--no-alt-screen` Illusion ([`openai/codex#20063`](https://github.com/openai/codex/issues/20063), [`#42020`](https://github.com/openai/codex/issues/42020)):** Even with `codex --no-alt-screen` or `tui.alternate_screen="never"`, Codex CLI still emits fullscreen redraw primitives in the main buffer (`CSI row;col H`, `CSI 2J`, `CSI 3J`, `CSI K`, `CSI r`, `ESC M`). Any PTY stream rewriter that modifies cell widths or line wraps inside those frames desyncs viewport coordinates.
2. **Claude Code Ink/Yoga Breaks Even Native-BiDi Terminals ([`anthropics/claude-code#34446`](https://github.com/anthropics/claude-code/issues/34446), [`#34241`](https://github.com/anthropics/claude-code/issues/34241), [`#34134`](https://github.com/anthropics/claude-code/issues/34134)):** Even where `echo "اختبار العربية"` renders cleanly in GNOME Terminal (VTE 0.76) or macOS Apple Terminal, Claude Code's Ink/Yoga 2D layout layer slices text into LTR-positioned cells and scrambles RTL. Furthermore, Claude Code prefixes assistant turns with a neutral `●` bullet (`U+25CF`), causing terminals that fail UAX #9 Rule P2 to lock the line to LTR ([`r/ClaudeCode`](https://www.reddit.com/r/ClaudeCode/comments/1sz91xh/claude_codes_hebrewarabic_support_is_broken_in/), `anthropics/claude-code#39881`).
3. **`PSReadLine` & RTL Cursor/Selection ([`PowerShell/PSReadLine#5166`](https://github.com/PowerShell/PSReadLine/issues/5166)):** `PSReadLine` maintains strictly left-to-right cursor math internally. Unicode's Text Terminal Working Group ([`L2/25-263`](https://www.unicode.org/L2/L2025/25263-ttwg-report-utc185.pdf)) formally separated **Simple Applications** (line-based I/O where the terminal owns layout) from **Complex Applications** (2D cell-grid TUIs and line editors that must share exact cell-width and cursor models with the terminal).

### 2.2 Structured Wire Protocols & Production Gotchas (For `bayan watch` / `bayan chat`)

#### A. Claude Code Bidirectional `stream-json` & Disk Transcripts
- **Exact Invocation ([`spatie/bloom/docs/PROTOCOL.md`](https://github.com/spatie/bloom/blob/main/docs/PROTOCOL.md), [`code.claude.com/docs/en/headless`](https://code.claude.com/docs/en/headless)):**
  ```bash
  claude -p --output-format stream-json --input-format stream-json --include-partial-messages --verbose --permission-prompt-tool stdio
  ```
- **Critical Switching Values & Gotchas:**
  - **`--permission-prompt-tool stdio` is mandatory for interactive runs:** Without it, tool calls auto-deny (`decision_reason: no approval surface`). With it, Claude emits `{"type":"control_request","request_id":"...","request":{...}}` (`subtype: "can_use_tool"`) and pauses until stdin receives a matching `control_response` ([`docs.letta.com`](https://docs.letta.com/platform/cli/headless), [`spatie/bloom`](https://github.com/spatie/bloom/blob/main/docs/PROTOCOL.md)).
  - **Clean Cancellation:** Never send `SIGTERM` while a permission prompt is open (leaves it unanswered); close stdin first so Claude cancels the prompt cleanly ([`code.claude.com/docs/en/headless`](https://code.claude.com/docs/en/headless)).
  - **10 MB Piped-Stdin Cap & Drained Stdout:** Piped stdin caps at 10 MB (write large context to a file and reference its path), and closing both stdin/stdout kills background commands/monitors ([`code.claude.com/docs/en/headless`](https://code.claude.com/docs/en/headless)).
  - **Session Resume:** `--resume <absolute-path-to-.jsonl>` resumes directly from disk ([`code.claude.com/docs/en/headless`](https://code.claude.com/docs/en/headless)).
  - **Windows `~/.claude/projects/` Path Traps ([`tail-claude/parser`](https://pkg.go.dev/github.com/kylesnowschwartz/tail-claude/parser), [`anthropics/claude-code#62272`](https://github.com/anthropics/claude-code/issues/62272)):** Paths replace `/`, `.`, `_` with `-` and resolve symlinks/git worktrees to the main root. On Windows, `~/.claude.json` can split the same repo under `C:\path` and `C:/path`; normalize both slashes. Use `OngoingStalenessThreshold = 2 * time.Minute` on file mtime to detect live sessions. Because `#62272` can purge transcripts on updates even with high `cleanupPeriodDays`, a `bayan export` command saving clean logical Markdown adds real user value.

#### B. Codex CLI `app-server --stdio` & Rollout JSONL
- **Exact Lifecycle:** `initialize` -> `initialized` -> `thread/start` or `thread/resume` -> `turn/start` -> `turn/started`, `item/*`, `turn/completed`.
- **5 Production Traps Verified in `openai/codex` Issues:**
  1. **Never call `thread/list` on startup ([`#22411`](https://github.com/openai/codex/issues/22411)):** Eagerly deserializes all `~/.codex/sessions/rollout-*.jsonl` files (causing 23–26% idle CPU and host crashes). Read `$CODEX_HOME/session_index.jsonl` directly in Go for lazy metadata.
  2. **Unloaded Thread Error ([`#59758`](https://github.com/openai/codex/issues/59758)):** `turn/start` on a stored, unloaded thread fails with `-32600 thread not found`. Always call `thread/resume` with an explicit profile first, and check `thread/turns/list` before any retry to prevent duplicate turns.
  3. **Zero-Turn Persistence Regression ([`#42099`](https://github.com/openai/codex/issues/42099)):** `thread/start` does not create a `rollout-*.jsonl` until the first turn executes; 0-turn threads cannot be resumed.
  4. **Turn-ID Steering Split ([`#36866`](https://github.com/openai/codex/issues/36866)):** Sending a second `turn/start` during an active turn steers into active turn `A` while returning submission UUID `S`; correlate events by lifecycle ID in `turn/started` / `item/*`.
  5. **Elicitation Hang & Upgrade Truncation ([`#45361`](https://github.com/openai/codex/issues/45361), [`#45150`](https://github.com/openai/codex/issues/45150)):** Unanswered `mcpServer/elicitation/request` never times out; per-thread `config` overrides caused hangs in `0.154.0`; mid-upgrade resumes can write ordinal-free/truncated lines to `rollout-*.jsonl`.

---

## Section 3: Gap 2 Forensics — UAX #9 Conformance, Arabic Shaping & Visual Verification

### 3.1 Four Spec-Level Conformance Traps
1. **Go 1.24 `unicode.Version` Drift:** Go 1.24 ships **Unicode 15.0.0** ([`MojoAuth`](https://mojoauth.com/dev-guides/unicode-escaping-in-go)). Mixing hand-written `ClassifyBidiRune` + Go 1.24 `unicode` against UCD 17.0/18.0 fails on newly assigned scalars and `@missing` unassigned RTL defaults.
2. **Official UCD Test Scale & Exact Format ([`BidiCharacterTest-18.0.0.txt`](http://www.unicode.org/Public/18.0.0/ucd/BidiCharacterTest.txt), [`cc1a2b/bidi-shaper`](https://github.com/cc1a2b/bidi-shaper), [`roc-lang/unicode#39`](https://github.com/roc-lang/unicode/issues/39)):**
   - `BidiTest.txt`: **770,241** exhaustive Bidi_Class sequences up to length 4 + pitfalls (~7.6 MB).
   - `BidiCharacterTest.txt`: **91,707** real codepoint sequences including `N0`/`BD16` paired brackets (~6.6 MB). Semicolon-delimited 5-field format: `hex codepoints; paragraphDir (0=LTR, 1=RTL, 2=auto); resolvedLevel; levels ('x' for X9); visualOrder`. Verifies through Rule **L2** inclusively (`P1`, `L3`, `L4` are out of scope and require dedicated unit tests).
   - Commit both gzipped in `bidi/testdata/` for zero-network, zero-drift hermetic CI.
3. **UTC #189 (Oct 2026) Fast-Path Bug & 5 Reference-Engine Bugs ([`L2/26-235`](https://www.unicode.org/L2/L2026/26235-utc189-properties-recs.pdf)):**
   - **Item 4.1 (`#607`):** Roozbeh Pournader proved **UAX #9 §5.1's own fast-path** ("only run BiDi if `R`/`AL` present") is **wrong**—it fails on `bc=AN` (`AN ON AN` sequences like Arabic-Indic digits with punctuation) and directional formatting controls. A fast-path is valid **only** when effective paragraph level is `0`, no higher-level protocol modifies BiDi, and input has zero `R`, `AL`, `AN`, or directional controls. *(Bayan's `< 0x80` ASCII SWAR fast path is safe; any `ContainsArabic`-gated fast path is unsafe.)*
   - **Item 4.2 (`#675`):** 5 bugs were found in Unicode's official C (`C1–C3`) and Java (`J1–J2`) reference implementations—including `C1` (wrong `PDI` joining runs after override: `BD9`, `BD13`, `X10`) and `C2` (overflow isolate splitting a level run: `BD7`, `BD13`, `X5b`, `X10`). Add all 5 as explicit regression tests.
4. **UTC #188 (July 2026) `ArabicShaping.txt` Warning & UAX #44 `@missing` Rules ([`L2/26-151`](https://www.unicode.org/L2/L2026/26151.htm), [UAX #44](https://www.google.com/search?q=http%3A%2F%2Fwww.unicode.org%2Freports%2Ftr44%2F), [`DerivedJoiningType-18.0.0.txt`](http://www.unicode.org/Public/UNIDATA/extracted/DerivedJoiningType.txt)):**
   - Never parse raw `ArabicShaping.txt` alone: it omits derived `Joining_Type=T` (`Mn`, `Me`, `Cf`) and cannot carry an `@missing` header. Parse **`DerivedJoiningType.txt`** instead (note `Joining_Type=C` has **7** codepoints, including `U+0640`, `U+0883..0885`, and `U+200D`).
   - Parse `# @missing:` directly from **`DerivedBidiClass.txt`** (introduced in Unicode 15.0+, [`rust-lang/rust#101840`](https://github.com/rust-lang/rust/issues/101840)): modern `@missing` maps `0860..08FF -> AL` (whereas old `golang.org/x/text` hardcoded `08A0..08FF -> AL` and misclassified Arabic Extended-B `0870..089F` as `R`).
   - **Compact Packing ([`SE-0559`](https://github.com/swiftlang/swift-evolution/blob/main/proposals/0559-unicode-bidi-class.md)):** Pack `BidiClass` (5 bits, 23 values) + `JoiningType` (3 bits, 6 values) into **1 `uint8` per codepoint** in a 2-stage lookup table.

### 3.2 Three-Tier Visual Verification Pyramid
- **Tier 1 (Algorithmic):** Hermetic `BidiTest.txt` (770,241) + `BidiCharacterTest.txt` (91,707) + UTC #189 `C1–C3`/`J1–J2` + `DerivedJoiningType.txt` shaping matrix (`Harakat`, `ZWNJ`, `ZWJ`, `Lam-Alef` + intervening `NSM`s).
- **Tier 2 (2D Cell Grid):** `test/vtharness` (`charmbracelet/x/vt`) asserting exact `(x, y)` cell runes, `wcwidth`, SGR, and cursor coordinates.
- **Tier 3 (Real-Terminal Pixel/ROI Oracle):** Launch real `wt.exe` (`AtlasEngine`) with pinned profiles (`DejaVu Sans Mono` pass + `Cascadia Mono` negative fallback control), capture via Win32 `PrintWindow` / `Windows.Graphics.Capture`, and assert **geometric ROI invariants** (box-drawing `│` column X-pixel alignment across `Lam-Alef` rows, right-edge Arabic start ROI, zero cell bleed pixels)—never relying solely on naive tolerant pixel diffs ([`QASkills RTL Visual Regression`](https://qaskills.sh/blog/testing-rtl-layout-visual-regression)).

---

## Section 4: Gap 3 Forensics — Presentation Forms vs. Real Text Shaping

1. **Exact Failure Taxonomy of Presentation Forms:**
   - **Unrepresentable Modern Blocks:** Forms-A (`U+FB50–FDFF`) and Forms-B (`U+FE70–FEFF`) were frozen for legacy compatibility (Unicode 1.1/3.2), and UTC #188 `[188-A28]` explicitly directed removing FAQ references to non-existent presentation forms ([`L2/26-151`](https://www.unicode.org/L2/L2026/26151.htm), [`r12a.io`](https://r12a.github.io/scripts/arab/presentation-forms.html)). **Arabic Supplement (`0750–077F`, 48 chars), Arabic Extended-A (`08A0–08FF`, 74+ chars), Extended-B (`0870–089F`), and Extended-C (`10EC0–10EFF`)** have **zero** Presentation Forms.
   - **Combining Marks (Harakat):** Forms-B only encodes *spacing* diacritics (`U+FE70–FE7F`), not OpenType `GPOS` mark-to-base anchors ([`Arabic-Latin Modern Fixed`](https://texdoc.org/serve/almfixed-dtk.pdf/0)); combining marks (`U+064B–065F`, `U+0670`) after Presentation Form bases detach or clip in fonts lacking `GPOS` rules for `FE70–FEFF`.
   - **Terminal Engine Defects:** `AtlasEngine` violates Uniscribe/DirectWrite's paragraph-scope invariant ([`microsoft/terminal#16132`](https://github.com/microsoft/terminal/issues/16132)) and `MapCharacters()` splits `ZWJ` runs before shaping ([`#18167`](https://github.com/microsoft/terminal/issues/18167)); even HarfBuzz-backed `WezTerm` clashes with `wcwidth` on 2-vs-1 `Lam-Alef` ([`wezterm#784`](https://github.com/wezterm/wezterm/issues/784)); and `xterm.js` still has no native RTL roadmap after 9.5 years, exploring `libghostty` instead ([`xterm.js#701`](https://github.com/xtermjs/xterm.js/issues/701), [`#5686`](https://github.com/xtermjs/xterm.js/issues/5686)).
2. **2026–2027 Terminal Shaping Frontier:**
   - **Kitty ([`#2109`](https://github.com/kovidgoyal/kitty/issues/2109), Nov/Dec 2026):** Strictly opt-in FriBidi (`CSI 8 h` + `CSI ? 2501 h` + `SCP`), isolates honored, cursor/IME track visual positions, zero overhead when off.
   - **SwiftTerm ([`SwiftTerm BiDi Docs`](https://migueldeicaza.github.io/SwiftTerm/documentation/swiftterm/bidi)):** Logical buffer, 6 `BidiPresentationMode`s (`terminal-wg` / `mlterm` model), CoreText shaping at render time.
3. **Architecture & Positioning:** Explicitly label Bayan's Presentation Forms emitter a **Compatibility Renderer**, and decouple core UAX #9/`DerivedJoiningType` from pluggable backends (`CompatPresentationForms` vs. `CooperativeLogical` with `CSI 8 h` / `CSI ? 2501 h`).

---

## Section 5: Complete 2026 Competitive Landscape (5 Categories, 12+ Real Projects)

| Category | Project | Stack / Platform | Key Additions / Features | Real Breaking Point (Primary Proof) |
| :--- | :--- | :--- | :--- | :--- |
| **1. Alt Terminal Emulator** | [`mirbehnam/RtlTerminal`](https://github.com/mirbehnam/RtlTerminal) (107+★, Dec 2026) | C# / .NET / WPF + ConPTY (Win x64) | Full WT replacement, AI Agents launcher, 1-click Skills/Packs, **Quick Input** (`Ctrl+Shift+Space` native RTL multiline editor + attachments), **Offline Voice Input** (Nava Q5 / Phonon 2.5 ONNX), Proxy Manager. | Heavy Win x64-only WPF app (forces leaving WT/VS Code); [`GuideWindow.xaml.cs`](https://github.com/mirbehnam/RtlTerminal/blob/main/GuideWindow.xaml.cs) warns `Row RTL` shifts fullscreen TUI borders; needed Quick Input popup because even a full emulator cannot fix shell/TUI RTL editing. |
| **1. Alt Terminal Emulator** | [`AmirAliManzar/WindowsTerminal-RTL`](https://github.com/AmirAliManzar/WindowsTerminal-RTL) | C++ fork/patcher of `microsoft/terminal` (`AtlasEngine.cpp`) | Real DirectWrite `AnalyzeScript` OpenType shaping + UTF-8 default codepage. | Explicitly omits **L3/L4** (`ABC سلام 123` misplaces digits); breaks on WT updates; unusable on corporate machines without Admin ([`claude-code#64730`](https://github.com/anthropics/claude-code/issues/64730)). |
| **1. Alt Terminal Emulator** | `mintty` / `Kitty #2109` / `WezTerm` / `Konsole` | Native C / Rust / C++ | Native BiDi (`terminal-wg` / FriBidi), single-cell `Lam-Alef` (`mintty`). | Forces switching away from WT/VS Code; `WezTerm` breaks RTL on Claude scroll-up (`ESC[nS`) unless `CLAUDE_CODE_ALT_SCREEN_FULL_REPAINT=1` ([`claude-code#37183`](https://github.com/anthropics/claude-code/issues/37183)); `Warp` ([`#10355`](https://github.com/warpdotdev/warp/issues/10355)) & `Ghostty` still lack BiDi. |
| **2. IDE xterm.js Extensions** | [`khalid-alzahrani.ar-terminal`](https://marketplace.visualstudio.com/items?itemName=khalid-alzahrani.ar-terminal), [`openconsole.openconsole`](https://marketplace.visualstudio.com/items?itemName=openconsole.openconsole), [`yechielby/claude-code-rtl-extension`](https://github.com/yechielby/claude-code-rtl-extension) | VS Code / Cursor / Antigravity (`node-pty` + `xterm.js` + overlay) | Shaping + BiDi inside IDE terminal, custom blinking cursor, Claude Code support. | Locked to VS Code-family IDEs; overlay auto-disables on full-screen TUIs (`vim`, `htop`, `less`). |
| **3. Native Claude Code Plugins** | [`MohammedSaud404/rtl-terminal`](https://github.com/anthropics/claude-code/issues/37183), [`amElnagdy/claude-arabic-bidi`](https://github.com/amElnagdy/claude-arabic-bidi) | Official Claude Code Plugin / Mod (`/plugin install ...`) | Runs inside Claude Code: right-aligned RTL, code/links LTR, **live RTL input preview above prompt** (`MohammedSaud404`); invisible `RLM`/`RLI`/`LRI`/`PDI` keeping stored transcript clean (`amElnagdy`). | **100% locked to Claude Code** (zero Codex, Antigravity, PowerShell, git, SQL, Markdown); `Terminal.app` strips direction marks ([`#37183`](https://github.com/anthropics/claude-code/issues/37183)). |
| **4. PTY Wrappers (Direct Peers)** | [`Har2yQn78/rtlwrap`](https://github.com/Har2yQn78/rtlwrap) (Go), [`RustNegar/dosu`](https://github.com/RustNegar/dosu) (Rust), [`VahidJbrl/rtlfix`](https://www.reddit.com/r/ClaudeWorkflows/comments/1xibfr6/workflow_fix_righttoleft_rtl_text_rendering_in/) (Node), [`noambrand/kivun-terminal-wsl`](https://github.com/noambrand/kivun-terminal-wsl) | PTY proxy / WSL2+Konsole bundle | Drop-in `rtlwrap <cmd>` / `rtlfix claude` (tested vs. xterm.js & UCD) / one-click WSL2+Konsole. | **`rtlwrap`, `dosu`, and `rtlfix` are ALL Linux/WSL/macOS-only** (no native Windows ConPTY!); `kivun` requires a **2 GB WSL2 install** with ~6s startup ([`r/ClaudeCode`](https://www.reddit.com/r/ClaudeCode/comments/1sz91xh/claude_codes_hebrewarabic_support_is_broken_in/)). |
| **5. Agent Prompt Rules** | [`dalroot/agent-rtl-fix`](https://github.com/dalroot/agent-rtl-fix) | `AGENTS.md` prompt rule | Zero-install BiDi formatting rules for Antigravity, Cursor, Windsurf, Copilot, Claude. | Relies on LLM compliance; cannot fix missing Arabic shaping in non-shaping terminals. |

**Bayan's Uncontested Wedge:** Zero-admin, ~4 MB single native Windows `.exe` with instant startup, working inside existing Windows Terminal & VS Code/Cursor/Antigravity, plus a public UAX #9-conformant pure-Go library (`pkg/bidi`) with verified upstream demand in [`charmbracelet/lipgloss#167`](https://github.com/charmbracelet/lipgloss/issues/167) and [`bubbletea/key.go`](https://github.com/charmbracelet/bubbletea/blob/main/key.go).

---

## Section 6: Strategic Path Stress Test (Path A / B / C) & 6 Hidden Execution Traps

| Path | Scope | Hidden Traps Uncovered by Rare Token Discovery | Verdict |
| :--- | :--- | :--- | :--- |
| **Path A (Week 1)** | Ship, Distribute & 5-User Validate | (1) `ScoopInstaller/Main` requires 100–500 stars ([`#7642`](https://github.com/ScoopInstaller/Main/issues/7642)); (2) `winget` ESRP blocks unsigned Go `.exe` with unwaivable `Wacatac.H!ml` ([`owenlamont/ryl#342`](https://github.com/owenlamont/ryl/issues/342), [`ValidationFailureGuide.md`](https://github.com/microsoft/winget-pkgs/blob/master/doc/ValidationFailureGuide.md)); (3) Azure Artifact Signing excludes Egypt-based individuals; (4) `$PROFILE` edits trigger `ExecutionPolicy=Restricted` errors ([`Super User`](https://superuser.com/questions/886951/run-powershell-script-when-you-open-powershell)); (5) Running `bayan run claude` first hits Option E bypass. | **Do First (Hardened):** Use `install.ps1` + self-hosted `scoop-bayan` + WT JSON Fragment + `go install` + Defender portal pre-submission + async SignPath Foundation & `winget-pkgs`. |
| **Path B (Week 2)** | `BidiCharacterTest.txt` (91k) + Multiline RTL Composer | (1) `PSReadLine` does not support VT bracketed paste by default ([`#1471`](https://github.com/PowerShell/PSReadLine/issues/1471)); (2) Claude Code truncates large Windows pastes ([`#50012`](https://github.com/anthropics/claude-code/issues/50012), [`#50250`](https://github.com/anthropics/claude-code/issues/50250)); (3) Codex clears `ENABLE_VIRTUAL_TERMINAL_INPUT` ([`#14099`](https://github.com/openai/codex/issues/14099)) and permanently wedges on paste+Enter ([`#28167`](https://github.com/openai/codex/issues/28167)); (4) `Ctrl+E` collides with Readline End-of-Line. | **Do Second (Trap-Proofed):** Land 91,707-case `BidiCharacterTest.txt` + `●`-bullet P2 tests; bind composer to **`Ctrl+Shift+Space`** (Insert-Only / Safe Clipboard default, `?2004h`-gated `<= 512 B` paced paste, never auto-`Enter`). |
| **Path C (Weeks 3+)** | `pkg/bidi` + `bayan chat` (`stream-json` / `app-server`) | High upstream RPC churn on `codex app-server` & `claude stream-json`; strong verified demand for `pkg/bidi` in Go/Bubble Tea (`lipgloss#167`). | **Split Path C:** Ship **`pkg/bidi`** + read-only **`bayan watch --follow`** (`.jsonl`) first; build stateful `bayan chat` RPC only if users pull for it. |

---

## Section 7: Layer-3 to Layer-5 Windows & Terminal Internals (Pre-Release Fixes)

1. **Windows Terminal JSON Fragment Extension ([`Microsoft Learn`](https://learn.microsoft.com/en-us/windows/terminal/json-fragment-extensions)):**
   - Drop `%LOCALAPPDATA%\Microsoft\Windows Terminal\Fragments\bayan\bayan.json` (UTF-8). Works universally across Store Stable, Store Preview, and Unpackaged/Scoop installs with zero admin rights, zero `settings.json` risk, and zero `$PROFILE` `ExecutionPolicy` crashes.
2. **Windows Terminal 1.21+ & VS Code Comma-Separated Font Fallback ([`Windows Terminal 1.21 Blog`](https://devblogs.microsoft.com/commandline/windows-terminal-preview-1-21-release/), [`microsoft/vscode#68608`](https://github.com/microsoft/vscode/issues/68608)):**
   - Windows Terminal: `"font": { "face": "Cascadia Mono, Courier New" }` (zero font download!) or `"Cascadia Mono, DejaVu Sans Mono"`. Update `internal/doctor` to split `font.face` on `,` and check the union of `cmap` coverage across all 3 WT `settings.json` paths (`Store Stable`, `Preview`, `Unpackaged`).
   - VS Code (`TERM_PROGRAM == "vscode"`): `"terminal.integrated.fontFamily": "'Cascadia Mono', 'Courier New', monospace"` + `"terminal.integrated.lineHeight": 1.2`.
3. **PowerShell 5.1 vs. 7 Encoding ([`Microsoft Learn`](https://learn.microsoft.com/en-us/powershell/scripting/whats-new/differences-from-windows-powershell?view=powershell-7.6), [`PowerShell#25698`](https://github.com/PowerShell/PowerShell/issues/25698)):**
   - PS 5.1 defaults `$OutputEncoding` to US-ASCII (`????` on piped Arabic); both 5.1 and 7 inherit OEM `chcp` for `[Console]::OutputEncoding`. Fix via inline `-Command` in the WT Fragment or `ExecutionPolicy`-checked `$PROFILE` guard.
4. **`mintty` (Git Bash) Silent Double-Reversal ([`mintty Wiki`](https://github.com/mintty/mintty/wiki/Tips/c4527b30fe525bea94fbf2ff185db3bd1534215b)):**
   - Add `TERM_PROGRAM == "mintty"` to `internal/termcap/detect.go` passive bypass (native BiDi is ON by default in Git Bash).
5. **Inbox `conhost.exe` vs. Side-by-Side `conpty.dll` ([`microsoft/terminal#17452`](https://github.com/microsoft/terminal/issues/17452), [`#21045`](https://github.com/microsoft/terminal/issues/21045)):**
   - Keep `kernel32!CreatePseudoConsole` as the zero-dep default, and optionally probe for a side-by-side `conpty.dll` + `OpenConsole.exe` (`Microsoft.Windows.Console.ConPTY`) next to `bayan.exe` for Windows 10 users.
6. **Defender / SmartScreen Mitigation ([`owenlamont/ryl#342`](https://github.com/owenlamont/ryl/issues/342), [`docs.preloop.ai`](https://docs.preloop.ai/windows-code-signing/)):**
   - Embed PE version metadata (`CompanyName`, `ProductName`, `FileVersion`), avoid UPX, emit `actions/attest-build-provenance`, pre-submit each release `.zip` to Microsoft Defender False Positive portal (24–72h), apply to **SignPath Foundation** (`signpath.org/apply`, free HSM Authenticode for MIT OSS), and list `go install` (zero MOTW).

---

## Section 8: Ready-to-Ship Launch & UX Pack

### 8.1 Windows Terminal JSON Fragment (`%LOCALAPPDATA%\Microsoft\Windows Terminal\Fragments\bayan\bayan.json`)
```json
{
  "profiles": [
    {
      "name": "Bayan (Arabic / RTL)",
      "commandline": "pwsh.exe -NoLogo -NoExit -Command \"[Console]::InputEncoding = [Console]::OutputEncoding = $OutputEncoding = [System.Text.UTF8Encoding]::new()\"",
      "font": { "face": "Cascadia Mono, Courier New" }
    }
  ]
}
```

### 8.2 One-Line PowerShell Installer (`install.ps1`)
```powershell
$ErrorActionPreference = "Stop"
$Repo = "Mido191020/bayan"
$InstallDir = Join-Path $env:LOCALAPPDATA "bayan\bin"

$Arch = if ($env:PROCESSOR_ARCHITECTURE -eq "ARM64") { "arm64" } else { "amd64" }
$Release = Invoke-RestMethod "https://api.github.com/repos/$Repo/releases/latest"
$Tag = $Release.tag_name
$Version = $Tag.TrimStart("v")
$AssetName = "bayan_${Version}_windows_${Arch}.zip"
$AssetUrl = "https://github.com/$Repo/releases/download/$Tag/$AssetName"
$ChecksumsUrl = "https://github.com/$Repo/releases/download/$Tag/checksums.txt"

$TmpDir = Join-Path $env:TEMP ("bayan-install-" + [guid]::NewGuid().ToString("N"))
New-Item -ItemType Directory -Path $TmpDir -Force | Out-Null

try {
    $ZipPath = Join-Path $TmpDir $AssetName
    $SumPath = Join-Path $TmpDir "checksums.txt"
    Write-Host "Downloading bayan $Tag ($Arch)..." -ForegroundColor Cyan
    Invoke-WebRequest -Uri $AssetUrl -OutFile $ZipPath -UseBasicParsing
    Invoke-WebRequest -Uri $ChecksumsUrl -OutFile $SumPath -UseBasicParsing

    $Expected = (Select-String -Path $SumPath -Pattern ([regex]::Escape($AssetName)) | Select-Object -First 1).Line.Split(" ", [System.StringSplitOptions]::RemoveEmptyEntries)[0].ToLower()
    $Actual = (Get-FileHash -Path $ZipPath -Algorithm SHA256).Hash.ToLower()
    if (-not $Expected -or $Expected -ne $Actual) {
        throw "SHA256 mismatch for $AssetName (expected $Expected, got $Actual)"
    }

    New-Item -ItemType Directory -Path $InstallDir -Force | Out-Null
    Expand-Archive -Path $ZipPath -DestinationPath $TmpDir -Force
    Copy-Item (Join-Path $TmpDir "bayan.exe") (Join-Path $InstallDir "bayan.exe") -Force

    $UserPath = [Environment]::GetEnvironmentVariable("Path", "User")
    if ($UserPath -notlike "*$InstallDir*") {
        [Environment]::SetEnvironmentVariable("Path", "$UserPath;$InstallDir", "User")
        $env:Path = "$env:Path;$InstallDir"
        Write-Host "Added $InstallDir to your User PATH." -ForegroundColor Green
    }

    # Drop zero-admin Windows Terminal JSON Fragment
    $FragDir = Join-Path $env:LOCALAPPDATA "Microsoft\Windows Terminal\Fragments\bayan"
    New-Item -ItemType Directory -Path $FragDir -Force | Out-Null
    $ShellCmd = if (Get-Command pwsh.exe -ErrorAction SilentlyContinue) { "pwsh.exe" } else { "powershell.exe" }
    $Fragment = @{
        profiles = @(
            @{
                name        = "Bayan (Arabic / RTL)"
                commandline = "$ShellCmd -NoLogo -NoExit -Command `"[Console]::InputEncoding = [Console]::OutputEncoding = `$OutputEncoding = [System.Text.UTF8Encoding]::new()`""
                font        = @{ face = "Cascadia Mono, Courier New" }
            }
        )
    } | ConvertTo-Json -Depth 4
    Set-Content -Path (Join-Path $FragDir "bayan.json") -Value $Fragment -Encoding UTF8

    Write-Host "`nInstalled bayan $Tag + Windows Terminal profile! Running doctor..." -ForegroundColor Green
    & (Join-Path $InstallDir "bayan.exe") doctor
} finally {
    Remove-Item -Recurse -Force $TmpDir -ErrorAction SilentlyContinue
}
```

### 8.3 Self-Hosted Scoop Manifest (`Mido191020/scoop-bayan/bucket/bayan.json`)
```json
{
    "version": "0.4.0",
    "description": "Arabic, Persian & Urdu RTL/BiDi renderer and ConPTY companion for Windows terminals",
    "homepage": "https://github.com/Mido191020/bayan",
    "license": "MIT",
    "architecture": {
        "64bit": {
            "url": "https://github.com/Mido191020/bayan/releases/download/v0.4.0/bayan_0.4.0_windows_amd64.zip",
            "hash": "REPLACE_WITH_SHA256_AMD64"
        },
        "arm64": {
            "url": "https://github.com/Mido191020/bayan/releases/download/v0.4.0/bayan_0.4.0_windows_arm64.zip",
            "hash": "REPLACE_WITH_SHA256_ARM64"
        }
    },
    "bin": "bayan.exe",
    "checkver": "github",
    "autoupdate": {
        "architecture": {
            "64bit": {
                "url": "https://github.com/Mido191020/bayan/releases/download/v$version/bayan_$version_windows_amd64.zip"
            },
            "arm64": {
                "url": "https://github.com/Mido191020/bayan/releases/download/v$version/bayan_$version_windows_arm64.zip"
            }
        },
        "hash": {
            "url": "$baseurl/checksums.txt"
        }
    }
}
```

### 8.4 Immediate Execution Sequence
1. **Pre-Release Micro-Fixes (<2 hours):** Add `TERM_PROGRAM == "mintty"` passive bypass; update `bayan doctor` to scan all 3 WT `settings.json` paths + comma-separated `font.face` fallback + VS Code `terminal.integrated.fontFamily`; add `install.ps1` with WT JSON Fragment; add 1-line dim TUI passthrough hint on `bayan run`.
2. **Week 1 (Hardened Path A):** Merge to `main`, embed PE version metadata + `actions/attest-build-provenance`, tag `v0.4.0`, pre-submit `.zip` to Microsoft Defender False Positive portal, apply to SignPath Foundation, publish `Mido191020/scoop-bayan` + `install.ps1` + `go install` (open `winget-pkgs` PR in parallel), and run a structured 5-developer test.
3. **Week 2 (Trap-Proof Path B):** Land hermetic `BidiCharacterTest.txt` (91,707 cases) + `●`-bullet P2 tests; if users confirm Arabic typing is their #1 pain, build `Ctrl+Shift+Space` Multiline RTL Composer (Safe Clipboard / `?2004h`-gated paced Insert-Only, never auto-`Enter`).
4. **Weeks 3+ (Lean Path C, Demand-Pulled):** Extract public `pkg/bidi` (for Go/Bubble Tea ecosystem) and read-only `bayan watch --follow` (Claude + Codex + `agy` JSONL) before taking on stateful `bayan chat` RPC maintenance.
