# Verification Matrix: Emulators, Fonts, Keyboards & Build vs. Runtime

This document tracks what `bayan` verifies automatically in CI, what is manually verified on real hosts, and what remains untested or out of scope.

> Run `pwsh -File scripts/manual_matrix_check.ps1` (or `.\scripts\manual_matrix_check.ps1`) in any target terminal/font to run a 30-second visual + keyboard calibration check and record results below.

---

## 1. Terminal Emulators

| Terminal Emulator | Automated in CI | Manually Verified on Real Host | Untested / Known Limitation |
| :--- | :--- | :--- | :--- |
| **Windows Terminal (`AtlasEngine`)** | `internal/pty` (`ConPTY` + Job Objects) on `windows-latest`; `internal/termcap` (`WT_SESSION`) | Verified on Windows 11 + WT (`DejaVu Sans Mono` / `Courier New`): Arabic/Persian/Urdu shaping, `Lam-Alef`, `git diff`, tables, `Ctrl+Y` | Mouse drag-selection copies visual Presentation Forms (`microsoft/terminal#538`, `#20302` locked upstream); use `Ctrl+Y` / `c` / `bayan last --copy` for logical Unicode. |
| **Legacy `conhost.exe`** | `internal/termcap` default fallback (`transform=true`) | Basic `bayan demo` / `bayan doctor` | `Ctrl+Y` works via `ReadConsoleInputW` (`Vk=0x59`); legacy GDI renderer font fallback varies by Windows locale. |
| **VS Code Integrated Terminal** | `internal/termcap` (`TERM_PROGRAM=vscode` → `transform=true`) | — | Untested on real host in `v0.4.1`; uses xterm.js/ConPTY backend. |
| **Git Bash (`mintty`)** | `internal/termcap` (`TERM_PROGRAM=mintty` → `transform=false`, `mintty-native-bidi`) | — | Untested on real host; `mintty` has native BiDi ON by default and uses Cygwin/MSYS2 PTY rather than Win32 `ConPTY`. |
| **GNOME Terminal (`VTE >= 5800`)** | `internal/termcap` (`VTE_VERSION >= 5800` → `transform=false`) | — | Untested on real GNOME host; auto-disables `bayan` transform to prevent double-reordering. |
| **KDE `Konsole`** | `internal/termcap` (`KONSOLE_VERSION` → `transform=false`) | — | Untested on real KDE host; auto-disables `bayan` transform because Konsole has native BiDi. |
| **Kitty** | `internal/termcap` (`KITTY_WINDOW_ID` / `TERM_PROGRAM=kitty` → `transform=true`) | — | Untested on real host; Kitty `CSI u` `Ctrl+Y` supported in `internal/term`. |
| **Ghostty** | `internal/termcap` (`GHOSTTY_RESOURCES_DIR` / `TERM_PROGRAM=ghostty` → `transform=true`) | — | Untested on real host. |
| **iTerm2** | `internal/termcap` (`TERM_PROGRAM=iterm.app` / `iterm2` → `transform=true`) | — | Untested on real host. |
| **WezTerm** | `internal/termcap` (`TERM_PROGRAM=WezTerm` / `WEZTERM_PANE` / `WEZTERM_EXECUTABLE` → `transform=true`) | — | Untested on real host. |
| **Alacritty** | `internal/termcap` (`ALACRITTY_WINDOW_ID` / `ALACRITTY_SOCKET` / `TERM_PROGRAM=alacritty` → `transform=true`) | — | Untested on real host. |
| **`tmux` / GNU `screen`** | `internal/termcap` (`TMUX` / `STY` → `transform=false`) | — | Auto-disables transform under multiplexers to avoid corrupting outer pane layout. |

---

## 2. Fonts (`cmap` Presentation Forms-B & Harakat)

| Font | Automated in CI | Manually Verified on Real Host | Untested / Known Limitation |
| :--- | :--- | :--- | :--- |
| **`DejaVu Sans Mono`** | `internal/doctor` OpenType `cmap` parser unit tests | Verified Tier 1 on Windows Terminal | Full Arabic Presentation Forms-B (`U+FE70–U+FEFF`), Persian Forms-A (`U+FB50–U+FDFF`), `Lam-Alef`, and combining Harakat. |
| **`Courier New`** | `internal/doctor` OpenType `cmap` parser unit tests | Verified Tier 2 (inbox Windows) | Supports Presentation Forms-B; older Windows builds may lack some Persian Forms-A glyphs. |
| **`Cascadia Mono`** | `internal/doctor` flags missing `U+FE70–U+FEFF` | Verified stock WT behavior | Omits Presentation Forms-B (`microsoft/cascadia-code#717`), causing DirectWrite proportional fallback. Store/MSIX installs inside `WindowsApps` may report `FONT_NOT_FOUND` in `bayan doctor`. |
| **`JetBrains Mono`** | — | — | Untested on real host; typically lacks Arabic Presentation Forms-B and falls back to system font. |
| **`Nerd Fonts` (`< v3.0.0` vs `>= v3.0.0`)** | `internal/doctor` PUA collision check (`U+FB50–U+FDFF`) | — | Nerd Fonts `< v3.0.0` collide with Arabic Presentation Forms-A (`U+FB50–U+FDFF`); upgrade to `>= v3.0.0` or use `DejaVu Sans Mono`. |

---

## 3. Keyboard Layouts & Input

| Layout / Input | Automated in CI | Manually Verified on Real Host | Untested / Known Limitation |
| :--- | :--- | :--- | :--- |
| **`Arabic (101)` (`Vk=0x59` `Ctrl+Y`)** | `internal/term` `IsCtrlYEvent` unit tests (`Vk=0x59` layout-independent) | Verified on Windows Terminal + `bayan agy` | `Ctrl+غ` on Arabic (101) maps to `VK_Y (0x59)` and triggers logical clipboard copy. |
| **`Arabic (102)`** | `internal/term` (`Vk=0x59` + `AltGr` exclusion) | — | Untested on real host with `Arabic (102)` active; relies on Win32 `wVirtualKeyCode == 0x59`. |
| **`Persian` / `Hebrew`** | `internal/term` (`Vk=0x59` + `AltGr` exclusion) | — | Untested on real host; relies on `VK_Y` virtual key code rather than translated Unicode rune. |
| **`US QWERTY`** | `internal/term` (`Ctrl+Y`, Kitty `CSI u` `\x1b[121;5u`) | Verified on Windows Terminal | Standard baseline layout. |
| **`AltGr` Exclusion** | `internal/term` unit tests (`ENHANCED_KEY` / `LEFT_CTRL+RIGHT_ALT`) | — | Ensures `AltGr+Y` does not falsely trigger `Ctrl+Y` clipboard copy on European/Arabic layouts. |

---

## 4. Build vs. Runtime Verification (CI Separation)

`CGO_ENABLED=0` cross-compilation proves that `*_other.go` stubs compile and pure-Go packages build cleanly, **not** that Windows-only subsystems (`ConPTY`, Job Objects, `CF_UNICODETEXT`, `ReadConsoleInputW`) work at runtime.

| Target / Subsystem | Verification Tier | What Is Actually Executed |
| :--- | :--- | :--- |
| **`windows-latest` (CI)** | **Runtime-Verified** | `internal/pty` (`CreatePseudoConsole` + `KILL_ON_JOB_CLOSE` Job Objects), `internal/term` (`console_windows.go` / `CF_UNICODETEXT`), `internal/doctor` (`runtime_windows.go`), plus all pure-Go suites (`internal/bidi`, `internal/agy`, `internal/sanitize`, `internal/termcap`, `internal/tui`, `test/vtharness`). |
| **`ubuntu-latest` / `macos-latest` (CI)** | **Runtime-Verified (Pure-Go + Stubs)** | Pure-Go packages (`internal/bidi`, `internal/agy`, `internal/sanitize`, `internal/termcap`, `internal/tui`, `test/vtharness`), `-race` + fuzz smoke tests on Linux, and non-Windows stub unit tests (`internal/pty/conpty_other_test.go`, `internal/term/console_other_test.go`). **Does NOT execute Windows `ConPTY` or Win32 APIs.** |
| **`windows/arm64`, `linux/arm64`, `darwin/amd64`** | **Build-Only (Cross-Compile)** | `CGO_ENABLED=0` compilation verified via release/build targets; not runtime-executed in CI (`macos-latest` runs on Apple Silicon `darwin/arm64`). |

---

## 5. Architectural Boundaries & Upstream Ownership

- **Why Option E (No Shadow Grid / No Custom GUI):** `bayan` filters append-only main-buffer prose and passes 2D/alt-screen frames (`?1049h`, `?2026h` + `CUU`/`ED`) through raw 1:1. It intentionally avoids maintaining a full-screen Shadow Grid (such as `dosu-core`'s grid-diffing model) or shipping a standalone GUI terminal replacement (such as `EasyTer`/PySide6), keeping `bayan` a single-window, zero-dependency CLI wrapper.
- **Upstream Input & Renderer Boundaries:**
  - Interactive RTL prompt editing in PowerShell belongs upstream in [`PowerShell/PSReadLine#5166`](https://github.com/PowerShell/PSReadLine/issues/5166).
  - Native terminal cell BiDi & logical mouse selection in Windows Terminal belong upstream in [`microsoft/terminal#538`](https://github.com/microsoft/terminal/issues/538) and `#20302`.
