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
