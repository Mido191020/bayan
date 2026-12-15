# Bayan (`بيان`) — 60-Second Quickstart & Troubleshooting

Get clean, connected, right-to-left Arabic rendering directly inside **Windows Terminal** and **VS Code Integrated Terminal** in under a minute.

---

## 1. Install (Zero Admin)

Pick any option:

```powershell
# Option A: One-line PowerShell installer (downloads release, verifies SHA256, updates User PATH)
irm https://raw.githubusercontent.com/Mido191020/bayan/main/install.ps1 | iex

# Option B: Scoop (deferred until bucket PAT is configured)
scoop bucket add bayan https://github.com/Mido191020/scoop-bayan
scoop install bayan

# Option C: Go (1.24+)
go install github.com/Mido191020/bayan/cmd/bayan@latest
```

---

## 2. Fix Your Terminal Font Safely (1 Command)

Stock Windows Terminal uses `Cascadia Mono`, which lacks Arabic Presentation Forms-B (`U+FE70–U+FEFF`). Run:

```powershell
bayan doctor --fix
```

What `bayan doctor --fix` does:
- Inspects **Windows Terminal** (`settings.json`) and **VS Code** (`%APPDATA%\Code\User\settings.json`).
- Proposes appending `Courier New` as an Arabic fallback (e.g., `"Cascadia Mono, Courier New"`) so your English coding font stays untouched.
- **Asks `[y/N]` confirmation** before changing anything (never modifies files silently).
- Creates a **`settings.json.bayan.bak`** backup in the same folder before writing.
- Preserves JSONC comments (`//`, `/* */`) and trailing commas. If a file cannot be edited safely, it aborts and prints the 1-line JSON snippet to paste manually.

> **Rollback anytime:** Copy `settings.json.bayan.bak` back over `settings.json`.

---

## 3. Daily Workflows

### Wrap Line-Streaming CLIs & Shells (Live ConPTY)
```powershell
bayan run pwsh            # PowerShell session with live Arabic RTL
bayan agy                 # Antigravity CLI in-place
```
- Full-screen interactive TUIs (interactive `claude`, `codex`, `vim`, `less`) entering Alt-Screen (`?1049h`) or detected redraw sequences pass through untouched so scrollback and layouts never corrupt. Pass `--bidi-mode=off` when guaranteed untouched pass-through is needed, or pipe print mode (`claude -p "..." | bayan -`).
- Nested `bayan` runs are protected automatically via `BAYAN_ACTIVE=1`.

### Pipe Multi-Line CLI Output (`git log`, logs, scripts)
```powershell
git log -n 10 --oneline | bayan --width 80 -
"خطأ 404: الملف C:\dev\bayan\cmd\bayan\main.go غير موجود" | bayan --width 78 -
```
Piped stdin (`-`) retains line separation (`\r\n` normalized to `\n`; it does not collapse multi-line CLI output into a single Markdown paragraph).

### Shell Setup (`bayan init pwsh`)
To add a helper function and `BAYAN_SHELL=pwsh` to your PowerShell profile:
```powershell
bayan init pwsh >> $PROFILE
```
Reload your profile (`. $PROFILE`) to use `bayan` directly with PowerShell splatting.

### Render Markdown Files
```powershell
bayan render .\notes.md
```

### Copy Clean Logical Arabic (Not Presentation Forms)
- Inside `bayan agy`: press **`Ctrl+Y`** to copy the latest assistant response in clean logical Unicode.
- Inside `bayan watch`: press **`c`** (full turn) or **`1`–`9`** (fenced code block).
- From PowerShell: `bayan last --copy`.

---

## 4. Troubleshooting & FAQ

### Why do some Arabic letters still look disconnected or have gaps?
Run `bayan doctor` and check your font. Make sure your terminal font includes `Courier New` or `DejaVu Sans Mono` (e.g., `"Cascadia Mono, Courier New"`). Avoid Nerd Fonts `< v3.0.0`, which collide with Arabic Presentation Forms-A (`U+FB50–U+FDFF`).

### I use a screen reader (NVDA / Windows Narrator)
`bayan` detects screen readers automatically (`SPI_GETSCREENREADER`, `Narrator.exe`, `NO_COLOR`) and yields raw logical Arabic so speech synthesis reads natural words. You can also force it explicitly:
```powershell
bayan run --accessible <command>
# or set BAYAN_A11Y=1 / BAYAN_ACCESSIBLE=1
```

### My terminal already supports native BiDi (e.g., GNOME Terminal / Konsole / Mintty)
`bayan` respects `--bidi-mode=auto|force|off` (or `BAYAN_BIDI_MODE=off`) so you can disable transformation whenever native BiDi is active.
