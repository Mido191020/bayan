# Bayan · بيان

Read Arabic, Persian and Urdu alongside code, paths and commands in Windows terminals.
Bayan uses Windows ConPTY, Unicode bidirectional ordering (UAX #9) and contextual letter shaping to display shell and AI CLI output in place. It ships as a single Go executable with no external runtime dependencies (`CGO_ENABLED=0`).

> [!IMPORTANT]
> **[Bayan v2 is in active development](https://github.com/Mido191020/bayan-v2).** Head there for the cross-platform CLI, pure-Go SDK and WebAssembly work for xterm.js.
> This repository remains the official home of **[stable v1 releases](https://github.com/Mido191020/bayan/releases/latest)** for Windows users.

[3-step quickstart](#3-step-quickstart) · [Usage](#usage) · [Limitations](#limitations) · [CLI reference](docs/QUICKSTART.md) · [Changelog](CHANGELOG.md)

**بالعربية** — يعرض «بيان» النصوص العربية والفارسية والأردية في الطرفية بحروف متصلة، ويحافظ على ترتيب الأوامر ومسارات الملفات داخل السطر نفسه.

![Windows Terminal showing the same Arabic output before and after Bayan joins letters and reorders the line](docs/assets/before-after.png)

## Which version should I use?

| | Bayan v1 (this repository) | [Bayan v2](https://github.com/Mido191020/bayan-v2) |
|---|---|---|
| Choose it for | Reading command output on Windows | Building RTL support into an app or terminal |
| Status | [v0.4.2](https://github.com/Mido191020/bayan/releases/tag/v0.4.2) · stable, maintenance only | Preview · active development |
| Runtime | Windows ConPTY wrapper and text filter | Cross-platform CLI, Go SDK and WASM engine |
| Security | Filters selected terminal escapes in rendered output | Dedicated escape and BiDi sanitizer (`bayan-guard`) planned |
| License | [MIT](LICENSE) | [MIT](https://github.com/Mido191020/bayan-v2/blob/main/LICENSE) |

For Go integrations, start with [`pkg/bidi`](https://github.com/Mido191020/bayan-v2/tree/main/pkg/bidi) for text ordering and [`pkg/shaper`](https://github.com/Mido191020/bayan-v2/tree/main/pkg/shaper) for letter forms. The v2 VT parser is internal. For browser terminals, see the [WASM engine](https://github.com/Mido191020/bayan-v2/tree/main/cmd/bayan-wasm).

## 3-step quickstart

### 1. Install Bayan

In PowerShell, use [Scoop](https://github.com/Mido191020/scoop-bayan) to install the stable CLI.

```powershell
scoop bucket add bayan https://github.com/Mido191020/scoop-bayan
scoop install bayan
```

Alternatively, download the [Windows ZIP for AMD64 or ARM64](https://github.com/Mido191020/bayan/releases/tag/v0.4.2), extract it and add the folder containing `bayan.exe` to your `PATH`. With Go 1.24 or later, you can install the same release from source.

```powershell
go install github.com/Mido191020/bayan/cmd/bayan@v0.4.2
```

### 2. Check your terminal font

```powershell
bayan doctor
```

Bayan needs a font or fallback that covers Arabic Presentation Forms-B, including the lam-alef ligature (`U+FEFB`). If you see empty boxes, check the font coverage reported by `doctor`. If the letters appear but words run in the wrong direction, compare the demo below with your application. The font check alone cannot diagnose text ordering.

On Windows, `bayan doctor --fix` can add Courier New as a fallback in Windows Terminal or VS Code. It asks before editing and saves a `settings.json.bayan.bak` backup. If the font key is absent, it prints a snippet you can apply manually.

### 3. Try a mixed line

```powershell
bayan demo
'افتح الملف C:\src\main.go ثم شغّل go test' | bayan -
```

Look for joined Arabic letters. The path `C:\src\main.go` and command `go test` should each read left to right.

## Usage

Use `bayan -` for a single stream of text, or `bayan run` to wrap a shell on Windows.

```powershell
git log -n 10 --oneline | bayan -
claude -p "اشرح آخر تعديل باختصار" | bayan -
bayan render .\notes.md
bayan run pwsh
```

For Claude Code, Codex, Gemini CLI or OpenCode, choose a mode that prints plain text and pipe its output through `bayan -`. The filter works on the resulting text stream, so it needs no integration with the AI service.

Bayan shapes Arabic, Persian and Urdu letters, handles lam-alef and Arabic vowel marks, and keeps technical spans such as URLs and flags readable. It preserves ANSI colors and OSC 8 hyperlinks.

<details>
<summary>See examples with vowel marks, paths, JSON and colored output</summary>

![Arabic terminal examples with technical text and streaming output](docs/assets/showcase.png)

</details>

## Limitations

- **Full-screen apps.** Bayan passes alternate-screen output through unchanged to preserve cursor positions. In an editor such as Vim, use its own Arabic support (`vim -A` where available). Interactive AI dashboards may also bypass shaping.
- **Unix shells.** On Linux and macOS, `bayan run` launches the command directly. Pipe text through `bayan -` to transform it.
- **Screen readers and data processing.** Visual output can differ from the original Unicode text. Keep the original stream for scripts and search. Use `bayan run --a11y pwsh` for logical-order output with a screen reader.

## Architecture

On Windows, the [ConPTY wrapper](internal/pty) captures output from the child process. The [text pipeline](internal/bidi) separates terminal controls from text, protects left-to-right spans, and applies contextual shaping and bidirectional ordering before writing to the terminal.

See the [architecture guide](docs/architecture/ARCHITECTURE.md), [design notes](docs/architecture/DESIGN.md) and [verification matrix](docs/VERIFICATION_MATRIX.md).

## Privacy and code signing

Bayan processes terminal text locally and collects no telemetry. Commands you run through Bayan, including AI clients, may communicate with their own services.

The project has applied for free code signing through [SignPath.io](https://signpath.io/) and the [SignPath Foundation](https://signpath.org/). The maintainer [@Mido191020](https://github.com/Mido191020) reviews and approves releases.

## Contributing and security

For rendering issues, include a minimal input, expected output, terminal and font. Remove secrets from examples and screenshots. See the [contribution guide](CONTRIBUTING.md) and [code of conduct](CODE_OF_CONDUCT.md).

Report vulnerabilities privately using the [security policy](SECURITY.md).

## License

Bayan is released under the [MIT License](LICENSE).
