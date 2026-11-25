# بيان · `bayan` — Single-Window ConPTY Arabic Fix, Live TUI & PowerShell Toolkit

**`bayan`** (بيان — *clarity & expression*) is an MIT-licensed, zero-dependency, pure-Go (`CGO_ENABLED=0`) terminal toolkit that fixes Arabic Right-to-Left (RTL) rendering **directly inside Windows Terminal & PowerShell**—with **zero browser windows**, zero external C libraries (`FriBidi`/`ICU`/`HarfBuzz`), and zero binary patching of `agy.exe` or `WindowsTerminal.exe`.

أداة طرفية خالصة (Pure Terminal — ملف `.exe` واحد بدون متصفح وبدون تبعيات خارجية) تصلح عرض اللغة العربية والمحتوى التقني المختلط **مباشرة داخل نفس نافذة `agy` في PowerShell** عبر تغليف `ConPTY`، بالإضافة لمتصفح طرفي حي وفلاتر للـ Pipeline.

---

## Why Arabic Breaks in Windows Terminal (and How `bayan` Fixes It)

1. **The Problem:** Windows Terminal's `AtlasEngine` draws character cells strictly left-to-right, reversing Arabic words (`تم` → `مت`) and folding `الـ` ligatures into broken backslashes (`\`). Meanwhile, `agy.exe` is a statically compiled Go binary (`bubbletea` + `glamour`) with no rendering hooks.
2. **How `bayan` Solves It In Place (`v0.3.0`):**
   - **Single-Window `ConPTY` Wrapper (`bayan agy` / `bayan run`):** Spawns `agy` inside a pure-Go Win32 `CreatePseudoConsole` session, intercepting completed VT/ANSI lines in real time (`StreamFilter`), preserving ANSI pill colors, OSC 8 hyperlinks, and `ConPTY` `\x1b[<N>C` spacing while shaping Arabic and isolating LTR paths/SQL/commands.
   - **Pure-Go Contextual Arabic Shaper (`internal/bidi/shaper.go`):** Maps Arabic/Persian letters to Isolated/Initial/Medial/Final glyphs, merges `ل + ا/أ/إ/آ` into 1-cell Lam-Alef ligatures (eliminating the `\` bug), and keeps Harakat/Shadda (`نفّذ`) zero-width.
   - **Technical Token Isolation & UAX #9 Reordering (`internal/bidi/ansi_stream.go`, `line.go`):** Keeps Windows paths (`C:\Users\...`), Unix paths (`~/...`), URLs, ISO dates (`2026-11-25`), decimals (`2.0`), CLI flags, and SQL (`FILTER (WHERE ...)`, `COUNT(*)`) strictly LTR inside RTL prose, protects interactive `> ` prompts, and mirrors paired brackets `() [] {}`.
   - **Lossless Logical Clipboard:** Press **`Ctrl+Y`** inside `bayan agy` (or **`c`** / **`1`–`9`** in the `bayan watch` TUI, or **`bayan last --copy`**) to copy **untouched logical Unicode Markdown/code** straight to the Windows Clipboard (`CF_UNICODETEXT`).

---

## Windows & PowerShell Setup

### 1. Build Single-Binary `.exe`
```powershell
Set-Location C:\dev\bayan
$env:CGO_ENABLED = "0"
go build -ldflags="-s -w" -o bayan.exe .\cmd\bayan
```

### 2. Install into Your PowerShell `$PROFILE`
Run `bayan init pwsh` and add its output to `$PROFILE` (`notepad $PROFILE`):

```powershell
.\bayan.exe init pwsh
```

This configures UTF-8 console/pipeline encoding (`[Console]::OutputEncoding` & `$OutputEncoding`) for PowerShell 5.1 & 7+ and registers:
- **`agy-rtl`** — Launch `agy` **in place inside a single PowerShell window** with live Arabic RTL & shaping (`bayan agy`)
- **`bayan`** — Interactive live split-pane TUI viewer & subcommands
- **`bay` / `Out-Bayan`** — Pipe any PowerShell command output through `bayan`

*(Optional: uncomment `# function agy { & "...\bayan.exe" agy @args }` in `$PROFILE` so typing `agy` always auto-wraps in `bayan`.)*

---

## Usage & Workflows (100% Inside PowerShell / Windows Terminal)

### 1. Single-Window In-Place `agy` (`bayan agy` / `agy-rtl`) — Recommended
Run `agy` directly inside one PowerShell tab with Arabic fixed in real time:
```powershell
bayan agy                 # Start interactive agy with live RTL & shaping
bayan agy -c              # Continue last conversation in-place
bayan run pwsh            # Wrap any CLI tool inside ConPTY Arabic BiDi
```
- Press **`Ctrl+Y`** anytime to copy the latest assistant Markdown turn in pure unreversed logical Unicode to Windows Clipboard.
- Press **`Ctrl+C`** normally to interrupt/exit `agy`.

### 2. Live Split-Pane TUI (`bayan` / `bayan watch`)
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

### 3. PowerShell Scrollback, Pipes & Demo
```powershell
bayan last                  # Render latest assistant response in PowerShell scrollback
bayan last -n 3             # Render last 3 turns
bayan last --copy           # Render + copy clean logical Markdown to clipboard
bayan last --raw            # Print raw logical Markdown (BiDi disabled)
"المسار: C:\Users\Mido\Downloads\Hermes-Mind-OS" | bayan
Get-Content .\notes.md -Raw | Out-Bayan
bayan demo                  # Verify all 6 mixed Arabic/SQL/Windows-path cases
```

---

## Verification & Tests

```powershell
Set-Location C:\dev\bayan
$env:CGO_ENABLED = "0"
go vet ./...
go test -v -count=1 ./...
```

Tests verify:
- Real Windows `ConPTY` child execution (`TestConPTYArabicAndColoredPillEndToEnd`).
- Captured Windows 11 `ConPTY` ANSI lines (`\x1b[44m\x1b[1CDaily_Progress_Log.md...`), OSC 8 hyperlinks, `> ` prompt protection, and byte-by-byte UTF-8/ESC streaming (`internal/bidi/ansi_stream_test.go`).
- Exact Unicode Presentation Form shaping (`تم`, `اليومي`, `كلام`, `ملاحظة`, `على`, `نفّذ`), all 6 mixed Arabic/technical cases, bracket mirroring, multi-line wrapping, double-pipe idempotence (`bayan | bayan`), and `--raw` toggle.
- AGY transcript `<USER_REQUEST>` extraction, large (>100 KB) `transcript_full.jsonl` lines, partial EOF tolerance, and `ExtractCodeBlocks`.

---

## Documented Scope & Limitations (v0.3.0)

- **Line-Buffered In-Place Rendering:** `bayan agy` transforms completed lines (`\n`) as `agy.exe` prints them into ConPTY scrollback; interactive `> ` prompts pass through raw so cursor movement stays synced.
- **Line-Wrap Width in `bayan agy`:** Because `agy`'s own internal Bubbletea engine wraps long markdown paragraphs before printing to ConPTY, ultra-long Arabic paragraphs wrapped mid-sentence by `agy` reorder per printed line. For full paragraph-level RTL reflow across resizes, use `bayan` (`watch`), `bayan last`, or pipe mode.
- **Mouse-Drag Copy vs. `Ctrl+Y`:** Dragging with the mouse across terminal cells selects visual Presentation Forms. Always press **`Ctrl+Y`** (or **`c`** / **`1`–`9`** in TUI, or **`bayan last --copy`**) for 100% pure logical Unicode.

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
