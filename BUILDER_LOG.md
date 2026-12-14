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
