# بيان · `bayan`

**Single-window ConPTY Arabic RTL & shaping engine, live split-pane TUI, and PowerShell toolkit — in one zero-dependency Go binary.**

[![CI](https://github.com/Mido191020/bayan/actions/workflows/ci.yml/badge.svg)](https://github.com/Mido191020/bayan/actions/workflows/ci.yml)
[![Latest Release](https://img.shields.io/github/v/release/Mido191020/bayan?sort=semver)](https://github.com/Mido191020/bayan/releases)
[![License: MIT](https://img.shields.io/github/license/Mido191020/bayan)](./LICENSE)
[![Go Version](https://img.shields.io/github/go-mod/go-version/Mido191020/bayan)](./go.mod)

**`bayan`** (بيان — *clarity & expression*) is an MIT-licensed, zero-dependency, pure-Go (`CGO_ENABLED=0`) terminal toolkit that fixes Arabic Right-to-Left (RTL) rendering **directly inside Windows Terminal & PowerShell**—with **zero browser windows**, zero external C libraries (`FriBidi`/`ICU`/`HarfBuzz`), and zero binary patching of target CLI tools or `WindowsTerminal.exe`.

أداة طرفية خالصة (Pure Terminal — ملف `.exe` واحد بدون متصفح وبدون تبعيات خارجية) تصلح عرض اللغة العربية والمحتوى التقني المختلط **مباشرة داخل نفس نافذة التيرمنال في PowerShell** عبر تغليف `ConPTY`، بالإضافة لمتصفح طرفي حي وفلاتر للـ Pipeline.

---

## Why `bayan` Matters

Modern terminal emulators—especially Windows Terminal's `AtlasEngine`—lay out character cells strictly left-to-right. When Arabic prose mixes with code, paths, flags, or SQL in CLI tools and AI coding agents:

- Arabic words render backwards (`تم` → `مت`) and letters disconnect.
- `الـ` Lam-Alef ligatures fold into broken backslashes (`\`).
- Mixed technical tokens (`C:\Users\...`, `git status`, `2026-11-25`, `COUNT(*)`) scramble into unreadable fragments.
- Mouse-selecting visually shaped text copies presentation forms instead of clean logical Unicode.

`bayan` solves this at the terminal stream level for **any** CLI tool or AI coding agent (`bayan run codex`, `bayan run claude`, `bayan run pwsh`, `bayan agy`) without patching any binary or spawning a browser UI.

---

## Demo

![bayan before and after Arabic RTL rendering in Windows Terminal](./docs/demo-before-after.svg)

> *Run `bayan demo` locally to see all 6 mixed Arabic/SQL/Windows-path test cases rendered live in your terminal.*

---

## Features

- **In-Place ConPTY Wrapper (`bayan agy` / `bayan run`):** Spawns any CLI tool inside a pure-Go Win32 `CreatePseudoConsole` session, intercepting completed VT/ANSI lines in real time while preserving ANSI pill colors, OSC 8 hyperlinks, `ConPTY` `\x1b[<N>C` spacing, and raw interactive `> ` prompts.
- **Pure-Go Contextual Arabic Shaper:** Maps Arabic and Persian letters to Isolated/Initial/Medial/Final Presentation Forms, merges `ل + ا/أ/إ/آ` into 1-cell Lam-Alef ligatures (eliminating the `\` bug), and keeps Harakat/Shadda (`نفّذ`) zero-width.
- **Technical Token Isolation & BiDi Reordering:** Keeps Windows paths (`C:\Users\...`), Unix paths (`~/...`), URLs, ISO dates (`2026-11-25`), decimals (`2.0`), CLI flags, and SQL (`FILTER (WHERE ...)`, `COUNT(*)`) strictly LTR inside RTL prose, with paired bracket mirroring (`() [] {}`) and double-pipe idempotence (`bayan | bayan`).
- **Live Split-Pane TUI (`bayan` / `bayan watch`):** Flicker-free alternate-screen viewer for Antigravity (`agy`) transcripts with session switching, live auto-follow, and instant `RAW` vs. `BiDi` toggling.
- **PowerShell Pipeline & Scrollback Tools (`bayan render`, `bayan last`, `bayan demo`):** Pipe any command output through `bayan`, render Markdown files, or print recent turns cleanly into PowerShell scrollback.
- **Lossless Logical Clipboard:** Press **`Ctrl+Y`** inside `bayan agy` (or **`c`** / **`1`–`9`** in `bayan watch`, or **`bayan last --copy`**) to copy untouched logical Unicode Markdown or fenced code blocks straight to the Windows Clipboard (`CF_UNICODETEXT`).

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

- Press **`Ctrl+Y`** anytime to copy the latest assistant Markdown turn in pure unreversed logical Unicode to the Windows Clipboard.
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

---

## Architecture & Roadmap

### Pipeline Overview

```mermaid
flowchart LR
    A["Child CLI (claude / codex / pwsh / agy)"] -->|"VT / ANSI stream"| B["Win32 ConPTY (internal/pty)"]
    B -->|"Line-buffered UTF-8"| C["StreamFilter (internal/bidi)"]
    C -->|"Contextual Shaping + UAX #9 BiDi"| D["LTR Token & ANSI/OSC 8 Preserver"]
    D -->|"Aligned Visual Cells"| E["Windows Terminal / PowerShell"]
    A -.->|"Ctrl+Y (Lossless Logical Copy)"| F["Windows Clipboard (CF_UNICODETEXT)"]
```

### Project Layout

```text
cmd/bayan/          CLI entrypoint and subcommand routing (agy, run, watch, last, render, demo, init)
internal/bidi/      Pure-Go Arabic shaper, BiDi line reorderer, terminal Markdown renderer, and ANSI StreamFilter
internal/pty/       Win32 ConPTY (CreatePseudoConsole) wrapper with POSIX fallback
internal/term/      Windows console VT mode, terminal size, keyboard reader, and clipboard (CF_UNICODETEXT / OSC 52)
internal/tui/       Alternate-screen split-pane TUI viewer and session switcher
internal/agy/       Conversation discovery and JSONL transcript parser
```

### Documented Scope & Limitations

- **Line-Buffered In-Place Rendering:** `bayan agy` transforms completed lines (`\n`) as the child process writes to ConPTY; interactive `> ` prompts pass through raw so cursor movement stays synced.
- **Line-Wrap Width in `bayan agy`:** When a wrapped TUI (such as `agy`) hard-wraps long Markdown paragraphs before writing to ConPTY, each printed line reorders independently. For full paragraph-level RTL reflow across terminal resizes, use `bayan` (`watch`), `bayan last`, or pipe mode.
- **Mouse-Drag Copy vs. `Ctrl+Y`:** Dragging across terminal cells selects visual Presentation Forms. Use **`Ctrl+Y`** (or **`c`** / **`1`–`9`** in TUI, or **`bayan last --copy`**) for clean logical Unicode.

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
go test -v -count=1 ./...
```

The test suite verifies real Windows `ConPTY` child execution, captured Windows 11 ANSI/OSC 8 streams, byte-by-byte UTF-8/ESC chunking, exact Unicode Presentation Form shaping (`تم`, `اليومي`, `كلام`, `ملاحظة`, `على`, `نفّذ`), all 6 mixed Arabic/technical cases, bracket mirroring, double-pipe idempotence, and large (>100 KB) JSONL transcript parsing.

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
