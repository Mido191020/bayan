# Agent Task: Prepare `bayan` for OpenAI Codex for Open Source Review

## Objective
Audit and upgrade the `bayan` repository so it meets the standards of an active, well-maintained, community-ready open-source project. The repository will be reviewed directly by OpenAI for the **Codex for Open Source** program, where reviewers look for clear ecosystem value, clean documentation, active maintenance signals, and structured release workflows.

> **Important Rules:**
> - Inspect the actual codebase first before writing any documentation, commands, or workflows. Do not invent CLI flags, dependencies, or build steps.
> - Preserve the existing architecture, code style, and author voice.
> - Ask before making destructive changes or pushing tags/releases.

---

## Phase 1: Repository Audit
Before making edits, scan the repository and summarize:
1. Project language, build system, and test setup.
2. Existing documentation (`README.md`, `LICENSE`, `CHANGELOG.md`, etc.).
3. Existing CI/CD workflows under `.github/workflows/`.
4. Any obvious hygiene issues (dead files, broken links, failing tests, missing `.gitignore` entries).

---

## Phase 2: Polish `README.md`
Rewrite or refine `README.md` so a reviewer understands `bayan`'s value within 30 seconds:
- **Header & Badges:** Project name, concise tagline, and relevant shields.io badges (License, Latest Release, CI status).
- **The Problem & Why `bayan` Matters:** Clearly explain the gap in the terminal ecosystem regarding Arabic/RTL text shaping and bidirectional rendering, and how `bayan` solves it.
- **Demo / Visuals Section:** Add a clean placeholder section (e.g., `<!-- TODO: Add before/after terminal screenshot or asciinema/GIF demo -->`) so the maintainer can drop in visuals.
- **Features:** Concise bullet list of what currently works (verified against the codebase).
- **Installation:** Accurate, copy-pasteable steps (package managers if available, pre-built binaries from Releases, and building from source).
- **Usage & Examples:** Real CLI commands and example outputs based on the actual code.
- **Roadmap / Architecture (Brief):** High-level overview of how it works and what's next.
- **Contributing & License:** Link to `CONTRIBUTING.md` and `LICENSE`.

---

## Phase 3: Open-Source Community & Governance Files
Create any of the following files that are missing (keep them concise and tailored to `bayan`):
1. **`LICENSE`**: Verify an OSI-approved license (e.g., MIT or Apache-2.0) exists. If missing, ask the maintainer which license they want before adding one.
2. **`CONTRIBUTING.md`**:
   - Local development setup & how to run tests.
   - How to open issues and submit pull requests.
   - Coding style / formatting / linting expectations.
3. **`CHANGELOG.md`**:
   - Initialize using [Keep a Changelog](https://keepachangelog.com/) format.
   - Populate `[Unreleased]` and any existing git tags/releases from `git log`.
4. **`.github/ISSUE_TEMPLATE/`**:
   - `bug_report.md` (include OS, terminal emulator, font, and reproduction steps).
   - `feature_request.md`
5. **`.github/PULL_REQUEST_TEMPLATE.md`**:
   - Short checklist (tests pass, formatted, changelog updated if needed).

---

## Phase 4: CI & Release Automation
Inspect `.github/workflows/` and set up clean, lightweight GitHub Actions:
1. **`ci.yml`**:
   - Triggers on `push` to main and `pull_request`.
   - Runs build, test suite, and linter/formatter checks for the project's language.
2. **`release.yml`**:
   - Triggers on version tags (`v*.*.*`).
   - Builds release binaries (cross-platform if applicable) and attaches them to a GitHub Release with auto-generated release notes.

---

## Phase 5: Code & Repo Hygiene
1. Run the project's formatter, linter, and test suite. Fix any trivial warnings or report anything that needs maintainer input.
2. Ensure `.gitignore` covers build artifacts, editor configs, and OS files.
3. Do **not** commit unrelated refactors—keep commits clean and logical.

---

## Phase 6: Final Output for the Maintainer
Once finished, provide a short summary containing:
1. **Changes Made:** List of files created/updated and verification results (tests/build status).
2. **Manual Steps Required:**
   - Suggested **GitHub Repository Description** (1 short sentence).
   - Suggested **GitHub Topics** (e.g., `arabic`, `rtl`, `bidi`, `terminal`, `cli`, `open-source`).
   - Reminder to add a before/after demo GIF/screenshot to `README.md`.
   - Exact `git tag` command to cut the next clean release (e.g., `v0.1.0` or next semver) so the Releases page is populated before submitting the OpenAI form.