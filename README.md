<div align="center">

# بيان · `bayan` (v1)

**Stable Windows ConPTY Arabic RTL & letter-shaping CLI for Windows Terminal, VS Code, and PowerShell.**
*Single pure-Go (`CGO_ENABLED=0`) binary. Zero external dependencies. No WSL2. No terminal patches.*

[![CI](https://github.com/Mido191020/bayan/actions/workflows/ci.yml/badge.svg)](https://github.com/Mido191020/bayan/actions/workflows/ci.yml)
[![Latest Release](https://img.shields.io/github/v/release/Mido191020/bayan?sort=semver)](https://github.com/Mido191020/bayan/releases)
[![License: MIT](https://img.shields.io/github/license/Mido191020/bayan)](./LICENSE)
[![Go Version](https://img.shields.io/github/go-mod/go-version/Mido191020/bayan)](./go.mod)

[Which Version? (v1 vs v2)](#which-version-should-i-use-v1-vs-v2) · [Quickstart](#3-step-quickstart) · [Full Guide & Flags](./docs/QUICKSTART.md) · [Architecture](./docs/architecture/ARCHITECTURE.md)

</div>

> **بالعربية:** أداة طرفية مستقرة لنظام ويندوز (ملف `.exe` واحد بدون تبعيات خارجية أو WSL2) تصلح عرض اللغة العربية والتشكيل ولام ألف والنصوص التقنية المختلطة مباشرة داخل Windows Terminal و VS Code و PowerShell.

![bayan before and after Arabic RTL rendering in Windows Terminal](./docs/assets/before-after.png)

### Live Demo Video

[![Watch Bayan in Action on YouTube](https://img.youtube.com/vi/YzhYHqYjnKw/maxresdefault.jpg)](https://www.youtube.com/watch?v=YzhYHqYjnKw)

*(Click thumbnail to watch Bayan live on YouTube)*

<details>
<summary><strong>More real-world output:</strong> Tashkeel, Windows paths, JSON, <code>git commit</code>, Lam-Alef &amp; colored streaming</summary>

![bayan real-world Arabic showcase with tashkeel, Windows paths, JSON, git commit, and live streaming](./docs/assets/showcase.png)

</details>

---

## Which version should I use? (`v1` vs `v2`)

| Aspect | [`Mido191020/bayan`](https://github.com/Mido191020/bayan) (`v1` — `v0.4.2`) | [`Mido191020/bayan-v2`](https://github.com/Mido191020/bayan-v2) (`v2` — active) |
| --- | --- | --- |
| **Status** | Stable maintenance (Windows ConPTY CLI) | Active development (CLI, Go SDK, WASM engine) |
| **Platforms** | Windows (ConPTY) | Windows (ConPTY), Linux (PTY), macOS (PTY), Browser/WASM |
| **Scripts** | Arabic | 8 Perso-Arabic scripts (`ar`, `fa`, `ur`, `ckb`, `ps`, `sd`, `ms-Arab`, `ug`) |
| **BiDi & Shaping** | Practical Arabic shaper + BiDi proxy | Unicode 18.0.0 UAX #9 BiDi + contextual shaper + VT shadow grid |
| **Developer APIs** | CLI and importable Go packages (`pkg/bidi`, `pkg/shaper`, `pkg/vt`) | CLI (`cmd/bayan-v2`), Go SDK (`pkg/bidi`, `pkg/shaper`, `pkg/docbidi`), WASM (`cmd/bayan-wasm`, `@bayan/xterm-rtl-addon`) |
| **Best for** | Ready-to-download Windows `.zip` / `install.ps1` Arabic CLI | Cross-platform shells, 8-script support, Go PDF/invoice/receipt SDK, or zero-CDN browser/WASM integration |

---

## What Works Today vs. Known Limitations

| Status | Scenarios | Notes |
| --- | --- | --- |
| **Works Today** | **Piped CLI output** (`git log \| bayan -`, `claude -p "..." \| bayan -`, Python/Node scripts) | Retains line separation (`\r\n` normalized to `\n`); shapes Arabic, Lam-Alef (`لا`), and Tashkeel. |
| **Works Today** | **Line-streaming commands** (`bayan run pwsh`, `bayan run <cmd>`, `bayan agy`) | Live ConPTY wrapper with automatic nested-run protection (`BAYAN_ACTIVE=1`); `Ctrl+Y` copies the latest **AGY** assistant response in clean logical Unicode. |
| **Works Today** | **Mixed RTL/LTR technical text, ANSI colors & links** | Isolates Windows/Unix paths, URLs, JSON, and CLI flags (UTS #55); preserves SGR colors and OSC 8 hyperlinks. |
| **Works Today** | **Safe terminal font repair** (`bayan doctor --fix`) | Appends `Courier New` fallback in Windows Terminal & VS Code `settings.json` with `[y/N]` prompt, JSONC comment preservation, and `.bayan.bak` backup. |
| **Known Limitation** | **Full-screen interactive TUIs** (interactive `claude`, `codex`, `vim`, `less`) | Full-screen apps entering Alt-Screen (`?1049h`) or detected redraw sequences pass through untouched so scrollback and layouts never corrupt. Pass `--bidi-mode=off` when guaranteed untouched pass-through is needed, or pipe print mode (`claude -p "..." \| bayan -`). |

---

## 3-Step Quickstart

### 1. Install (Zero Admin Required)

```powershell
# Option A: One-line PowerShell installer (release binary + SHA-256 verify + User PATH)
irm https://raw.githubusercontent.com/Mido191020/bayan/main/install.ps1 | iex

# Option B: Download prebuilt Windows .zip from GitHub Releases
# https://github.com/Mido191020/bayan/releases/tag/v0.4.2

# Option C: Go 1.24+
go install github.com/Mido191020/bayan/cmd/bayan@v0.4.2
# This tag reports v0.4.0 via --version. Check the installed module instead.
go version -m (Get-Command bayan.exe).Source
```

<details>
<summary>Build from source (Defender-safe Windows build)</summary>

```powershell
git clone https://github.com/Mido191020/bayan.git
Set-Location bayan
$env:CGO_ENABLED = "0"
go build -trimpath -o bayan.exe .\cmd\bayan
```

> **Note:** Do not strip symbols or pack Windows `.exe` builds (avoid `-s -w`, UPX, or garble), as stripped Go binaries can trigger Windows Defender `Wacatac!ml` false positives.

</details>

### 2. Fix Terminal Font Gaps (`bayan doctor --fix`)

Stock Windows Terminal uses **`Cascadia Mono`**, which omits Arabic Presentation Forms-B (`U+FE70–U+FEFF`). Pair it with an Arabic fallback font such as **`Courier New`** or **`Noto Sans Mono`** by running:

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

## Language Support

| Language / Script | `bayan` v1 (`v0.4.2`) | `bayan-v2` |
| :--- | :--- | :--- |
| **Arabic (العربية)** | **Supported** (contextual shaping, Lam-Alef ligatures, Tashkeel, mixed code/path isolation) | **Supported** (Unicode 18.0.0 UAX #9 + contextual shaper) |
| **Persian, Urdu, Kurdish, Pashto, Sindhi, Uyghur, Jawi** | Not targeted in v1 maintenance | **Supported (8 Perso-Arabic scripts)** in [`Mido191020/bayan-v2`](https://github.com/Mido191020/bayan-v2) |

---

## Accessibility (Screen-Reader First)

Most terminal Arabic/RTL workarounds reverse characters visually and emit Unicode Presentation Forms (`U+FE70–U+FEFF`), which breaks screen readers (NVDA, JAWS, Windows Narrator).

Bayan stays accessible out of the box:
- **Automatic detection on Windows:** Detects active screen readers via Windows accessibility APIs and switches to logical-order passthrough.
- **Explicit override:** Pass `--a11y` (or `--accessible`) or set `BAYAN_ACCESSIBLE=1` to force clean, logical-order UTF-8 output.
- **Security in `--a11y` mode:** In `render`, `last`, and `watch`, `--a11y` strips blocked OSC sequences (such as OSC 52 clipboard writes and color queries) while preserving clean, logical-order UTF-8; live `bayan run --a11y` uses direct passthrough for native screen-reader compatibility.

## More Documentation

- **[docs/QUICKSTART.md](./docs/QUICKSTART.md)** — Advanced flags (`--width`, `--bidi-mode`, `--accessible`), environment variables (`BAYAN_ACTIVE`, `BAYAN_BIDI_MODE`, `BAYAN_A11Y`), `bayan watch` / `bayan last --copy`, `bayan init pwsh`, and troubleshooting.
- **[docs/architecture/ARCHITECTURE.md](./docs/architecture/ARCHITECTURE.md)** & **[docs/architecture/DESIGN.md](./docs/architecture/DESIGN.md)** — Pure-Go pipeline, security & screen-reader guards, and zero-alloc ASCII fast-path benchmarks.
- **[docs/VERIFICATION_MATRIX.md](./docs/VERIFICATION_MATRIX.md)** — Adversarial & torture suites, ConPTY tests, and fuzzing targets (`go test -race ./...`).

## Privacy & Code Signing Policy

- **Privacy Policy:** Bayan runs 100% locally and offline. It collects **zero telemetry**, makes **zero network requests**, and never transmits terminal input, output, or clipboard contents to any third party.
- **Code Signing Policy:** Free code signing provided by [SignPath.io](https://signpath.io/), certificate by [SignPath Foundation](https://signpath.org/) *(application submitted)*. Release binaries are built reproducibly from public source via GitHub Actions with maintainer review and approval (`Authors / Reviewers / Approvers`: `@Mido191020`).

## Uninstall / Rollback

- Delete `bayan.exe` (and remove the optional snippet from `$PROFILE` if you ran `bayan init pwsh`).
- Restore original terminal settings anytime from `settings.json.bayan.bak`.

## Contributing, Security & License

Contributions and Arabic/RTL edge cases are welcome — see [CONTRIBUTING.md](./CONTRIBUTING.md), [CODE_OF_CONDUCT.md](./CODE_OF_CONDUCT.md), [AI_POLICY.md](./AI_POLICY.md), [SECURITY.md](./SECURITY.md), and [CHANGELOG.md](./CHANGELOG.md).

Licensed under the **MIT License** ([LICENSE](./LICENSE)).
