# Bayan Builder Log

This log records every milestone (M0–M7) completed in `C:\dev\bayan-builder`, including timestamps, files changed, TDD failing-test -> fix -> passing `go test -race` results, and verification output.

---
## Milestone M0 — Docs Cleanup & `docs/v1-cleanup-readme`
- **Timestamp:** 2026-12-14T17:11:00+02:00
- **Branch:** `docs/v1-cleanup-readme`
- **Files Changed:**
  - `docs/QUICKSTART.md` (fixed `cmd/bayan/main.go` path & WezTerm -> GNOME Terminal native BiDi note)
  - `docs/research/*` (deleted 22 non-public research/archive files)
  - `BUILDER_LOG.md` (created)
- **Verification:** `CGO_ENABLED=0 go test ./...` — all 15 packages passed.
- **Git:** Committed and pushed to `origin/docs/v1-cleanup-readme` (PR #7 kept open).

---
