# بيان · `bayan` — Pure-Terminal Arabic Shaping, BiDi Engine & Live AGY Viewer for Windows PowerShell

**`bayan`** (بيان — *clarity & expression*) is an MIT-licensed, zero-dependency, pure-Go (`CGO_ENABLED=0`) terminal toolkit that fixes Arabic Right-to-Left (RTL) rendering directly inside **Windows Terminal** and **PowerShell**—with **zero browser windows**, zero external C libraries (`FriBidi`/`ICU`/`HarfBuzz` not required), and zero binary patching of `agy.exe` or `WindowsTerminal.exe`.

أداة طرفية خالصة (Pure Terminal — ملف `.exe` واحد بدون متصفح وبدون تبعيات خارجية) لمعالجة عرض اللغة العربية والمحتوى التقني المختلط داخل **Windows Terminal** و **PowerShell**، مع واجهة حية لمتابعة محادثات **Antigravity CLI (`agy`)** ونسخ نظيف يحفظ النص الأصلي والأكواد بدون عكس.

---

## Why Arabic Breaks in Windows Terminal (and How `bayan` Fixes It)

1. **The Problem:** Windows Terminal's `AtlasEngine` draws character cells strictly left-to-right, reversing Arabic words (`تم` → `مت`) and folding `الـ` ligatures into broken backslashes (`\`). Meanwhile, `agy.exe` is a statically compiled Go binary (`bubbletea` + `glamour`) with no rendering hooks, and terminal reversal hacks poison the clipboard when you copy text.
2. **How `bayan` Solves It Inside the Terminal:**
   - **Pure-Go Contextual Arabic Shaper (`internal/bidi/shaper.go`):** Maps every Arabic/Persian letter to its contextual Isolated/Initial/Medial/Final presentation glyph, collapses `ل + ا/أ/إ/آ` into proper 1-cell Lam-Alef ligatures (fixing the `\` bug), and keeps zero-width Harakat/Shadda (`نفّذ`) attached cleanly.
   - **Logical Wrapping + Technical Token Isolation (`internal/bidi/line.go`):** Protects Windows paths (`C:\Users\...`), Unix paths (`~/...`), URLs, ISO dates (`2026-11-25`), decimals (`2.0`), CLI flags (`--output-format`), and SQL expressions (`FILTER (WHERE ...)`, `COUNT(*)`) as atomic LTR runs, wraps RTL paragraphs in logical order *before* visual reordering, mirrors paired brackets `() [] {}`, and aligns RTL prose flush-right.
   - **Lossless Logical Clipboard:** Reads `~/.gemini/antigravity-cli` strictly read-only. Pressing `c` (copy turn Markdown) or `1`–`9` (copy fenced code block) writes the **untouched logical Unicode** directly to the Windows Clipboard (`CF_UNICODETEXT`)—zero reversed glyphs!
   - **Double-Reversal Guard:** Automatically detects already-shaped output so piping `bayan | bayan` never reverses text twice.

---

## Windows & PowerShell Setup

### 1. Build Single-Binary `.exe`
```powershell
Set-Location C:\dev\bayan
$env:CGO_ENABLED = "0"
go build -ldflags="-s -w" -o bayan.exe .\cmd\bayan
```

### 2. Install into Your PowerShell `$PROFILE`
Run `bayan init pwsh` and paste its output into `$PROFILE` (`notepad $PROFILE`):

```powershell
.\bayan.exe init pwsh
```

This configures UTF-8 console/pipeline encoding (`[Console]::OutputEncoding` & `$OutputEncoding`) for both PowerShell 5.1 and PowerShell 7+, plus convenient commands:
- `bayan` — Launch interactive live split-pane TUI
- `bay` / `Out-Bayan` — Pipe any PowerShell output through `bayan`
- `agy-ar "سؤالك"` — Run `agy -p` and render Arabic response cleanly in PowerShell

---

## Usage & Workflows (100% Inside PowerShell / Windows Terminal)

### 1. Live Split-Pane TUI (`bayan` / `bayan watch`)
Press **`Alt + Shift + D`** in Windows Terminal to split your pane: run `agy` on the left and `bayan` on the right.

| Key | Action |
|---|---|
| `↑` / `↓` or `k` / `j` | Scroll vertically |
| `PgUp` / `PgDn`, `Home` / `End` | Page / jump to top or bottom |
| `[` / `]` | Select previous / next turn |
| `c` | Copy selected turn's **untouched logical Markdown** to Windows Clipboard |
| `1`–`9` | Copy fenced code block `#1`..`#9` verbatim to Windows Clipboard |
| `r` | Toggle **BiDi Shaped** vs **RAW Logical** (easy disable) |
| `s` | Open Session Switcher across your AGY conversations |
| `f` | Toggle Live Auto-Follow |
| `q` / `Esc` / `Ctrl+C` | Exit cleanly back to PowerShell |

### 2. Print Latest AGY Response Directly in PowerShell
```powershell
bayan last                  # Render latest assistant response in PowerShell scrollback
bayan last -n 3             # Render last 3 turns
bayan last --copy           # Render + copy clean logical Markdown to clipboard
bayan last --raw            # Print raw logical Markdown (BiDi disabled)
```

### 3. PowerShell Pipeline & File Rendering
```powershell
agy -p "اشرح لي الفرق بين WHERE و FILTER في PostgreSQL" | bayan
"المسار: C:\Users\Mido\Downloads\Hermes-Mind-OS" | bayan
Get-Content .\notes.md -Raw | Out-Bayan
bayan render .\notes.md
bayan demo                  # Verify all 6 mixed Arabic/SQL/Windows-path cases
```

---

## Verification & Tests

```powershell
Set-Location C:\dev\bayan
$env:CGO_ENABLED = "0"
go vet ./...
go test -v ./...
```

Tests verify:
- Exact Unicode Presentation Form shaping (`تم`, `اليومي`, `كلام`, `ملاحظة`, `على`, `نفّذ` with zero-width Shadda).
- All 6 mixed Arabic + technical test cases (`Daily_Progress_Log.md`, `git status`, `2026-11-25`, `2.0`, `C:\Users\Mido\Downloads\Hermes-Mind-OS`, `FILTER (WHERE ...)`, `COUNT(*)`).
- Bracket mirroring (`(PostgreSQL)`), top-to-bottom multi-line RTL wrapping, fenced LTR SQL code boxes, double-pipe idempotence (`bayan | bayan`), and `--raw` / `DisableBiDi` toggle.
- AGY transcript `<USER_REQUEST>` extraction, large (>100 KB) `transcript_full.jsonl` lines, partial EOF tolerance, and `ExtractCodeBlocks`.

---

## Documented Scope & Limitations (v0.2.0)

- **AGY Step Mirror & PowerShell Filter, Not a ConPTY Hook:** Interactive `bayan` mirrors AGY turns as `agy.exe` flushes steps to `transcript_full.jsonl`; it does not hijack `agy.exe`'s own raw ConPTY screen buffer.
- **Mouse-Drag Copy in Terminal:** Because Windows Terminal's native screen buffer stores the glyphs printed to it, mouse-dragging across shaped Arabic text selects visual Presentation Forms. Always use **`c`**, **`1`–`9`**, or **`bayan last --copy`** for 100% lossless logical Unicode copy-paste.
- **Font Requirement:** For crisp connecting Arabic glyphs and box characters inside Windows Terminal, use a monospace font with Arabic Presentation Forms coverage such as `Cascadia Mono`, `DejaVu Sans Mono`, or `Vazir Code`.

---

## Uninstall / Rollback

`bayan` writes **zero** files inside `agy.exe`, `~/.gemini/antigravity-cli`, or Windows Terminal.
To remove completely: delete `C:\dev\bayan\bayan.exe` (or `C:\dev\bayan`) and remove the optional snippet from `$PROFILE`.

---

## License & Acknowledgments

Distributed under the **MIT License**. See [LICENSE](./LICENSE).

Written 100% from scratch in pure Go (zero copied source code). Architectural research and edge-case design were informed by studying:
- [`ofekbetzalel/claude-code-cli-rtl`](https://github.com/ofekbetzalel/claude-code-cli-rtl)
- [`MohammedSaud404/rtl-terminal`](https://github.com/MohammedSaud404/rtl-terminal)
- [`RustNegar/dosu`](https://github.com/RustNegar/dosu)
- [`AmirAliManzar/WindowsTerminal-RTL`](https://github.com/AmirAliManzar/WindowsTerminal-RTL)
