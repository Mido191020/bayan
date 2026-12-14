# Anthropic Claude for Open Source & Multi-Program Kit (`bayan`)

> **Apply here:** `https://claude.com/open-source-max` (6 months of **Claude Ultra** / $1,200 value, including **Claude Code**).

---

## 1. Pre-Flight OAuth Verification (All Automated Filters Passed)

Anthropic's form automatically reads these fields via GitHub OAuth before a human reads your essay:
- [x] **Public Repo:** `https://github.com/Mido191020/bayan` (`PUBLIC`)
- [x] **Not a Fork:** `Repo Is Fork = false`
- [x] **OSI-Approved License:** `MIT` ([LICENSE](https://github.com/Mido191020/bayan/blob/main/LICENSE))
- [x] **Recent Activity (< 90 days):** Active commits & `v0.3.1` release (`2026-12-13`)
- [ ] **GitHub Email Verified:** Confirm your primary email on GitHub (`https://github.com/settings/emails`) has the green **Verified** badge.
- [ ] **Paid Plan Note:** Unlike OpenAI, Anthropic's terms state that existing paid subscriptions pause automatically during the 6-month grant and resume afterward. Once accepted, activate the link within **90 days**.

---

## 2. "Reach & Impact / Why Your Project Qualifies" (Discretionary Track — ~480 words)

> **Angle:** Position `bayan` around the **400M+ Arabic-speaker gap in Windows Terminal** and explicitly show how `bayan run claude` makes **Claude Code** usable in Arabic on Windows PowerShell with zero binary patching.

**Copy-paste answer:**
> I built bayan because using terminal tools and Claude Code in Arabic on Windows is broken. Windows Terminal draws characters strictly left to right, so Arabic words come out backwards and disconnected, Lam-Alef ligatures turn into backslashes, and any file path, command, or SQL snippet mixed into an Arabic sentence gets scrambled. Since CLI agents ship as compiled binaries, you can't just install a browser extension to fix it.
>
> bayan wraps any CLI (like `claude` or `pwsh`) inside Windows ConPTY, shapes the Arabic letters, keeps paths and code left-to-right, and lets you press Ctrl+Y to copy the clean unreversed text. It's a single Go binary with no external dependencies, MIT licensed, and just hit `v0.3.1`. There are millions of Arabic-speaking developers on Windows, and right now almost none of them can comfortably use terminal AI tools in their own language without leaving PowerShell.

---

## 3. "How Will You Use Claude / Claude Code?"

**Copy-paste answer:**
> I want to use Claude Code to help me finish POSIX PTY support for Linux and macOS (right now only Windows ConPTY works), add proper Persian and Urdu shaping rules like ZWNJ handling, and write harder fuzz tests for weird ANSI and OSC escape sequences so terminal output never glitches or breaks.

---

## 4. Instant-Win Programs (Zero Wait, Do Today)

1. **CodeRabbit for OSS** (`https://coderabbit.ai/oss`): Install the GitHub App on `Mido191020/bayan` (`.coderabbit.yaml` is already configured in the repo!).
2. **Greptile for OSS** (`https://greptile.com`): Free for any public repo.
3. **Google Jules** (`https://jules.google`): 15 free async PR tasks/day.
4. **JetBrains Open Source License** (`https://jetbrains.com/opensource/`): Apply once `bayan` hits 3 months of commit history (no star minimum; MIT license + non-commercial already satisfied).

---

## 5. Launch Posts (To Build 25–100+ Real Stars for Discretionary Track)

### Show HN / `r/golang` / `r/commandline` Template
**Title:** `Show HN: Bayan – Zero-dependency pure-Go ConPTY engine that fixes Arabic RTL in Windows Terminal`

**Body:**
> Windows Terminal's `AtlasEngine` draws cells strictly left-to-right, which reverses Arabic words, breaks `ل+ا` ligatures into `\`, and scrambles mixed Windows paths, CLI flags, and SQL—especially when using AI coding CLIs like Claude Code or Codex CLI in PowerShell.
>
> I built **bayan** (`CGO_ENABLED=0`, zero external dependencies) to fix Arabic RTL + shaping **in place** at the Win32 `ConPTY` stream level (`bayan run claude`, `bayan run codex`, `bayan run pwsh`) without patching any binary or spawning a browser UI.
>
> - Pure-Go contextual Arabic/Persian shaper + 1-cell Lam-Alef ligatures
> - Technical token isolation (keeps `C:\Users\...`, `git status`, `2026-11-25`, `COUNT(*)` strictly LTR inside RTL prose)
> - Preserves ANSI SGR colors, OSC 8 hyperlinks, and interactive `> ` prompts
> - Cross-platform static binaries + MIT licensed
>
> Repo & before/after demo: https://github.com/Mido191020/bayan
> Would love feedback on edge-case Arabic/BiDi strings or POSIX PTY support!
