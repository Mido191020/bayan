# OpenAI Codex for Open Source — Application Kit (`bayan`)

> [!NOTE]
> **ALL PRE-FLIGHT CHECKS PASSED:**
> - `https://github.com/Mido191020/bayan` is **`PUBLIC`** and accessible to reviewers.
> - CI is **100% green** across Windows, Linux, and macOS.
> - Release `v0.3.1` is live with 6 cross-platform static archives + `checksums.txt`.
> - Before/after demo visual (`docs/demo-before-after.svg`) is embedded in `README.md`.

---

## 1. Form Fields (Copy-Paste Ready)

| Form Field | Value to Enter |
| :--- | :--- |
| **Full Name** | `Ahmed Tarek` |
| **GitHub Username** | `Mido191020` |
| **Public Repository URL** | `https://github.com/Mido191020/bayan` |
| **Maintainer Role** | `Primary maintainer` |
| **ChatGPT Account Email** | *(Use the email of the ChatGPT account where you want the 6-month Pro/Codex grant — see Rare Token warning #3 below)* |
| **OpenAI Organization ID** *(if applying for API credits)* | *(Copy from `https://platform.openai.com/settings/organization/general`)* |

---

## 2. "Why Your Project Qualifies / Ecosystem Impact" (Exception-Clause Positioning)

> **Why this framing works (Rare Token #1):** OpenAI's official guidelines explicitly invite niche projects under the **Exception Clause** when they solve a real ecosystem gap rather than relying on star counts. This answer frames `bayan` around the 400M+ Arabic-speaking developer gap in Windows Terminal & AI coding CLIs (including Codex CLI itself), backed by concrete engineering proof.

**Copy-paste answer:**
> I built bayan because Arabic text is basically unreadable in Windows Terminal, especially when using CLI coding agents like Codex or PowerShell tools. Windows Terminal renders everything strictly left to right, which reverses Arabic words, splits letters apart, breaks Lam-Alef ligatures into backslashes, and scrambles mixed file paths, git commands, or SQL queries.
>
> bayan wraps any CLI inside Windows ConPTY (`bayan run codex`, `bayan run pwsh`), shapes Arabic in real time, keeps technical tokens left-to-right, and gives you Ctrl+Y to copy clean logical text. It's pure Go with no external dependencies, MIT licensed, and at `v0.3.1` with Windows/Linux/macOS CI. It's still early, but it fixes a real daily headache for Arabic-speaking developers on Windows.

---

## 3. "How You Plan to Use Codex / API Credits / Codex Security"

> **Why this framing works (Rare Token #2):** Reviewers look for concrete maintainer workflows (issue triage, regression test expansion, PR review automation, and security auditing of Win32/ANSI parsers) rather than generic "I want to code faster" answers.

**Copy-paste answer:**
> I want to use Codex to help build out native macOS/Linux PTY wrapping, expand our BiDi and Persian/Urdu edge-case tests, triage incoming bug reports into unit tests, and run Codex Security on our Win32 ConPTY syscall code and ANSI/OSC stream parser to make sure there are no handle leaks or terminal injection bugs.

---

## 4. Pre-Submission Checklist (Rare Token Safeguards)

- [x] **Switch `Mido191020/bayan` to Public** (done — live at `https://github.com/Mido191020/bayan`).
- [x] **Check CI Badge is Green:** Passing across `windows-latest`, `ubuntu-latest`, and `macos-latest`.
- [x] **Verify Release `v0.3.1` is Live:** `https://github.com/Mido191020/bayan/releases/tag/v0.3.1` (6 cross-platform archives + `checksums.txt`).
- [x] **Add a Before/After Visual to `README.md`:** Embedded `docs/demo-before-after.svg`.
- [ ] **Rare Token Warning — Account Redemption Hygiene:** Maintainers on HN and the OpenAI Developer Community reported activation glitches when redeeming the 6-month ChatGPT Pro grant on an account that *already* has an active paid subscription. If you have an existing paid plan, check OpenAI's redemption terms or apply with a free-tier ChatGPT account email you control.
- [ ] **Official Application Page:** Submit at `https://developers.openai.com` (Codex for Open Source program page).
