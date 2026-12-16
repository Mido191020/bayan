> [!IMPORTANT]
> **bayan v1 is stable & frozen (maintenance-only).** Active development and the full new release (`CGO_ENABLED=0`, 8 Perso-Arabic scripts, WASM engine, Go SDK, and security hardening) have moved to **[Mido191020/bayan-v2](https://github.com/Mido191020/bayan-v2)**.

<div align="center">

# بيان · `bayan`

**Fix broken Arabic RTL & letter shaping directly inside Windows Terminal, VS Code, and PowerShell.**
*One zero-dependency Go binary. No browser windows. No C libraries. No binary patching.*

[![CI](https://github.com/Mido191020/bayan/actions/workflows/ci.yml/badge.svg)](https://github.com/Mido191020/bayan/actions/workflows/ci.yml)
[![Latest Release](https://img.shields.io/github/v/release/Mido191020/bayan?sort=semver)](https://github.com/Mido191020/bayan/releases)
[![License: MIT](https://img.shields.io/github/license/Mido191020/bayan)](./LICENSE)
[![Go Version](https://img.shields.io/github/go-mod/go-version/Mido191020/bayan)](./go.mod)

[Quickstart](#3-step-quickstart) · [What Works vs. Limits](#what-works-today-vs-known-limitations) · [Full Guide & Flags](./docs/QUICKSTART.md) · [Architecture](./docs/architecture/ARCHITECTURE.md)

</div>

![bayan before and after Arabic RTL rendering in Windows Terminal](./docs/assets/before-after.png)

<details>
<summary><strong>More real-world output:</strong> Tashkeel, Windows paths, JSON, <code>git commit</code>, Lam-Alef &amp; colored streaming</summary>

![bayan real-world Arabic showcase with tashkeel, Windows paths, JSON, git commit, and live streaming](./docs/assets/showcase.png)

</details>

> **بالعربية:** أداة طرفية خالصة (ملف `.exe` واحد بدون متصفح أو تبعيات خارجية) تصلح عرض اللغة العربية والتشكيل ولام ألف والنصوص التقنية المختلطة مباشرة داخل Windows Terminal و VS Code و PowerShell.

---

## What Works Today vs. Known Limitations

| Status | Scenarios | Notes |
|---|---|---|
| **Works Today** | **Piped CLI output** (`git log \| bayan -`, `claude -p "..." \| bayan -`, Python/Node scripts) | Retains line separation (`\r\n` normalized to `\n`); shapes Arabic/Persian/Urdu, Lam-Alef (`لا`), and Tashkeel. |
| **Works Today** | **Line-streaming commands** (`bayan run pwsh`, `bayan run <cmd>`, `bayan agy`) | Live ConPTY wrapper with automatic nested-run protection (`BAYAN_ACTIVE=1`); `Ctrl+Y` copies the latest **AGY** assistant response in clean logical Unicode. |
| **Works Today** | **Mixed RTL/LTR technical text, ANSI colors & links** | Isolates Windows/Unix paths, URLs, JSON, and CLI flags (UTS #55); preserves SGR colors and OSC 8 hyperlinks. |
| **Works Today** | **Safe terminal font repair** (`bayan doctor --fix`) | Appends `Courier New` fallback in Windows Terminal & VS Code `settings.json` with `[y/N]` prompt, JSONC comment preservation, and `.bayan.bak` backup. |
| **Known Limitation** | **Full-screen interactive TUIs** (interactive `claude`, `codex`, `vim`, `less`) | Full-screen apps entering Alt-Screen (`?1049h`) or detected redraw sequences pass through untouched so scrollback and layouts never corrupt. Pass `--bidi-mode=off` when guaranteed untouched pass-through is needed, or pipe print mode (`claude -p "..." \| bayan -`). |

---

## 3-Step Quickstart

### 1. Install (Zero Admin Required)

```powershell
# Option A: One-line PowerShell installer (release binary + SHA-256 verify + PATH)
irm https://raw.githubusercontent.com/Mido191020/bayan/main/install.ps1 | iex

# Option B: Scoop (deferred until bucket PAT is configured)
scoop bucket add bayan https://github.com/Mido191020/scoop-bayan
scoop install bayan

# Option C: Go 1.24+
go install github.com/Mido191020/bayan/cmd/bayan@latest
```

<details>
<summary>Build from source</summary>

```powershell
git clone https://github.com/Mido191020/bayan.git
Set-Location bayan
$env:CGO_ENABLED = "0"
go build -ldflags="-s -w" -o bayan.exe .\cmd\bayan
```

</details>

### 2. Fix Terminal Font Gaps (`bayan doctor --fix`)

Stock Windows Terminal uses `Cascadia Mono`, which omits Arabic Presentation Forms-B (`U+FE70–U+FEFF`). Run this once right after installing:

```powershell
bayan doctor --fix
```

This checks Windows Terminal (`face`) and VS Code (`terminal.integrated.fontFamily`) `settings.json`: when a font key exists, it asks `[y/N]` before appending `Courier New` as an Arabic fallback (leaving your English font unchanged), preserves JSONC comments, and saves a `settings.json.bayan.bak` backup. When an existing `settings.json` has no font key yet, `--fix` prints a JSON snippet for manual pasting without modifying the file or creating a backup.

### 3. Pipe or Run

```powershell
# Verify rendering in 5 seconds
bayan demo

# Pipe any CLI or AI print output
git log -n 10 --oneline | bayan -
claude -p "اشرح git rebase باختصار" | bayan -

# Wrap a live streaming shell or command
bayan run pwsh
bayan render .\notes.md
```

---

## More Documentation

- **[docs/QUICKSTART.md](./docs/QUICKSTART.md)** — Advanced flags (`--width`, `--bidi-mode`, `--accessible`), environment variables (`BAYAN_ACTIVE`, `BAYAN_BIDI_MODE`, `BAYAN_A11Y`), `bayan watch` / `bayan last --copy`, `bayan init pwsh`, and troubleshooting.
- **[docs/architecture/ARCHITECTURE.md](./docs/architecture/ARCHITECTURE.md)** & **[DESIGN.md](./docs/architecture/DESIGN.md)** — 6-stage pure-Go pipeline (`pkg/bidi`, `pkg/shaper`, `pkg/vt`), security & screen-reader guards, and zero-alloc ASCII fast-path benchmarks (`~18.8 µs/op` per 80-col Arabic line).
- **[docs/VERIFICATION_MATRIX.md](./docs/VERIFICATION_MATRIX.md)** — Adversarial & torture suites, ConPTY tests, and fuzzing targets (`go test -race ./...`).

## Accessibility (Screen-Reader First)

Most terminal Arabic/RTL workarounds reverse characters visually and emit Unicode Presentation Forms (`U+FE70–U+FEFF`), which breaks screen readers (NVDA, JAWS, Windows Narrator) and turns terminal output into unreadable gibberish for blind and visually impaired developers.

Bayan is designed to stay accessible out of the box:
- **Automatic detection on Windows:** Detects active screen readers via Windows accessibility APIs and automatically switches to logical-order passthrough.
- **Explicit override:** Pass `--a11y` (or `--accessible`) or set `BAYAN_ACCESSIBLE=1` to force clean, logical-order UTF-8 output so screen readers pronounce Arabic and mixed Arabic/English text naturally.
- **Security in `--a11y` mode:** In `render`, `last`, and `watch`, `--a11y` strips blocked OSC sequences (such as OSC 52 clipboard writes and color queries) while preserving clean, logical-order UTF-8; live `bayan run --a11y` uses direct passthrough for native screen-reader compatibility.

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

- Delete `bayan.exe` (and remove the optional snippet from `$PROFILE` if you ran `bayan init pwsh`).
- Restore original terminal settings anytime from `settings.json.bayan.bak`.

## Contributing, Security & License

Contributions and gnarly Arabic/RTL edge cases are welcome — see [CONTRIBUTING.md](./CONTRIBUTING.md), [CODE_OF_CONDUCT.md](./CODE_OF_CONDUCT.md), [SECURITY.md](./SECURITY.md), and [CHANGELOG.md](./CHANGELOG.md).

Licensed under the **MIT License** ([LICENSE](./LICENSE)).
