# بيان · `bayan`

**Single-window ConPTY Arabic RTL & shaping engine, live split-pane TUI, and PowerShell toolkit — in one zero-dependency Go binary.**

[![CI](https://github.com/Mido191020/bayan/actions/workflows/ci.yml/badge.svg)](https://github.com/Mido191020/bayan/actions/workflows/ci.yml)
[![Latest Release](https://img.shields.io/github/v/release/Mido191020/bayan?sort=semver)](https://github.com/Mido191020/bayan/releases)
[![License: MIT](https://img.shields.io/github/license/Mido191020/bayan)](./LICENSE)
[![Go Version](https://img.shields.io/github/go-mod/go-version/Mido191020/bayan)](./go.mod)

**`bayan`** (بيان — *clarity & expression*) is an MIT-licensed, zero-dependency, pure-Go (`CGO_ENABLED=0`) terminal toolkit that fixes Arabic Right-to-Left (RTL) rendering **directly inside Windows Terminal & PowerShell**—with **zero browser windows**, zero external C libraries (`FriBidi`/`ICU`/`HarfBuzz`), and zero binary patching of target CLI tools or `WindowsTerminal.exe`.

أداة طرفية خالصة (Pure Terminal — ملف `.exe` واحد بدون متصفح وبدون تبعيات خارجية) تصلح عرض اللغة العربية والمحتوى التقني المختلط **مباشرة داخل نفس نافذة التيرمنال في PowerShell** عبر تغليف `ConPTY`، بالإضافة لمتصفح طرفي حي وفلاتر للـ Pipeline.

---

## Quick Install (Zero Admin)

Choose any of the 3 zero-admin install channels:

1. **One-line PowerShell installer** (downloads latest release, verifies SHA256, updates User `PATH`, adds Windows Terminal `"Bayan (Arabic / RTL)"` profile, runs `bayan doctor`):
   ```powershell
   irm https://raw.githubusercontent.com/Mido191020/bayan/main/install.ps1 | iex
   ```
2. **Self-hosted Scoop bucket**:
   ```powershell
   scoop bucket add bayan https://github.com/Mido191020/scoop-bayan
   scoop install bayan
   ```
3. **Go install** (Go 1.24+):
   ```powershell
   go install github.com/Mido191020/bayan/cmd/bayan@latest
   ```

---

## Why `bayan` Matters

Modern terminal emulators—especially Windows Terminal's `AtlasEngine`—lay out character cells strictly left-to-right. When Arabic prose mixes with code, paths, flags, or SQL in CLI tools and AI coding agents:

- Arabic words render backwards (`تم` → `مت`) and letters disconnect.
- `الـ` Lam-Alef ligatures fold into broken backslashes (`\`).
- Mixed technical tokens (`C:\Users\...`, `git status`, `2026-11-25`, `COUNT(*)`) scramble into unreadable fragments.
- Mouse-selecting visually shaped text copies presentation forms instead of clean logical Unicode.

`bayan` solves this at the terminal stream level for **any** CLI tool or AI coding agent (`bayan run codex`, `bayan run claude`, `bayan run pwsh`, `bayan agy`) without patching any binary or spawning a browser UI.

---

## Demo (Real Windows Terminal Output)

### Before vs. After in Windows Terminal
![bayan before and after Arabic RTL rendering in Windows Terminal](./docs/assets/before-after.png)

### Real-World Showcase: Tashkeel, Paths, JSON, `git commit`, Lam-Alef & Live Colored Streaming
![bayan real-world Arabic showcase with tashkeel, Windows paths, JSON, git commit, and live streaming](./docs/assets/showcase.png)

> *Want to verify in 10 seconds? Run `bayan doctor --fix` to configure your Arabic fallback font safely (with automatic `.bayan.bak` backup), then run `bayan demo`.*
> *See [docs/QUICKSTART.md](./docs/QUICKSTART.md) for the 60-second setup guide for Windows Terminal & VS Code.*

---

## Features

- **In-Place ConPTY Wrapper (`bayan agy` / `bayan run`):** Spawns any CLI tool inside a pure-Go Win32 `CreatePseudoConsole` session, intercepting completed VT/ANSI lines in real time while preserving ANSI pill colors, OSC 8 hyperlinks, `ConPTY` `\x1b[<N>C` spacing, and raw interactive `> ` prompts.
- **Pure-Go Contextual Arabic Shaper:** Maps Arabic and Persian letters to Isolated/Initial/Medial/Final Presentation Forms, merges `ل + ا/أ/إ/آ` into 1-cell Lam-Alef ligatures (eliminating the `\` bug), and keeps Harakat/Shadda (`نفّذ`) zero-width.
- **Technical Token Isolation & BiDi Reordering:** Keeps Windows paths (`C:\Users\...`), Unix paths (`~/...`), URLs, ISO dates (`2026-11-25`), decimals (`2.0`), CLI flags, and SQL (`FILTER (WHERE ...)`, `COUNT(*)`) strictly LTR inside RTL prose, with paired bracket mirroring (`() [] {}`) and double-pipe idempotence (`bayan | bayan`) for Arabic/Persian/Urdu Presentation Forms.
- **Live Split-Pane TUI (`bayan` / `bayan watch`):** Flicker-free alternate-screen viewer for Antigravity (`agy`) transcripts with session switching, live auto-follow, and instant `RAW` vs. `BiDi` toggling.
- **PowerShell Pipeline & Scrollback Tools (`bayan render`, `bayan last`, `bayan demo`):** Pipe any command output through `bayan`, render Markdown files, or print recent turns cleanly into PowerShell scrollback.
- **Lossless Logical Clipboard:** Press **`Ctrl+Y`** inside `bayan agy` (or **`c`** / **`1`–`9`** in `bayan watch`, or **`bayan last --copy`**) to copy untouched logical Unicode Markdown or fenced code blocks straight to the Windows Clipboard (`CF_UNICODETEXT`).
- **Safe Opt-In Font Repair (`bayan doctor --fix`):** Inspects both **Windows Terminal** (`settings.json`) and **VS Code** (`terminal.integrated.fontFamily`), proposes a non-destructive fallback (`"Cascadia Mono, Courier New"`), asks explicit `[y/N]` confirmation, preserves JSONC comments, and writes a `.bayan.bak` backup first.
- **Security & Accessibility Guards (v1.0):** Blocks CVE-2021-42574 Trojan Source overrides/isolates, strips Unicode Tag smuggling (`U+E0000–U+E007F`), caps Zalgo combining marks (max 4), blocks OSC `10/11/12;?` color-query leaks, enforces a 1 MiB unfinished-line ceiling, and auto-yields logical Arabic to screen readers (`--a11y`, Narrator, `NO_COLOR`).
- **PGO-Optimized Performance:** `0 allocs/op` on pure-ASCII streams and `~18.8 µs` per 80-column Arabic line with Profile-Guided Optimization (`default.pgo`).

---

## Installation

### Pre-built Binaries (Recommended)

Download the latest archive for your platform from the [GitHub Releases](https://github.com/Mido191020/bayan/releases) page and place `bayan.exe` (or `bayan`) on your `PATH`.

### With Go

Requires Go 1.24 or later:

```powershell
go install github.com/Mido191020/bayan/cmd/bayan@latest
```

### Build from Source

```powershell
git clone https://github.com/Mido191020/bayan.git
Set-Location bayan
$env:CGO_ENABLED = "0"
go build -ldflags="-s -w" -o bayan.exe .\cmd\bayan
```

### PowerShell `$PROFILE` Integration (Windows)

Generate the UTF-8 console setup and helper functions, then add the output to your `$PROFILE` (`notepad $PROFILE`):

```powershell
.\bayan.exe init pwsh
```

This configures UTF-8 console/pipeline encoding (`[Console]::InputEncoding`, `[Console]::OutputEncoding`, `$OutputEncoding`) for PowerShell 5.1 & 7+ and registers:
- **`agy-rtl`** — Launch `agy` in place inside a single PowerShell window with live Arabic RTL & shaping (`bayan agy`)
- **`bayan`** — Interactive live split-pane TUI viewer & subcommands
- **`bay` / `Out-Bayan`** — Pipe any PowerShell command output through `bayan render -`

*(Optional: uncomment `# function agy { & "...\bayan.exe" agy @args }` in `$PROFILE` so typing `agy` always auto-wraps in `bayan`.)*

---

## Usage & Examples

### 1. Single-Window In-Place Wrapper (`bayan run` / `bayan agy`)

Wrap **any** interactive CLI, shell, or AI coding agent directly inside one PowerShell tab with Arabic fixed in real time:

```powershell
bayan run claude          # Run Claude Code in-place with live Arabic RTL & shaping
bayan run codex           # Run OpenAI Codex CLI in-place with live Arabic RTL & shaping
bayan run pwsh            # Wrap PowerShell itself inside ConPTY Arabic BiDi
bayan agy                 # Start interactive agy with live RTL & shaping
bayan agy -c              # Continue last conversation in-place
```

- Press **`Ctrl+Y`** anytime to copy the latest AGY assistant Markdown turn (read from `--agy-dir` / `~/.gemini/antigravity-cli`) in pure unreversed logical Unicode to the Windows Clipboard.
- Press **`Ctrl+C`** normally to interrupt or exit the wrapped command.

### 2. Live Split-Pane TUI (`bayan` / `bayan watch`)

Press **`Alt + Shift + D`** in Windows Terminal to split your pane: run `agy` on the left and `bayan` on the right.

```powershell
bayan                           # Launch TUI tracking the active conversation
bayan watch -c <conversationId> # Watch a specific conversation
bayan watch --raw               # Start in raw logical mode (BiDi disabled)
```

| Key | Action |
|---|---|
| `↑` / `↓` or `k` / `j` | Scroll vertically |
| `PgUp` / `PgDn`, `Home` / `End` | Page or jump to top / bottom |
| `[` / `]` | Select previous / next turn |
| `c` | Copy selected turn's **untouched logical Markdown** to clipboard |
| `1`–`9` | Copy fenced code block `#1`..`#9` verbatim to clipboard |
| `r` | Toggle **BiDi Shaped** vs **RAW Logical** |
| `s` | Open Session Switcher across conversations |
| `f` | Toggle Live Auto-Follow |
| `q` / `Esc` / `Ctrl+C` | Exit cleanly back to PowerShell |

### 3. PowerShell Scrollback, Pipes & Demo

```powershell
bayan last                  # Render latest assistant response in PowerShell scrollback
bayan last -n 3             # Render last 3 turns
bayan last --copy           # Render + copy clean logical Markdown to clipboard
bayan last --raw            # Print raw logical Markdown (BiDi disabled)
bayan render .\notes.md     # Render a Markdown/text file with BiDi shaping
"المسار: C:\Users\dev\Projects\my-project-os" | bayan
Get-Content .\notes.md -Raw | Out-Bayan
bayan demo                  # Verify all 6 mixed Arabic/SQL/Windows-path cases
bayan --version             # Print version
```

### 4. Diagnostics, `--bidi-mode`, Accessibility & Recommended Fonts

```powershell
bayan doctor                              # 10-point diagnostic + WT settings, font cmap, codepage & ConPTY check
bayan doctor --fix                        # Opt-in safe font repair for Windows Terminal & VS Code (creates .bayan.bak)
bayan doctor --fix --yes                  # Non-interactive font repair
bayan run --bidi-mode=auto|force|off cmd  # Override passive terminal detection (CLI > BAYAN_BIDI_MODE > auto)
bayan run --accessible cmd                # Raw logical passthrough for screen readers (NVDA / Narrator / BAYAN_ACCESSIBLE=1)
```

- **Recommended Fonts:** Stock Windows Terminal defaults to **Cascadia Mono**, which omits Arabic Presentation Forms-B (`U+FE70–U+FEFF`, `microsoft/cascadia-code#717`) and triggers proportional DirectWrite fallback. Set **`DejaVu Sans Mono`** (Tier 1, full Forms-B + Persian Forms-A) or **`Courier New`** (inbox Tier 2) in Windows Terminal `settings.json`, and avoid Nerd Fonts `< v3.0.0` (which collide with `U+FB50–U+FDFF`). Run `bayan doctor` to verify your active font (Store/MSIX-packaged fonts in `WindowsApps` may report `FONT_NOT_FOUND`).

---

## What Bayan Guarantees vs. Explicit Non-Goals (Option E)

`bayan` implements an **Explicit Split-Guarantee Architecture (Option E)**—drawing a clear boundary between surfaces it owns completely, streams it filters fail-safely, and problems owned by the terminal emulator or shell:

| Surface / Capability | Guarantee Tier | Exact Behavior in `bayan` (`v1.0.0`) | Technical Boundary / Upstream Owner |
| :--- | :--- | :--- | :--- |
| **`bayan render` / `last` / pipes** | **Full Guarantee** | Logical-wrap-before-reorder (`Analyze -> Shape -> Wrap -> Reorder`), token-level BiDi with paired bracket mirroring (`uax9.go` conformance module included), Arabic/Persian/Urdu Forms-A/B + `Lam-Alef` + `ZWNJ` + Hebrew pure BiDi, and SGR/OSC 8 preservation. | `bayan` owns the full logical buffer and target column width. |
| **`bayan run` / `bayan agy` (Main-Buffer Prose)** | **Scoped Guarantee** | 3-mode VT500 `StreamFilter` shapes append-only prose, isolates tables/`git diff`/trees/progress bars, flushes `DSR`/`DA` queries immediately, and caps lines at `64 KiB` (SWAR `0`-alloc ASCII fast path). | Applies to line-oriented main-buffer output, not 2D cursor-addressed grids. |
| **`bayan run` (Alt-Screen & Inline-Redraw TUIs)** | **Fail-Safe Guarantee** | Auto-bypasses raw on `?1049h`/`?1047h`/`?47h`, `?2026h` inline-redraw (`CUU`/`ED`), and `25ms` bare-CR progress bars; binds Win32 children to a `KILL_ON_JOB_CLOSE` Job Object. | Refuses to rewrite 2D TUI frames so `vim`, `Claude Code`, `Codex`, and `Gemini CLI` never corrupt scrollback. |
| **Full-Screen 2D TUIs & Shell Editors (`vim`, `PSReadLine`)** | **Explicit Non-Goal** | Bypassed untouched (`PSReadLine` cursor math and 2D TUIs require native terminal BiDi; `bayan` stays Option E rather than maintaining a `dosu-core`-style Shadow Grid or an `EasyTer`-style standalone PySide6 GUI). | Owned by [`PowerShell/PSReadLine#5166`](https://github.com/PowerShell/PSReadLine/issues/5166) and host terminal renderers. |
| **Mouse Drag-Selection on Non-BiDi Terminals** | **Explicit Non-Goal** | Terminal mouse drag selects visual Presentation Forms. Use **`Ctrl+Y`** (layout-independent `VK_Y` / Kitty `CSI u`), `c`/`1`–`9`, or `bayan last --copy` for sanitized Layer-0 logical Unicode. | Native logical selection requires terminal-side BiDi ([`microsoft/terminal#538`](https://github.com/microsoft/terminal/issues/538), `#20302`). |
| **Urdu Nastaliq & Syriac** | **Explicit Non-Goal** | Out of scope for fixed-cell monospace VT100 grids; `bayan` targets Naskh Arabic, Persian, Urdu, and Hebrew. | Incompatible with fixed-height monospace cells. |

---

## Architecture & Roadmap

### Option E Data-Flow Diagram

```text
+-------------------+      +----------------------------------+
|   Child Process   |      |  ConPTY (VtIo / conhost.exe)     |
|  (CLI / AI Agent  |----->|  Win32 Console API -> VT         |
|   / Pipe Source)  |      |  + Win32 Job Object Lifecycle    |
+-------------------+      +----------------+-----------------+
                                            |
                                     Raw VT Byte Stream
                                            v
+-----------------------------------------------------------------------+
|                bayan (Pure Go 1.24, CGO_ENABLED=0)                    |
|                                                                       |
|  +---------------------------+      +------------------------------+  |
|  | VT500 Streaming Parser    |----->| 3-Mode Option E Split Gate   |  |
|  | (Ground/CSI/OSC/DCS/UTF8) |      |                              |  |
|  +---------------------------+      | [Alt-Screen ?1049h/?47h]     |  |
|                                     |  OR [?2026h CUU/ED / CR]     |  |
|                                     |  OR [DSR \x1b[6n / DA1/DA2]  |  |
|                                     |  OR [--bidi-mode=off]        |  |
|                                     +-------+--------------+-------+  |
|                                             | BYPASS       | FILTER   |
|                                             v              v          |
|                                     +------------+  +--------------+  |
|                                     | Raw Byte   |  | SWAR ASCII   |  |
|                                     | Passthrough|  | Fast Path OR |  |
|                                     | (0 mutation|  | UAX #9 +     |  |
|                                     |  0 buffer) |  | Shape + E3   |  |
|                                     +-----+------+  +------+-------+  |
+-------------------------------------------+----------------+----------+
                                            |                |
                                            +-------+--------+
                                                    |
                                                    v
                              +-----------------------------------------+
                              | Host Terminal Emulator                  |
                              | (Windows Terminal / VTE / WezTerm /     |
                              |  Kitty / Ghostty / Alacritty / iTerm2)  |
                              +-----------------------------------------+
```

### Project Layout

```text
cmd/bayan/          CLI entrypoint and subcommand routing (agy, run, watch, last, render, demo, init, doctor)
internal/bidi/      Arabic/Persian/Urdu shaper, token-level BiDi, UAX #9 conformance module, E3 structured isolation, VT500 StreamFilter
internal/pty/       Win32 ConPTY + Job Object wrapper (conpty_windows.go) and POSIX passthrough stub (conpty_other.go)
internal/termcap/   Passive terminal capability & --bidi-mode=auto|force|off / --accessible resolver
internal/sanitize/  Layer-0 clipboard sanitizer (ANSI strip + Presentation Forms reverse-normalization)
internal/doctor/    Pure-Go OpenType font cmap/post/hmtx/name parser & Windows Terminal diagnostics
internal/term/      Console VT mode, layout-independent Ctrl+Y, CF_UNICODETEXT & OSC 52 clipboard
internal/tui/       Alternate-screen split-pane TUI viewer and session switcher
internal/agy/       Conversation discovery and JSONL transcript parser
test/vtharness/     Isolated nested Go module (charmbracelet/x/vt 2D cell-grid oracle; zero deps in root go.mod)
```

### Platform Support Note (`conpty_other.go`)

- **Windows (`conpty_windows.go`):** Full `CreatePseudoConsole` ConPTY wrapping, Win32 Job Object (`KILL_ON_JOB_CLOSE`) lifecycle management, 3-mode `StreamFilter`, and `CF_UNICODETEXT` clipboard.
- **Linux / macOS (`conpty_other.go`):** `bayan run` / `bayan agy` runs as a **direct `os/exec` passthrough stub** (no POSIX PTY allocation yet); `bayan render`, `bayan last`, `bayan doctor` (with Windows-specific WT/font/codepage checks skipped), and `OSC 52` clipboard work natively. (`bayan watch` interactive key/resize polling is Windows-only; `console_other.go` is a stub.)

### Roadmap

- [x] Pre-built cross-platform binaries via GitHub Releases (`windows/amd64`, `windows/arm64`, `linux/amd64`, `linux/arm64`, `darwin/amd64`, `darwin/arm64`) with SHA-256 checksums.
- [x] Before/after terminal comparison visual in `README.md`.
- [ ] Optional `bayan init` snippets for additional shells (bash/zsh) and POSIX PTY wrapping.
- [ ] Expanded Arabic/Persian shaping edge cases and automated ConPTY regression corpus.

---

## Testing & Verification

```powershell
$env:CGO_ENABLED = "0"
go vet ./...
go test -v -timeout=60s -count=1 ./...
```

The test suite (pure Go 1.24 stdlib, `CGO_ENABLED=0`, zero external dependencies in root `go.mod`) includes:

- **100-Case Real-World Adversarial Corpus (`internal/bidi/adversarial_100_test.go`, `testdata/adversarial_100.json`):** 100/100 cases (`T001`–`T100`) across 10 categories — Pure Arabic & `Lam-Alef` ligatures, Harakat/Tashkeel, Persian `ZWNJ` & Urdu Forms-A, Hebrew, Windows/UNC/Unix paths & CLI flags, SQL/JSON/Regex/inline code, nested/crossed brackets, ANSI SGR/OSC 8/ConPTY `CUF`, Markdown wrapping/tables/lists/fences, and stream fragmentation (`?1049h`, `?2026h`, `DSR \x1b[6n`, 1-byte chunking, and double-pipe idempotence) — verified across `RenderTerminalMarkdown`, `StreamFilter`, `TransformANSILine`, and `sanitize.ForClipboard`.
- **1,000-Case Deterministic Terminal/PowerShell Stress Harness (`internal/bidi/stress_1000_test.go`):** Seeded (`20261213`) 1,000/1000 stress suite asserting zero panics/hangs, valid UTF-8, exact alt-screen/inline-redraw byte conservation, `1..17`-byte chunk invariance, Arabic/Persian idempotence, verbatim LTR technical token preservation, zero Presentation Forms clipboard leakage, table row width equality, and non-blocking `DSR \x1b[6n`.
- **Live Windows ConPTY Execution (`internal/pty/conpty_windows_test.go`, `internal/pty/stress_conpty_windows_test.go`):** Real `CreatePseudoConsole` + Win32 Job Object batch runs streaming mixed Arabic/Persian/Hebrew, Windows paths, SQL, `git diff`, trees, and progress bars through `pwsh` and `python`.
- **Isolated 2D VT Cell-Grid Oracle (`test/vtharness`):** Nested Go module (`charmbracelet/x/vt`) verifying 2D terminal cell placement without adding dependencies to root `go.mod`.
- **4 Go Fuzz Targets (`internal/bidi/bidi_fuzz_test.go`):** Native `go test -fuzz` targets for `TransformANSILine`, `StreamFilter`, `RenderTerminalMarkdown`, and `ShapeArabicVisual`.
- **Verification Matrix & Build vs. Runtime Separation ([`docs/VERIFICATION_MATRIX.md`](./docs/VERIFICATION_MATRIX.md)):**
  - **Runtime-verified on `windows-latest`:** `internal/pty` (`CreatePseudoConsole` + Job Objects), `internal/term` (`console_windows.go` / `CF_UNICODETEXT`), `internal/doctor` (`runtime_windows.go`), plus all pure-Go suites.
  - **Runtime-verified on `ubuntu-latest` / `macos-latest`:** Pure-Go packages (`internal/bidi`, `internal/agy`, `internal/sanitize`, `internal/termcap`, `internal/tui`, `test/vtharness`) and non-Windows stub tests (`conpty_other_test.go`, `console_other_test.go`).
  - **Build-only (`CGO_ENABLED=0` cross-compile):** `windows/arm64`, `windows/386`, `linux/arm64`, `darwin/amd64`, `darwin/arm64` (compilation verified, not runtime-executed in CI).
  - Run `pwsh -File scripts/manual_matrix_check.ps1` for a 30-second real-terminal/font/keyboard calibration check.

---

## Uninstall / Rollback

`bayan` writes **zero** files inside `agy.exe`, `~/.gemini/antigravity-cli`, or Windows Terminal. To uninstall, delete the `bayan.exe` binary and remove the optional snippet from your PowerShell `$PROFILE`.

---

## Contributing, Security & License

Contributions, bug reports, and edge-case Arabic/BiDi test strings are welcome! Please read [CONTRIBUTING.md](./CONTRIBUTING.md) and our [Code of Conduct](./CODE_OF_CONDUCT.md) before opening a pull request, review [SECURITY.md](./SECURITY.md) for our security posture and vulnerability reporting policy, and see [CHANGELOG.md](./CHANGELOG.md) for release history.

Distributed under the **MIT License**. See [LICENSE](./LICENSE).

### Acknowledgments

Written 100% from scratch in pure Go (zero copied source code). Architectural research and edge-case design were informed by studying:
- [`ofekbetzalel/claude-code-cli-rtl`](https://github.com/ofekbetzalel/claude-code-cli-rtl)
- [`MohammedSaud404/rtl-terminal`](https://github.com/MohammedSaud404/rtl-terminal)
- [`RustNegar/dosu`](https://github.com/RustNegar/dosu)
- [`AmirAliManzar/WindowsTerminal-RTL`](https://github.com/AmirAliManzar/WindowsTerminal-RTL)
