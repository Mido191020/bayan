# Bayan (`بيان`) v1.0 — Marketing & Launch Kit

Ready-to-use launch positioning, social posts, community submissions, beta-tester outreach, and release notes.

---

## 1. Core Positioning (Use Everywhere)

- **One-liner (EN):** Fix broken Arabic RTL & letter shaping directly inside Windows Terminal and VS Code — one zero-dependency Go binary, zero browser windows.
- **One-liner (AR):** أداة واحدة بدون أي تبعيات تصلح عرض العربية والتشكيل والنصوص المختلطة مباشرة داخل Windows Terminal و VS Code.
- **Visual proof:** Always attach `docs/assets/before-after.png` (first image) and `docs/assets/showcase.png` (second image). Real terminal output beats descriptions every time.
- **Hard numbers (verified in repo):**
  - Pure Go (`CGO_ENABLED=0`), zero external dependencies in root `go.mod` (no FriBidi / ICU / HarfBuzz).
  - `0 allocs/op` on pure-ASCII streams; `~18.8 µs` per 80-column Arabic line (PGO).
  - 1,000+ adversarial & stress tests + 1.2M+ fuzz executions (0 crashes).
  - Safe opt-in `bayan doctor --fix` for Windows Terminal & VS Code with JSONC comment preservation and `.bayan.bak` backup.

---

## 2. Soft Launch First: 3–5 Arab Developer Beta Testers (DM Template)

### Arabic DM
> أهلاً [الاسم]، عملت أداة open-source اسمها **بيان (`bayan`)** مكتوبة بـ Go (ملف `.exe` واحد بدون تبعيات) بتصلح عرض العربي والتشكيل والمسارات والكود المختلط جوه Windows Terminal و VS Code مباشرة — سواء مع `claude` / `codex` / `pwsh` أو مع `git log` والـ pipes.
>
> بدور على 3–5 مبرمجين يجربوها 5 دقايق على شغلهم اليومي ويقولولي أول مشكلة حقيقية تقابلهم:
> 1. `irm https://raw.githubusercontent.com/Mido191020/bayan/main/install.ps1 | iex`
> 2. `bayan doctor --fix`
> 3. `bayan demo` أو `bayan run pwsh`
>
> الرابط: https://github.com/Mido191020/bayan
> أي ملاحظة أو bug هحولها فوراً لاختبار وإصلاح. شكراً مقدماً!

---

## 3. X / Twitter Launch Thread

### English Thread (4 tweets)
**Tweet 1 (attach `before-after.png`):**
> Arabic in Windows Terminal has been broken for years: reversed words, disconnected letters, broken `لا` ligatures, and scrambled paths/URLs when using AI coding CLIs.
>
> I built **bayan (`بيان`)** — a single zero-dependency Go binary that fixes Arabic RTL & shaping live inside Windows Terminal & VS Code.
>
> No browser window. No C libs. MIT licensed.
> https://github.com/Mido191020/bayan

**Tweet 2 (attach `showcase.png`):**
> What works out of the box:
> - Connected Arabic + full Harakat/Tashkeel + 1-cell Lam-Alef (`لا لأ لإ لآ`)
> - Keeps Windows paths (`C:\dev\...`), URLs, JSON, flags & `git commit` strictly LTR
> - Live colored streaming via Win32 ConPTY (`bayan run claude`, `bayan run codex`, `bayan run pwsh`)
> - Auto-bypasses full-screen TUIs (`vim`, alt-screen) so nothing breaks

**Tweet 3:**
> Even better: `bayan doctor --fix` inspects your Windows Terminal & VS Code `settings.json`, preserves JSONC comments, creates a `.bayan.bak` backup, and safely adds an Arabic monospace fallback (`"Cascadia Mono, Courier New"`) after asking `[y/N]`.

**Tweet 4:**
> Pure Go (`CGO_ENABLED=0`), 0 external deps in `go.mod`:
> - `0 allocs/op` on pure-ASCII fast path
> - `~18.8 µs` per 80-col Arabic line (PGO)
> - Security guards: Trojan Source (CVE-2021-42574), Zalgo cap, Unicode Tag scrubber, OSC 10/11/12 leak guard
>
> Try it in 30 seconds:
> `irm https://raw.githubusercontent.com/Mido191020/bayan/main/install.ps1 | iex`

### Arabic Post (X / LinkedIn)
> لو بتستخدم Windows Terminal أو VS Code مع أدوات CLI أو AI Coding Agents بالعربي، أكيد شفت المنظر ده قبل كده: حروف مقطعة، كلام مقلوب، وروابط ومسارات داخلة في بعضها.
>
> أطلقت **بيان (`bayan`) v1.0** — أداة مفتوحة المصدر (MIT) مكتوبة بالكامل بـ Go (ملف `.exe` واحد بدون متصفح وبدون أي تبعيات خارجية) تصلح عرض اللغة العربية مباشرة جوه التيرمنال:
> - ربط الحروف والتشكيل وأشكال لام ألف (`لا لأ لإ لآ`)
> - عزل المسارات (`C:\...`) والروابط والـ JSON وأوامر `git` لتظهر بترتيبها السليم
> - تغليف حي لأي أداة CLI عبر ConPTY (`bayan run claude` / `codex` / `pwsh`) مع حفظ الألوان
> - أمر `bayan doctor --fix` يضبط خط Windows Terminal و VS Code بأمان مع نسخة احتياطية `.bayan.bak`
>
> جربها في 30 ثانية:
> `irm https://raw.githubusercontent.com/Mido191020/bayan/main/install.ps1 | iex`
>
> الكود والتوثيق على GitHub: https://github.com/Mido191020/bayan
> #opensource #golang #windows #terminal #arabic #devtools

---

## 4. Hacker News (`Show HN`)

**Title:** `Show HN: Bayan – Zero-dependency Go ConPTY filter for Arabic RTL in Windows Terminal`

**Body:**
> Hi HN,
>
> Windows Terminal's AtlasEngine lays out cells strictly LTR, which breaks Arabic text (reversed words, disconnected letters, broken Lam-Alef ligatures) especially when mixing Arabic prose with paths, JSON, URLs, and ANSI colors in CLI tools and AI coding agents.
>
> I built **bayan** (MIT, pure Go, `CGO_ENABLED=0`, zero external dependencies in root `go.mod`) to fix this in-place at the ConPTY/VT stream level without patching any target binary or spawning a browser UI.
>
> Key design choices:
> - **Split-Guarantee (Option E):** Full UAX #9 + contextual Arabic shaping + UTS #55 technical token isolation for main-buffer prose and pipes; automatic raw byte passthrough for alt-screen (`?1049h`) and inline-redraw (`?2026h`) TUIs so `vim`/spinners are never corrupted.
> - **Performance:** `0 allocs/op` on pure-ASCII chunks; `~18.8 µs` per 80-column Arabic line with PGO.
> - **Safety:** Blocks Trojan Source (CVE-2021-42574) unbalanced overrides/isolates, caps Zalgo combining marks, strips Unicode Tag smuggling (`U+E0000–U+E007F`), blocks OSC 10/11/12;? color-query leaks, and auto-yields logical Arabic when screen readers are active.
> - **Font repair:** `bayan doctor --fix` safely adds an Arabic fallback font to Windows Terminal and VS Code JSONC settings with explicit `[y/N]` confirmation and `.bayan.bak` backup.
>
> Repo & screenshots: https://github.com/Mido191020/bayan
>
> Feedback and gnarly mixed Arabic/RTL edge cases are very welcome!

---

## 5. Reddit Submissions

### `r/golang`
- **Title:** `bayan v1.0: Zero-dependency pure-Go ConPTY VT500/UAX #9 Arabic RTL & shaping filter for Windows Terminal`
- **Focus:** Highlight `CGO_ENABLED=0`, zero external deps in root `go.mod`, PGO (`0 allocs/op` ASCII fast-path, `18.8 µs` Arabic line), 1.2M+ fuzz execs on the VT500 parser, and Win32 `CreatePseudoConsole` + Job Object lifecycle. Attach `before-after.png`.

### `r/commandline` & `r/Windows11`
- **Title:** `I built a single-binary CLI wrapper that fixes broken Arabic RTL & shaping directly inside Windows Terminal & VS Code`
- **Focus:** Show `before-after.png` and `showcase.png`, explain `bayan run <tool>` + `git log | bayan -` + `bayan doctor --fix` (with `.bayan.bak` backup).

---

## 6. GitHub Release Notes (`v1.0.0`)

```markdown
## بيان · `bayan` v1.0.0

First stable release of **bayan** — a zero-dependency, pure-Go (`CGO_ENABLED=0`) Arabic RTL & shaping engine for Windows Terminal, VS Code, and PowerShell.

### Highlights
- **Pure-Go UAX #9 BiDi & Contextual Arabic Shaper (`pkg/bidi`, `pkg/shaper`):** Full Arabic/Persian/Urdu Presentation Forms, 1-cell Lam-Alef (`لا لأ لإ لآ`), zero-width Harakat/Tashkeel, UTS #55 LTR isolation for URLs/paths/JSON/flags, and Reorder Barriers (`│`/`┃`/`║`).
- **VT500 Streaming Engine (`pkg/vt` & `StreamFilter`):** Zero-alloc pure-ASCII fast path, CSI `?2026h/l` synchronized output watchdog, OSC 133 shell zones, automatic Alt-Screen (`?1049h`) bypass, and 1.2M+ fuzz executions with 0 crashes.
- **Safe Opt-In Font Repair (`bayan doctor --fix`):** Inspects Windows Terminal & VS Code `settings.json`, preserves JSONC comments, creates `.bayan.bak` backups, and asks explicit `[y/N]` confirmation.
- **Line-Preserving Piped Stdin:** Piping multi-line CLI output (`git log | bayan -`) preserves every line break verbatim.
- **Security & Accessibility Guards:** Trojan Source (CVE-2021-42574) override/isolate closing, Zalgo combining-mark cap, Unicode Tag (`U+E0000–U+E007F`) scrubber, OSC `10/11/12;?` leak guard, 1 MiB unfinished-line ceiling, `BAYAN_ACTIVE=1` nested-run sentinel, and automatic screen reader / `NO_COLOR` logical passthrough.

### Quick Install
```powershell
irm https://raw.githubusercontent.com/Mido191020/bayan/main/install.ps1 | iex
bayan doctor --fix
bayan demo
```
```
