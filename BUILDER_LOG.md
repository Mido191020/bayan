# Bayan Builder Log

This log records every milestone (M0–M7) completed in `C:\dev\bayan-builder`, including timestamps, files changed, TDD failing-test -> fix -> passing `go test -race` results, and verification output.

---
## Milestone M0 — Docs Cleanup & `docs/v1-cleanup-readme` (PR #7)
- **Timestamp:** 2026-12-14T19:25:00+02:00
- **Branch:** `docs/v1-cleanup-readme` (`284d27e`, pushed to `origin/docs/v1-cleanup-readme`, PR #7 kept open)
- **Files Changed:**
  - `README.md`: Fixed piped line-ending wording (`Retains line separation`), clarified `Ctrl+Y` scope (latest AGY assistant response), narrowed Alt-Screen (`?1049h`) / redraw pass-through claim + `--bidi-mode=off`, distinguished `bayan doctor --fix` existing vs missing `font` key behavior.
  - `docs/QUICKSTART.md`: Fixed Alt-Screen / `--bidi-mode=off`, line-ending wording, added `Shell Setup (bayan init pwsh)` section, fixed `WezTerm` vs `GNOME Terminal / Konsole / Mintty`.
  - `docs/VERIFICATION_MATRIX.md`: Updated stale `v0.4/v0.5` -> `v0.4.1`, added `Ghostty`, `iTerm2`, and `WEZTERM_PANE`.
  - `docs/research/*`: Deleted 22 non-public research/archive/copy files.
- **Verification:** `CGO_ENABLED=0 go test -count=1 ./...` — all 15 packages passed.

---
## Milestone M1 — Release, CI, Manifest, Installer & Script Hardening
- **Timestamp:** 2026-12-14T19:32:00+02:00
- **Branch:** `fix/v1-hardening`
- **Files Changed:**
  - `.github/workflows/release.yml`: Added `choco install syft -y` before GoReleaser for SBOM generation.
  - `.goreleaser.yml`: Set `skip_upload: true` on `scoops`, `brews`, and `winget` until dedicated PAT is configured.
  - `.github/workflows/ci.yml`: Removed stale `feat/v1.0` trigger, added `go build` check, added `-race` to `test/vtharness`, aligned `vulncheck` Go version to `1.24`.
  - `.coderabbit.yaml` & `.github/dependabot.yml`: Added `pkg/bidi/**`, `pkg/shaper/**`, `pkg/vt/**`, `go.sum`, `!*.zip`, Dependabot grouping + PR limits.
  - `cmd/bayan/bayan.exe.manifest`: Added Win10/11 `<compatibility>` GUID and `<trustInfo>` (`asInvoker`).
  - `install.ps1`: Validated `$Tag` semver, guarded empty `LOCALAPPDATA`, preserved `REG_EXPAND_SZ` in User `Path`, handled locked `bayan.exe` copy, used `$PwshCmd.Source`, checked `$LASTEXITCODE` after `doctor`.
  - `scripts/manual_matrix_check.ps1`: Replaced PS7 `??` with PS 5.1 `if/else`, removed `C:\Users\Mido` paths, added `$LASTEXITCODE` checks and `try/finally` temp cleanup.
  - `cmd/bayan/ci_workflow_test.go`: Walked up to `go.mod`, added assertions for `go build`, `go test -race`, `permissions:`, `syft`, manifest GUID/`asInvoker`, and PS 5.1 script invariants.
- **Verification:** `CGO_ENABLED=0 go test -race -count=1 ./cmd/bayan` & `TestStreamFilter64KiBLineDoSCap` (`internal/bidi`) passed.

---
## Milestone M2 — Doctor & Font Diagnostics Hardening
- **Timestamp:** 2026-12-14T19:30:00+02:00
- **Branch:** `fix/v1-hardening`
- **TDD:** Added 4 failing tests in `internal/doctor/fix_test.go` (`TestFindJSONCStringValue_UnterminatedEscapeAndComments`, `TestFixFontConfig_PreservesExistingBackup`, `TestRun10Point_DECRPMModePrefixAndLocale`, `TestAnalyzeFont_PartialFormsBReportsMissingFormsB`), confirmed failure, then fixed:
  - `internal/doctor/fix.go`: Guarded `i+1 < n` on `\` escapes, added `skipJSONCWSAndComments`, added `Microsoft.WindowsTerminalPreview_8wekyb3d8bbwe`, preserved existing `.bayan.bak`.
  - `internal/doctor/doctor10.go`: Required `?2501;` prefix in DECRPM matching, checked `LC_ALL`/`LC_CTYPE`/`LANG` UTF-8 locale, passed `detailOrNotSet(a11ySt.Source)`.
  - `internal/doctor/runtime_windows.go`: Checked `procGetConsoleOutCP.Find()` and included detected `cp` in `WIN_CODEPAGE_NOT_UTF8`.
  - `internal/doctor/font.go` & `doctor.go`: Fixed `AnalyzeFont` partial Forms-B reporting without shadowing `FONT_MISSING_LAM_ALEF`; prioritized exact font filename matches in `findFontFile`.
  - `cmd/bayan/doctor.go`: Refactored `runDoctorWithIO(args, stdout, stderr) int` with `flag.ContinueOnError`, `--lang`, `--json`, unified exit code, and post-`--fix` re-verification.
- **Verification:** `CGO_ENABLED=1 go test -race -count=1 -p 1 ./internal/doctor ./cmd/bayan` — both packages passed.

---
## Milestone M3 — ConPTY Concurrency, Loader Security & CLI Hardening
- **Timestamp:** 2026-12-14T19:33:00+02:00
- **Branch:** `fix/v1-hardening`
- **TDD:** Added failing tests in `internal/pty/sentinel_test.go` (Windows case-insensitive `bayan_active=0` replacement) and `cmd/bayan/ux_test.go` (`RedactCapture` CSI preservation, `InitScript(" PowerShell ")` `@args` splatting, `--a11y` alias), confirmed failure, then fixed:
  - `internal/pty/conpty_windows.go`: Tracked `forwardHostStdin`, `watchTerminalResize`, and `Ctrl+Y` clipboard goroutines with `sync.WaitGroup`; terminated `hJob` before `ClosePseudoConsole`/`<-outDone`; guarded `nc <= 0 || nr <= 0`.
  - `internal/pty/conpty_loader_windows.go`: Resolved `filepath.EvalSymlinks`, validated `IMAGE_FILE_DLL` (`0x2000`), and loaded with `LoadLibraryExW(LOAD_LIBRARY_SEARCH_DLL_LOAD_DIR | LOAD_LIBRARY_SEARCH_SYSTEM32)`.
  - `internal/pty/sentinel.go`: Case-insensitive `BAYAN_ACTIVE=` matching on Windows.
  - `internal/pty/conpty_other.go` & `pty_unix.go`: Wired `RunOptions`/`WithActiveSentinel`/`errors.As`/`ctx.Err()`; switched `SetWinsize` from `f.Fd()` to `f.SyscallConn()`, rejected `0x0`, and guarded `WatchSIGWINCH`.
  - `cmd/bayan/main.go`, `init.go`, `record.go`: Wired `bayan record`, added `--a11y` alias, removed dead `WithActiveSentinel` call, called `cancel()` before `os.Exit`, preserved child exit codes, handled empty stdin/`\r\n`, used `@args` splatting, preserved CSI structure in `RedactCapture` with 1 MiB cap.
- **Verification:** `CGO_ENABLED=1 go test -race -count=1 -p 1 ./internal/pty ./cmd/bayan` — both packages passed.

---
## Milestone M4 — Core Engine: UAX #9, VT500, Shaper, Security, Pipeline & VTHarness
- **Timestamp:** 2026-12-14T19:38:30+02:00
- **Branch:** `fix/v1-hardening`
- **TDD:** Added failing tests in `pkg/bidi/m4_hardening_test.go`, `pkg/vt/m4_hardening_test.go`, `internal/pipeline/m4_hardening_test.go`, and wired `fields[4]` / `@Reorder:` L2 checks in `pkg/bidi/ucd_conformance_test.go`. Confirmed failures, then fixed:
  - `pkg/bidi/uax9.go`, `isolate.go`, `barriers.go`: Added `ApplyL4Mirroring`, UAX #9 P1 `ClassB` paragraph splitting (`resolveSingleParaCore`), Unix path isolation (`/`, `~/`, `./`, `../`), `---` rule exclusion, and dashed vertical box-drawing barriers. *(Kept `bpaMaxStack` `return` per BD16.)*
  - `pkg/bidi/ucd_conformance_test.go`: Wired `fields[4]` and `@Reorder:` with X9-removed index filtering so all UCD L2 reorder cases are verified.
  - `pkg/vt/parser.go` & `handlers.go`: Restricted `IsASCIIFastPath` to `0x20 <= b && b < 0x7f`, shifted UTF-8 carryover bytes on malformed sequences, added `?1047h/l`, chained color queries (`10;#fff;?`, `4;...;?`, `13..19`), and `IsKittyCSIu` colon-less + optional `ESC[` support.
  - `pkg/shaper/shaper.go` & `width.go`: Replaced `consumed` slice with `skipIdx := -1`, fixed `U+06DD`/`U+0600` width (`1`), Hangul Jamo medial/trailing (`0`), and `U+2600..U+27BF` 1-cell symbols.
  - `internal/security/guard.go`: Prevented invisible non-`Cf` (`U+2800`, `U+3164`, `U+115F`, `U+1160`) from resetting `combiningRun`, and allowed Quranic marks (`U+06D6..U+06ED`) up to 6.
  - `internal/pipeline/` (`line.go`, `styled_rune.go`, `osc8.go`, `ring.go`, `ceiling.go`, `torture_test.go`): Accumulated SGR attributes instead of overwriting, validated/normalized SGR in `StyleTable.Intern` + nil guards, rejected `;`/C1 in `LinkTable.Intern` + `Reset()`, guarded zero-cap `LogicalRingBuffer` + `75KB` OSC 52 cap, bounded `ApplyLineCeiling` UTF-8 backtrack to 3 bytes, and preserved `StyleID`/`LinkID` + `t.Run` + `Expected`/Tag/SGR assertions in `TestTorture100`.
  - `test/vtharness/grid_oracle_test.go`: Verified `got.Lines[1][4..8]` logical Arabic in alt-screen, checked `json.MarshalIndent` error, and added `sgr_colors_preserved_on_rtl_and_ltr_cells`.
- **Verification:** `CGO_ENABLED=1 go test -race -count=1 -p 1 ./pkg/... ./internal/pipeline ./internal/security` and `(cd test/vtharness && go test -race -count=1 ./...)` — all passed.

---
## Milestone M5 — Stream Filter Security, Clipboard, A11y & Termcap Hardening
- **Timestamp:** 2026-12-14T19:41:00+02:00
- **Branch:** `fix/v1-hardening`
- **TDD:** Added failing tests in `internal/bidi/m5_hardening_test.go`, `internal/sanitize/m5_hardening_test.go`, `internal/a11y/m5_hardening_test.go`, and `internal/termcap/m5_hardening_test.go`. Confirmed failure, then fixed:
  - `internal/bidi/stream_vt_parser.go` & `stream_filter.go`: Added unified `isBlockedOSC` blocking OSC 52 (incl. zero-padded `052`) and chained OSC 4/10–19 `?` queries across `dispatchSeq`, `vtOSCEscape`, `CAN`/`SUB`, `MaxOSCBytes` overflow, and `FlushPartial(true)` in both prose and bypass modes; fixed `f.width` on idle partial flush and `f.lineHasGlyphs = false` reset.
  - `internal/bidi/stream_sync_probe.go` & `stream_fastpath.go`: Added `isHomeCUPParams` (`1`, `;1`, `1;`, `0;0`, `01;01`), `DECSED` (`?0J`/`?2J`) + `CHA`/`CUB`/`VPA`/`IL`/`DL` redraw CSIs, `enterInlineBypass(1)` in `abortSyncProbeToBypass`, cleared sticky `inSyncBypass` on timeout, and fixed 4-byte emoji `hasIncompleteUTF8Tail` (`n - 4`).
  - `internal/sanitize/clipboard.go`: Added 4 MiB cap, stripped `\r` pastejacking, stripped 8-bit/UTF-8 C1 (`0x9B`) and ISO-2022 multi-byte ESC sequences, stopped CSI at `\n`, and ran `TrimRight` after stripping controls/BiDi.
  - `internal/a11y/detect_windows.go`: Added `nil` guard, `nvda.exe` and `jfw.exe` detection alongside `Narrator.exe`.
  - `internal/termcap/detect.go`: Fixed `cliMode="force"`/`"off"` precedence over `BAYAN_ACCESSIBLE`, prioritized explicit terminal env vars (`WT_SESSION`, `KITTY_WINDOW_ID`, `TERM_PROGRAM`, etc.) over inherited `VTE_VERSION`/`KONSOLE_VERSION`.
- **Verification:** `CGO_ENABLED=1 go test -race -count=1 -p 1 ./internal/bidi ./internal/sanitize ./internal/a11y ./internal/termcap` — all 4 packages passed.

---
## Milestone M6 — AGY, TUI, Terminal Renderer, Term & Governance Docs
- **Timestamp:** 2026-12-14T19:43:30+02:00
- **Branch:** `fix/v1-hardening`
- **TDD:** Added failing tests in `internal/agy/m6_hardening_test.go`, `internal/term/m6_hardening_test.go`, `internal/bidi/m6_hardening_test.go`, and fixed vacuous `internal/agy/qa_adversarial_test.go`. Confirmed failure, then fixed:
  - `internal/agy/discovery.go` & `qa_adversarial_test.go`: Prioritized `HasLock` for `activeID` selection; fixed `qa_adversarial_test.go` to use `conversationId`/`display` + real transcript files.
  - `internal/tui/app.go`: Sanitized `tc.Name`, `statusMsg`, and `agyDir` before stdout; guarded `KeyResize` `<= 0`; re-clamped `pickerIdx` on `reloadData()`; made `padOrClipRunes` ANSI CSI-aware.
  - `internal/bidi/terminal.go`: Stripped blocked OSC sequences under `DisableBiDi` (`stripBlockedOSCs`) and bounded `renderTable` cell width to prevent overflow on narrow terminals.
  - `internal/term/osc52.go` & `console_other.go`: Lowered `MaxOSC52RawBytes` to `74991` (wire length `99,997 <= 100,000`); clamped `COLUMNS`/`LINES` to `1..1000`.
  - `docs/architecture/ARCHITECTURE.md` & `SECURITY.md`: Updated package map (`stdlib ioctl`, `cmd/bayan/init.go`, `test/vtharness/`) and supported versions (`1.0.x`, `0.4.x`).
- **Verification:** `CGO_ENABLED=1 go test -race -count=1 -p 1 ./internal/agy ./internal/tui ./internal/bidi ./internal/term` — all 4 packages passed.

---
## Milestone M7 — Full End-to-End Verification Suite
- **Timestamp:** 2026-12-14T19:46:30+02:00
- **Branch:** `fix/v1-hardening`
- **Verification Commands Run & Passed (0 failures):**
  1. `gofmt -l .` — clean (empty output)
  2. `CGO_ENABLED=0 go vet ./...` — passed
  3. `CGO_ENABLED=1 go test -race -count=1 -p 1 ./...` — all 15 packages passed
  4. `(cd test/vtharness && CGO_ENABLED=1 go test -race -count=1 ./...)` — passed
  5. `CGO_ENABLED=0 go build -ldflags="-s -w" -o bayan_m7_test.exe ./cmd/bayan` — built cleanly; `bayan --version`, `demo --width 70`, `record -`, `doctor --json` (exit 0) all passed; temp binary deleted
  6. `powershell -NoProfile -File .\scripts\manual_matrix_check.ps1` — passed end-to-end
- **Safety:** `C:\dev\bayan` untouched (`main`/`docs/v1-cleanup-readme` preserved); PR #7 pushed on `docs/v1-cleanup-readme` (kept open); PR #8 untouched.

---
## Milestone P2-1 — v1.0 Engine Wiring, Manifest `.syso`, Codegen Polish & OSS Governance
- **Timestamp:** 2026-12-15T00:18:00+02:00
- **Branch:** `fix/v1-hardening`
- **Files Changed:**
  - `cmd/bayan/main.go` & `cmd/bayan/v1_wiring_test.go`: Wired `internal/pipeline` + `pkg/bidi` + `pkg/shaper` into `renderPipeLine` for piped stdin (`-`) with TDD test `TestRenderPipeLine_UsesV1Pipeline_PreservesArabicJoiningAcrossSGR`. Added `//go:generate rsrc` directives for Windows manifest `.syso` embedding.
  - `.github/workflows/release.yml`: Added `rsrc` `.syso` manifest embedding step for `amd64` and `arm64` before GoReleaser.
  - `pkg/bidi/gen_tables.go`: Fixed `0x1EE00..0x1EEFF` (`AL`) shadowing by `0x1E800..0x1EFFF` (`R`) and moved `0x0870..0x089F` to `AL`.
  - `pkg/shaper/shaper.go`: Added `//go:generate go run gen_shaping.go`.
  - `AI_POLICY.md`, `.github/PULL_REQUEST_TEMPLATE.md`, `.github/ISSUE_TEMPLATE/rtl_rendering_bug.yml`, `CONTRIBUTING.md`, `ROADMAP.md`: Added AI contribution policy, PR/issue templates, Direct-PR vs Issue-First lanes, and v1.0–v1.2 roadmap.
  - `pkg/bidi/example_test.go`, `pkg/shaper/example_test.go`, `pkg/vt/example_test.go`: Added runnable GoDoc `Example` tests.
- **Verification:** `gofmt -l .` (clean), `CGO_ENABLED=0 go vet ./...` (passed), `(cd test/vtharness && CGO_ENABLED=1 go test -race -count=1 ./...)` (passed), `go build -ldflags="-s -w"` + `--version` (passed), `scripts/manual_matrix_check.ps1` (passed).
