# بيان · `bayan` — Live Arabic RTL Companion & Prompt Scratchpad for Antigravity CLI (AGY)

**`bayan`** (بيان — *clarity & expression*) is an open-source, zero-dependency, single-binary companion built in pure Go (`CGO_ENABLED=0`) for Arab developers using **Antigravity CLI (`agy`)** inside Windows Terminal and PowerShell.

أداة مفتوحة المصدر خفيفة (ملف `.exe` واحد بدون تبعيات) تمنح المطورين العرب قراءة واضحة وسليمة للغة العربية المختلطة بالأكواد والمسارات، مع نسخ نظيف (Lossless Copy-Paste) ومحرر كتابة عربي سلس بجانب **Antigravity CLI (`agy`)** على ويندوز.

---

## Why `bayan`? (The Root Engineering Problem)

When `agy.exe` outputs Arabic inside Windows Terminal:
1. Windows Terminal's `AtlasEngine` draws cells left-to-right without script-level UAX #9 BiDi layout, reversing Arabic words (`تم` → `مت`, `تسجيل` → `ليجست`) and breaking `ال` ligatures into diagonal strokes (`\`).
2. `agy.exe` is a statically compiled Go TUI (`bubbletea` + `glamour`) with **no terminal rendering hooks**, so Node.js/Claude-only mods cannot be installed into it.
3. Terminal string-reversal tricks (using Unicode Presentation Forms `0xFE70–0xFEFF`) **poison your clipboard** — copying text pastes reversed gibberish into editors and Git commits.

**How `bayan` solves this cleanly:**
- **100% Read-Only Mirror:** Watches `~/.gemini/antigravity-cli` (`history.jsonl`, `brain/*/transcript_full.jsonl`) in real time via Server-Sent Events (`<250ms` updates). Never modifies `agy.exe` or AGY configuration files.
- **Mixed Arabic + Technical BiDi Engine (`internal/bidi`):** Fixes the "First-Strong Trap" (e.g. lines starting with `` `Daily_Progress_Log.md` `` or `1. Count facilities — ...`) and wraps un-backticked Windows paths (`C:\Users\...`), Unix paths (`~/...`), URLs, ISO dates (`2026-11-25`), decimals (`2.0`), CLI flags, and SQL expressions (`FILTER (WHERE ...)`, `COUNT(*)`) in semantic `<bdi dir="ltr">` tags.
- **Zero Clipboard Poisoning:** Never inserts invisible Unicode control marks (`U+200F`, `U+2066`) or Presentation Forms. Every copy action (`Copy MD`, `Copy Text`, code cards, file chips) copies **100% byte-for-byte logical Unicode**.
- **Smart RTL Prompt Scratchpad:** Write mixed Arabic + English + code prompts comfortably with native cursor movement, preview BiDi layout live, wrap inline code with one click, and press **`Ctrl+Enter`** to copy a clean prompt ready to paste into `agy`.
- **Easy Toggle / Disable:** Switch live between `Auto BiDi`, `RTL`, `LTR`, and `Raw` (BiDi disabled) directly in the top bar.

---

## Windows & PowerShell Setup

### Prerequisites
- Windows 10/11 with Microsoft Edge (built-in) or any modern browser
- Go 1.24+ (to build from source; binary releases need no runtime)

### 1. Build the Single `.exe`
```powershell
git clone https://github.com/Mido191020/bayan.git C:\dev\bayan
Set-Location C:\dev\bayan
$env:CGO_ENABLED = "0"
go build -ldflags="-s -w" -o bayan.exe .\cmd\bayan
```

### 2. Add to Your PowerShell `$PROFILE` (Optional Convenience)
Copy `bayan.exe` to a folder in your `PATH` (for example `~\bin\bayan.exe`) or add a shortcut to your PowerShell `$PROFILE`:

```powershell
function bayan { & "C:\dev\bayan\bayan.exe" @args }
```

### 3. Recommended Side-by-Side Workflow
1. Open **Windows Terminal** and snap it to the left half (`Win + Left`) running `agy`.
2. In another terminal tab (or `Start-Process bayan`), run `bayan` — it opens a clean dark app window (`msedge --app=...`); snap it to the right half (`Win + Right`).
3. Every turn you run in `agy` automatically renders in `bayan` with crisp Arabic typography and isolated LTR code/paths.

---

## CLI Options

```text
bayan [flags]
  --port <int>              Localhost port to bind (default 0 = random free port)
  --agy-dir <path>          Override AGY data dir (default ~/.gemini/antigravity-cli)
  -c, --conversation <id>   Open a specific conversation ID on startup
  --browser                 Open in default browser tab instead of Edge app window
  --no-open                 Start server only and print URL
  --keep-alive              Keep server running after UI windows close
  --version                 Print version and exit
```

---

## Running Tests

```powershell
Set-Location C:\dev\bayan
$env:CGO_ENABLED = "0"
go vet ./...
go test -v ./...
```

Tests verify:
- All 6 mixed Arabic/technical test cases (pure Arabic, mixed filenames, `git status`, ISO dates + decimal hours, Windows paths, SQL `FILTER (WHERE ...)` + `COUNT(*)`).
- Screenshot edge cases (First-Strong trap, parentheses, numbered mixed lists, fenced SQL blocks, `file:///` chip normalization).
- Lossless text preservation (0 presentation forms, 0 invisible BiDi bytes, byte-identical extracted Unicode).
- Transcript `<USER_REQUEST>` extraction, >100 KB `transcript_full.jsonl` lines, partial EOF tolerance, and path-traversal protection.

---

## Documented Scope & Limitations (v0.1.0)

- **AGY Turn Mirror, Not a ConPTY Hook:** `bayan` renders turns as AGY flushes steps to `transcript_full.jsonl`. Live token-by-token mid-sentence terminal streaming still runs inside Windows Terminal's grid.
- **Prompt Transfer via Clipboard:** Because an open interactive `agy` session holds its terminal stdin/presence lock, the Scratchpad copies clean logical prompts (`Ctrl+Enter`) for quick pasting (`Ctrl+V`) into `agy`.
- **AGY First:** v0.1 targets Antigravity CLI (`~/.gemini/antigravity-cli`). Clean adapter boundaries allow adding Claude Code / Gemini CLI adapters in v0.2.

---

## Uninstall / Rollback

`bayan` is **100% non-invasive** — it writes nothing to `agy.exe`, `~/.gemini/antigravity-cli`, or Windows Terminal.
To uninstall completely:
1. Close the `bayan` window (or press `Ctrl+C` in its terminal).
2. Delete `C:\dev\bayan\bayan.exe` (or the repository directory) and remove the optional function from `$PROFILE` if you added one.

---

## License & Acknowledgments

Distributed under the **MIT License**. See [LICENSE](./LICENSE).

Written 100% from scratch in Go (with zero copied code). Architectural research and edge-case design were informed by studying community RTL projects:
- [`ofekbetzalel/claude-code-cli-rtl`](https://github.com/ofekbetzalel/claude-code-cli-rtl)
- [`MohammedSaud404/rtl-terminal`](https://github.com/MohammedSaud404/rtl-terminal)
- [`yechielby/claude-code-rtl-extension`](https://github.com/yechielby/claude-code-rtl-extension)
- [`mmnaderi/antigravity-rtl`](https://github.com/mmnaderi/antigravity-rtl)
