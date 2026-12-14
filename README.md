<div align="center">

# بيان · `bayan`

**Fix broken Arabic RTL & letter shaping directly inside Windows Terminal, VS Code, and PowerShell.**
*One zero-dependency Go binary. Zero browser windows. Zero C libraries. Zero binary patching.*

[![CI](https://github.com/Mido191020/bayan/actions/workflows/ci.yml/badge.svg)](https://github.com/Mido191020/bayan/actions/workflows/ci.yml)
[![Latest Release](https://img.shields.io/github/v/release/Mido191020/bayan?sort=semver)](https://github.com/Mido191020/bayan/releases)
[![License: MIT](https://img.shields.io/github/license/Mido191020/bayan)](./LICENSE)
[![Go Version](https://img.shields.io/github/go-mod/go-version/Mido191020/bayan)](./go.mod)

[60-Second Quickstart](./docs/QUICKSTART.md) · [Installation](#installation-guide) · [Usage](#usage--daily-workflows) · [Benchmarks & Architecture](#architecture--benchmarks) · [Launch Kit](./docs/MARKETING_LAUNCH_KIT.md)

</div>

---

> **بالعربية:** أداة طرفية خالصة (ملف `.exe` واحد بدون متصفح وبدون أي تبعيات خارجية) تصلح عرض اللغة العربية والتشكيل وأشكال لام ألف والنصوص التقنية المختلطة **مباشرة داخل نافذة Windows Terminal و VS Code و PowerShell** عبر تغليف `ConPTY` الحي أو تمرير المخرجات عبر الـ Pipe.

## See the Difference (Real Windows Terminal Output)

### Before vs. After
![bayan before and after Arabic RTL rendering in Windows Terminal](./docs/assets/before-after.png)

### Real-World Showcase: Tashkeel, Paths, JSON, `git commit`, Lam-Alef & Live Colored Streaming
![bayan real-world Arabic showcase with tashkeel, Windows paths, JSON, git commit, and live streaming](./docs/assets/showcase.png)

---

## Why `bayan`?

Windows Terminal's `AtlasEngine` lays out character cells strictly left-to-right. Whenever Arabic prose mixes with code, paths, JSON, or flags inside CLI tools and AI coding agents (`claude`, `codex`, `agy`, `pwsh`, `git`):

- Arabic words render backwards (`تم` → `مت`) and letters disconnect.
- `الـ` Lam-Alef ligatures break into mangled glyphs.
- Mixed technical tokens (`C:\dev\bayan\main.go`, `https://...`, `git commit -m`, `2026-12-14`, JSON) scramble into unreadable fragments.
- Mouse-selecting visually shaped text copies broken Presentation Forms instead of clean logical Unicode.

**`bayan` fixes all of this in-place at the terminal stream level**—with zero browser UI, zero external C libraries (`FriBidi`/`ICU`/`HarfBuzz`), and zero patching of target binaries.

---

## Installation Guide

### Step 1 — Install (Zero Admin Required)

Choose any of the 3 install channels:

#### Option A: One-Line PowerShell Installer (Recommended)
Downloads the latest release, verifies SHA-256 checksums, updates your User `PATH`, adds a Windows Terminal `"Bayan (Arabic / RTL)"` profile, and runs `bayan doctor`:
```powershell
irm https://raw.githubusercontent.com/Mido191020/bayan/main/install.ps1 | iex
```

#### Option B: Scoop
```powershell
scoop bucket add bayan https://github.com/Mido191020/scoop-bayan
scoop install bayan
```

#### Option C: Go Install (Go 1.24+)
```powershell
go install github.com/Mido191020/bayan/cmd/bayan@latest
```

#### Option D: Build from Source
```powershell
git clone https://github.com/Mido191020/bayan.git
Set-Location bayan
$env:CGO_ENABLED = "0"
go build -ldflags="-s -w" -o bayan.exe .\cmd\bayan
```

### Step 2 — Configure Arabic Fallback Font Safely (1 Command)

Stock Windows Terminal uses `Cascadia Mono`, which omits Arabic Presentation Forms-B (`U+FE70–U+FEFF`, `microsoft/cascadia-code#717`). Run:

```powershell
bayan doctor --fix
```

- Inspects both **Windows Terminal** (`settings.json`) and **VS Code** (`%APPDATA%\Code\User\settings.json`).
- Proposes appending `Courier New` (e.g., `"Cascadia Mono, Courier New"`) so your English coding font stays untouched while Arabic connects cleanly.
- **Always asks `[y/N]` confirmation** (pass `--yes` for non-interactive use), preserves JSONC comments (`//`, `/* */`), and creates a **`settings.json.bayan.bak`** backup first.

### Step 3 — Verify in 5 Seconds

```powershell
bayan demo
```

*(Optional)* Add PowerShell `$PROFILE` helpers (`agy-rtl`, `bay`, `Out-Bayan`) and UTF-8 console encoding:
```powershell
bayan init pwsh
```

---

## Usage & Daily Workflows

### 1. Live In-Place ConPTY Wrapper (`bayan run` / `bayan agy`)
Wrap **any** interactive CLI, shell, or AI coding agent directly inside one terminal tab with live Arabic RTL & shaping:

```powershell
bayan run claude          # Claude Code with live Arabic RTL & shaping
bayan run codex           # OpenAI Codex CLI
bayan run pwsh            # PowerShell session with live Arabic RTL
bayan agy                 # Antigravity CLI in-place
bayan agy -c              # Continue last conversation
```

- **Full-Screen TUI Safe:** Automatically bypasses raw on Alt-Screen (`?1049h`/`?1047h`/`?47h`) and synchronized inline-redraw (`?2026h`) frames so `vim`, `less`, and spinners never corrupt scrollback.
- **Nested Run Protection:** Sets `BAYAN_ACTIVE=1` automatically so nested `bayan` sessions never double-shape.
- **Lossless Logical Copy:** Press **`Ctrl+Y`** inside `bayan agy` to copy the latest assistant turn in pure logical Unicode (`CF_UNICODETEXT`).

### 2. Pipe Any CLI Output (`git log`, logs, scripts)
Piped stdin (`-`) preserves every line break verbatim:

```powershell
git log -n 10 --oneline | bayan --width 80 -
"خطأ 404: الملف C:\dev\bayan\main.go غير موجود" | bayan --width 78 -
bayan render .\notes.md
```

### 3. Live Split-Pane TUI (`bayan` / `bayan watch`)
```powershell
bayan                           # Track active conversation
bayan watch -c <conversationId> # Watch a specific conversation
bayan last --copy               # Print last turn + copy clean logical Markdown
```

| Key | Action |
|---|---|
| `↑` / `↓` or `k` / `j` | Scroll vertically |
| `[` / `]` | Previous / next turn |
| `c` | Copy selected turn as **clean logical Markdown** |
| `1`–`9` | Copy fenced code block `#1`..`#9` verbatim |
| `r` | Toggle **BiDi Shaped** vs **RAW Logical** |
| `s` / `f` | Session switcher / Auto-follow |
| `q` / `Esc` / `Ctrl+C` | Exit cleanly |

### 4. Diagnostics, Accessibility & Overrides
```powershell
bayan doctor                              # 10-point diagnostic + WT/font/codepage/ConPTY check
bayan doctor --fix                        # Opt-in safe JSONC font repair (WT & VS Code)
bayan run --bidi-mode=auto|force|off cmd  # Override passive detection
bayan run --accessible cmd                # Raw logical passthrough for screen readers (NVDA / Narrator)
```

---

## Core Capabilities (v1.0)

| Area | What `bayan` Delivers |
|---|---|
| **BiDi & Shaping (`pkg/bidi`, `pkg/shaper`)** | Pure-Go Unicode UAX #9 engine, contextual Arabic/Persian/Urdu shaping, 1-cell Lam-Alef (`لا لأ لإ لآ`), zero-width Harakat/Tashkeel, UTS #55 LTR isolation (URLs, Windows/Unix paths, JSON, CLI flags), and Reorder Barriers (`│`/`┃`/`║`). |
| **VT500 Stream Engine (`pkg/vt`)** | Zero-alloc pure-ASCII fast path, CSI `?2026h/l` 1s watchdog, OSC 133 semantic zones, OSC 8 hyperlink preservation (`id=bN`), Alt-Screen auto-bypass, and **1.2M+ fuzz executions with 0 crashes**. |
| **Security Guards (`internal/security`)** | CVE-2021-42574 Trojan Source override/isolate closing, Unicode Tag (`U+E0000–U+E007F`) scrubber, Zalgo combining-mark cap (max 4), OSC `10/11/12;?` color-query leak guard, and 1 MiB unfinished-line ceiling. |
| **Accessibility (`internal/a11y`)** | Automatic Windows screen reader detection (`SPI_GETSCREENREADER`, `Narrator.exe`, `SPI_GETHIGHCONTRAST`, `NO_COLOR`, `--a11y`) yielding natural logical Arabic. |
| **Safe Font Repair (`internal/doctor`)** | Pure-Go OpenType `cmap`/`post`/`hmtx`/`name` parser + opt-in JSONC-safe `bayan doctor --fix` for Windows Terminal & VS Code with `.bayan.bak` backups. |

---

## Architecture & Benchmarks

### Performance (PGO-Optimized, Pure Go 1.24, `CGO_ENABLED=0`)
- **Pure-ASCII Fast Path (`BenchmarkASCIIFastPath`):** `0 allocs/op`
- **80-Column Arabic Line (`BenchmarkArabicLine80`):** `~18.8 µs/op`
- **Root `go.mod` external dependencies:** `0`

### Option E Split-Guarantee Data Flow
```text
Child Process (CLI / AI Agent) --> ConPTY (Win32 CreatePseudoConsole + Job Object)
                                         |
                                         v
                         bayan (Pure Go 1.24, CGO_ENABLED=0)
                    +-------------------------------------------+
                    | VT500 Parser + 3-Mode Option E Split Gate |
                    +-------------+---------------+-------------+
                       BYPASS     |               |    FILTER
                 (Alt-Screen,     v               v   (Prose & Pipes)
                  ?2026h redraw, Raw Passthrough  UAX #9 + Shaper +
                  DSR/DA, off)   (0 mutation)     Security/A11y Guards
                    +-------------+---------------+-------------+
                                         |
                                         v
                    Host Terminal (Windows Terminal / VS Code / etc.)
```

### Verification & Test Suite
```powershell
go vet ./...
go test -race ./...
```
- **100-Case Adversarial Corpus** (`testdata/adversarial_100.json`) + **100-Case Torture Suite** (`testdata/torture_100.json`)
- **1,000-Case Deterministic Stress Harness** (`internal/bidi/stress_1000_test.go`)
- **Live Win32 ConPTY Tests** (`internal/pty/conpty_windows_test.go`)
- **Isolated 2D VT Cell-Grid Oracle** (`test/vtharness`)
- **Go Fuzz Targets** (`pkg/vt`, `internal/bidi`)

---

## Accessibility (Screen-Reader First)

Most terminal Arabic/RTL workarounds reverse characters visually and emit Unicode Presentation Forms (`U+FE70–U+FEFF`), which breaks screen readers (NVDA, JAWS, Windows Narrator) and turns terminal output into unreadable gibberish for blind and visually impaired developers.

Bayan is designed to stay accessible out of the box:
- **Automatic detection on Windows:** Detects active screen readers via Windows accessibility APIs and automatically switches to logical-order passthrough.
- **Explicit override:** Pass `--a11y` (or `--accessible`) or set `BAYAN_ACCESSIBLE=1` to force clean, logical-order UTF-8 output so screen readers pronounce Arabic and mixed Arabic/English text naturally.
- **Security stays active:** Even in `--a11y` mode, Bayan continues stripping dangerous terminal escape injections (OSC 52 clipboard writes, Trojan Source `RLO`/`LRO` overrides, and invisible LLM prompt-injection tags).

## RTL Language Support & Roadmap

Bayan's core engine implements the Unicode Bidirectional Algorithm (UAX #9) and UTS #55 technical-span isolation, laying the groundwork for multiple right-to-left developer communities:

| Language | Status | Notes |
| :--- | :--- | :--- |
| **Arabic (العربية)** | **Supported (v1.0)** | Full contextual shaping, Lam-Alef ligatures, Quranic marks, mixed code/path isolation |
| **Persian / Farsi (فارسی)** | **In Progress (v1.1 Roadmap)** | Shares UAX #9 & Arabic-script shaping; dedicated golden test vectors for Persian letters (`پ`, `چ`, `ژ`, `گ`, `ک`, `ی`) and `docs/i18n/fa/` quickstart planned next |
| **Hebrew (עברית) & Urdu (اردو)** | **Planned** | UAX #9 reordering supported; language-specific test suites and guides on the roadmap |

Contributions of native golden test cases (especially for Persian/Farsi) are welcome—see [CONTRIBUTING.md](CONTRIBUTING.md).

## Privacy & Code Signing Policy

- **Privacy Policy:** Bayan runs 100% locally and offline. It collects **zero telemetry**, makes **zero network requests**, and never transmits terminal input, output, or clipboard contents to any third party.
- **Code Signing Policy:** Free code signing provided by [SignPath.io](https://signpath.io/), certificate by [SignPath Foundation](https://signpath.org/) *(application submitted)*. Release binaries are built reproducibly from public source via GitHub Actions with maintainer review and approval (`Authors / Reviewers / Approvers`: `@Mido191020`).

## Uninstall / Rollback

- Delete `bayan.exe` and remove the optional snippet from your PowerShell `$PROFILE`.
- If you ran `bayan doctor --fix`, restore your original terminal settings anytime from `settings.json.bayan.bak`.

---

## Contributing, Security & License

Contributions and gnarly Arabic/RTL test cases are welcome! See [CONTRIBUTING.md](./CONTRIBUTING.md), [CODE_OF_CONDUCT.md](./CODE_OF_CONDUCT.md), [SECURITY.md](./SECURITY.md), and [CHANGELOG.md](./CHANGELOG.md).

Distributed under the **MIT License** ([LICENSE](./LICENSE)).
