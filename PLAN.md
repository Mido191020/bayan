# BAYAN v1.0 — 5-by-5 Execution Plan

> **Rule:** Run **1 Batch (5 tasks) per fresh session**, then update checkboxes + Session Handoff and `/clear`.

## Batch 1 — UCD Tables & UAX #9 Core (`pkg/bidi`)
- [x] **1.1** Add `pkg/bidi/gen_tables.go` + generated 2-stage flat tables (`BidiClass`, `BidiBrackets`, `BidiMirroring`) from UCD (`testdata/ucd/`).
- [x] **1.2** Implement `pkg/bidi/uax9.go` core levels (`P2–P3`, `X1–X10` depth ≤125, `W1–W7` incl. `EN` vs `AN` and `ALM` vs `RLM`).
- [x] **1.3** Implement Rule `N0` paired brackets (stack ≤63), `N1–N2`, `I1–I2`, and `L1–L2` returning `ReorderIndices`.
- [x] **1.4** Add `pkg/bidi/ucd_conformance_test.go` running official `BidiTest.txt` and `BidiCharacterTest.txt` (100% pass).
- [x] **1.5** Add `pkg/bidi/fuzz_test.go` (`FuzzBidi`) asserting zero panics, bijection, and depth/bracket cap safety.

## Batch 2 — Logical Shaper & Width Engine (`pkg/shaper`)
- [x] **2.1** Add `pkg/shaper/gen_shaping.go` + flat UCD tables (`DerivedJoiningType`, Forms-B + Persian/Urdu Forms-A `پ چ ژ گ ک ی ے`).
- [x] **2.2** Implement `pkg/shaper/shaper.go` (`ShapeLogical`) with `ZWNJ`/`ZWJ`, Lam-Alef ligatures, and `LogIndex` mapping.
- [x] **2.3** Implement Tashkeel/Quranic mark (`U+064B–U+065F`, `U+06D6–U+06ED`) attachment with `CellWidth=0` + `U+FDFD` (`﷽`) guard.
- [x] **2.4** Implement `pkg/shaper/width.go` matching terminal cell geometry (combining=0, Lam-Alef=1, wide=2).
- [x] **2.5** Add `pkg/shaper/shaper_test.go` (Arabic/Persian/Urdu/Kurdish golden cases + `FuzzShaper`).

## Batch 3 — Attribute-Preserving Pipeline & Barriers (`pkg/bidi`, `internal/pipeline`)
- [x] **3.1** Implement `internal/pipeline/styled_rune.go` (`StyledRune` + minimal SGR diff emitter).
- [x] **3.2** Wire logical-shape-before-SGR-split so `fzf`/`ripgrep`/`bat` mid-word highlights never break Arabic joining.
- [x] **3.3** Implement `pkg/bidi/barriers.go` (`│`, `┃`, `║` table/diff/pane Reorder Barriers).
- [x] **3.4** Implement `pkg/bidi/isolate.go` (`UTS #55` LTR isolation for URLs, `C:\...` paths, JSON keys, CLI flags, backticks).
- [x] **3.5** Implement `OSC 8` per-rune link tracking with shared `id=` emission for split Arabic+English hyperlinks + unit tests.

## Batch 4 — Modern VT500 Protocol FSM (`pkg/vt`)
- [x] **4.1** Implement zero-alloc VT500 parser (`pkg/vt/parser.go`) + 4-byte UTF-8 carryover ring + ASCII fast-path.
- [x] **4.2** Implement `CSI ? 2026 h/l` (Synchronized Output) buffering + mandatory **1-second watchdog timeout** + `DECRQM`.
- [x] **4.3** Implement passive `OSC 133;A/B/C/D` zone tracking (`ZonePrompt` vs. `ZoneOutput`) + `OSC 11;?` leak guard.
- [x] **4.4** Implement `CSI ? 1049 h/l` Alt-Screen auto-bypass + `DCS`/`APC`/`OSC 1337` zero-touch image pass-through.
- [x] **4.5** Add `pkg/vt/parser_test.go` (`FuzzVTParser` 30s + 1s watchdog test + Kitty Keyboard colon `CSI u` stdin pass-through test).

## Batch 5 — Win32 ConPTY Hardening & WSL2/Unix PTY (`internal/pty`, `cmd/bayan`)
- [x] **5.1** Add `cmd/bayan/bayan.exe.manifest` (`<activeCodePage>UTF-8</activeCodePage>`, `<longPathAware>true</longPathAware>`) + `.syso` build wiring.
- [x] **5.2** Harden `internal/pty/conpty_windows.go` (`STARTF_USESTDHANDLES`, `runtime.Pinner`, 64 KB pipes, Job Object).
- [x] **5.3** Add optional side-by-side `conpty.dll` + `OpenConsole.exe` loader (`conpty_loader_windows.go`) with arch validation.
- [x] **5.4** Implement `internal/pty/pty_unix.go` (`TIOCSWINSZ` + `SIGWINCH`) for WSL2/Linux/macOS.
- [x] **5.5** Implement `BAYAN_ACTIVE=1` sentinel (anti-double-shaping) + ConPTY resize-storm `-race` test.

## Batch 6 — Accessibility & Security Guards (`internal/a11y`, `internal/security`)
- [x] **6.1** Implement `internal/a11y/detect_windows.go` checking BOTH `SPI_GETSCREENREADER` (`0x0046`) AND `Narrator.exe`.
- [x] **6.2** Wire `--a11y` / `BAYAN_A11Y=1` logical pass-through + `NO_COLOR` / `SPI_GETHIGHCONTRAST` compliance.
- [x] **6.3** Implement `internal/security/guard.go` (`U+E0000–U+E007F` tag scrubber + unbalanced `RLO`/`LRO` EOL terminator).
- [x] **6.4** Implement Zalgo combining-mark cap (default 4) + 1 MB unfinished-line ceiling in `internal/pipeline`.
- [x] **6.5** Add a11y + security tests (zero `U+FE70–U+FEFF` under `--a11y`, `CVE-2021-42574`, tag smuggling, 10k-mark Zalgo).

## Batch 7 — Torture Test, PGO Benchmarks & Developer UX (`testdata/`, `cmd/bayan`)
- [x] **7.1** Create `testdata/torture_100.json` (100 canonical RTL/AI-CLI/table/security cases) + golden runner test.
- [x] **7.2** Add `internal/pipeline/pgo_bench_test.go` (`0 allocs/op` ASCII fast-path, `< 50 µs` / 80-col Arabic line) + generate `default.pgo`.
- [x] **7.3** Implement `bayan init pwsh|bash|zsh` + bounded logical ring buffer for `Ctrl+Y` / `OSC 52` copy.
- [x] **7.4** Upgrade `bayan doctor` to 10-point check (`--json`, `--lang=ar|en`, `DECRPM` native BiDi auto-yield probe).
- [x] **7.5** Implement `bayan record --redact <cmd>` anonymized ANSI/UTF-8 hex capture for bug reports.

## Batch 8 — Signed Supply-Chain Release (`v1.0.0`)
- [ ] **8.1** Add `.goreleaser.yml` (`windows/amd64,arm64`, `linux/amd64,arm64`, `darwin/arm64`, `-trimpath`, SPDX SBOM, keyless `cosign`).
- [ ] **8.2** Wire Winget (strict numeric tags only, e.g. `1.0.0`), Scoop bucket, and Homebrew tap configs.
- [ ] **8.3** Wire Windows Authenticode signing workflow (SignPath Foundation or Azure Trusted Signing via GitHub Actions).
- [ ] **8.4** Add `govulncheck ./...` and cross-OS matrix CI workflow.
- [ ] **8.5** Run `goreleaser check` + `goreleaser release --snapshot --clean` + final `v1.0.0` release checklist.

---

## Session Handoff (Updated After Every Batch)
- **Branch:** `feat/v1.0` (never commit directly to `main`)
- **Last Completed Batch:** Batch 2 (Tasks 2.1 → 2.5 — `pkg/shaper` UCD joining/forms tables, `ShapeLogical` with `ZWNJ`/`ZWJ`/Lam-Alef/Tashkeel/`U+FDFD` guard, `width.go`, golden tests + `FuzzShaper` 20s pass)
- **Next Batch:** Batch 3 (Tasks 3.1 → 3.5 — Attribute-Preserving Pipeline & Barriers in `pkg/bidi`, `internal/pipeline`)
- **Blockers / Notes:** None. `testdata/ucd/ArabicShaping.txt` added for `go generate ./pkg/shaper`. Ready for `/clear` + Batch 3.
