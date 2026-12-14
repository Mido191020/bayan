# Agent Task (`agy`): Upgrade `bayan` to Tier-1 AI & OSS Program Readiness

## Objective

`bayan` (`https://github.com/Mido191020/bayan`) is already public, CI-green (Windows/Linux/macOS), and has `v0.3.1` live with cross-platform archives and `docs/demo-before-after.svg`.

Your goal is to audit and upgrade the repository so it passes **both automated checks and human reviews** for:
- **OpenAI Codex for Open Source** (Codex + API Credits + Codex Security)
- **Anthropic Claude for Open Source** (Discretionary Track — requires OSI license, active commits, strong ecosystem story, clean governance)
- **GitHub Secure Open Source Fund** (requires `SECURITY.md`, governance, strong security posture)
- **JetBrains OSS License** & **CodeRabbit / Greptile / Google Jules**

> **Strict Agent Rules:**
> - Inspect the actual Go codebase, existing files, and git history before editing. Never invent CLI flags, packages, or behaviors.
> - Keep `CGO_ENABLED=0` and zero-external-dependency guarantees intact (if applicable).
> - Do **not** commit personal emails, API keys, or local application drafts into the public git history (add local application kits to `.gitignore` if needed).
> - Run `go test ./...` and `go vet ./...` after any code or test changes.

---

## Phase 1: Repository & Hygiene Audit

1. Verify `LICENSE` is a standard OSI-approved license (e.g., MIT or Apache-2.0) cleanly detectable by GitHub.
2. Check `CHANGELOG.md` and ensure `v0.3.1` is accurately documented alongside `[Unreleased]`.
3. Verify `.gitignore` excludes build binaries, OS junk, and any private/local application notes (e.g., `codex_oss_application_kit.md` if it shouldn't be public).
4. Check all links and image paths in `README.md` (including `docs/demo-before-after.svg`) to ensure zero broken links.

---

## Phase 2: Governance & Security Files (Critical for Reviewers)

Create or upgrade the following community health files (keep them concise, authentic, and tailored to `bayan`):

1. **`SECURITY.md`**:
   - Supported versions (e.g., `v0.3.x`).
   - How to report vulnerabilities privately (GitHub Security Advisories / private contact).
   - Security scope specific to `bayan`: Win32 `ConPTY` syscall boundaries (`internal/pty`), ANSI/OSC escape-sequence sanitization (preventing terminal injection), and read-only transcript parsing.
2. **`CODE_OF_CONDUCT.md`**:
   - Standard Contributor Covenant v2.1.
3. **`CONTRIBUTING.md`**:
   - Local Go dev setup (`go test ./...`, `go vet ./...`, formatting with `gofmt`).
   - How to report Arabic/BiDi/RTL rendering bugs (OS, Windows Terminal version, font, exact input string, expected vs. actual output).
   - How to add regression test cases to the BiDi/shaping test suites.
4. **`.github/ISSUE_TEMPLATE/` & `.github/PULL_REQUEST_TEMPLATE.md`**:
   - `bug_report.md` (with fields for OS, Terminal Emulator, Shell, Font, and Arabic sample text).
   - `feature_request.md`
   - `PULL_REQUEST_TEMPLATE.md` (short checklist: tests pass, `gofmt`, `go vet`, no broken RTL/LTR token isolation).
5. **`.github/dependabot.yml`**:
   - Enable weekly automated updates for `github-actions` (and `gomod` if `go.mod` has dependencies).

---

## Phase 3: AI-Ready Repository Infrastructure

Make `bayan` immediately understandable to AI coding agents (Codex, Claude Code, Google Jules, CodeRabbit):

1. **Create `AGENTS.md`** (and optionally a minimal `CLAUDE.md` pointing to `AGENTS.md` to avoid duplication):
   - Project overview (pure-Go Windows `ConPTY` Arabic RTL & BiDi terminal engine).
   - Directory map (`cmd/`, `internal/pty/`, `internal/bidi/`, `internal/term/`, etc. — verified from actual repo).
   - Core engineering invariants (e.g., `CGO_ENABLED=0`, lossless logical Unicode clipboard copy, preserving ANSI/OSC 8 sequences, isolating technical LTR tokens like paths/URLs/flags).
   - Exact build, test, and lint commands.
2. **Optional `.coderabbit.yaml`**:
   - Add a clean, minimal config if helpful for automated PR reviews on public repos.

---

## Phase 4: `README.md` Upgrade (30-Second Reviewer Impact)

Refine `README.md` without bloating it:
1. **Badges:** CI status, Latest Release (`v0.3.1`), Go version, License.
2. **AI CLI Ecosystem Highlight:** Explicitly show how `bayan` fixes Arabic/RTL rendering for modern terminal AI agents (**Claude Code**, **Codex CLI**, Bubbletea TUIs) on Windows PowerShell/Terminal with zero patching (e.g., `bayan run claude`, `bayan run codex` — verify exact CLI syntax from code first!).
3. **Visual Proof:** Keep `docs/demo-before-after.svg` prominent near the top.
4. **Architecture Diagram:** Add a clean, lightweight **Mermaid** flowchart showing the data pipeline (`Child CLI -> ConPTY -> Arabic Shaper & UAX #9 BiDi -> ANSI/OSC Preserver -> Windows Terminal`).
5. **Quick Start & Installation:** Pre-built binaries from GitHub Releases + `go install` / build from source.
6. **Roadmap:** Clear, realistic next milestones (e.g., Persian/Urdu shaping, POSIX PTY for Linux/macOS, shell integration).

---

## Phase 5: Security & Reliability Proof (Fuzzing & CI)

Reviewers for **Codex Security** and **GitHub Secure Open Source Fund** love concrete hardening:
1. Check existing tests in `internal/bidi` (or equivalent shaping/ANSI packages).
2. Add at least one **Go native Fuzz test** (e.g., `FuzzBidiReorder` or `FuzzANSISanitize`) that ensures malformed UTF-8, nested ANSI/OSC sequences, or mixed Arabic/LTR strings never panic or hang.
3. Verify `go test -race ./...` (where supported) and `go vet ./...` pass cleanly in CI.

---

## Phase 6: Final Output & Launch Kit for the Maintainer

After committing clean, logical commits and verifying CI is green, output a concise summary for the maintainer with:
1. **Checklist of completed upgrades** and test/vet results.
2. **Suggested GitHub Repo Metadata** (1-line Description + Topics: `arabic`, `rtl`, `bidi`, `terminal`, `conpty`, `golang`, `cli`, `claude-code`, `codex`).
3. **Copy-paste answers for Anthropic (`claude.com/open-source-max`)** (tailored to `bayan` fixing Claude Code on Windows for Arabic developers).
4. **A short Show HN / `r/golang` / `r/commandline` launch post draft** to help attract organic stars (25–100+ stars) and real-world users.