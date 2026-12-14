# BAYAN — Agent Operating Instructions

> **Repo:** `github.com/Mido191020/bayan` (`C:\dev\bayan`) | **Go:** 1.24 (`CGO_ENABLED=0`)
> **Mode:** 5-by-5 Micro-Batch Execution (Zero Hallucination, Minimum Token Quota)

## 1. Progressive Disclosure (Do NOT Pre-Load Everything)
- **Always read first:** `INSTRUCTIONS.md` (this file) + `PLAN.md` (active batch only).
- **Read on demand ONLY:**
  - `ARCHITECTURE.md` — only when starting a new package or layer.
  - `DESIGN.md` — only for the exact struct/interface needed by your current task.
  - `VERIFICATION.md` — when running per-task and per-batch checks.
- **Never** dump the full repo tree or read unrelated packages. Open only the 1–3 files named in the current task.

## 2. Hard Invariants (NEVER Violate)
1. **Pure Go (`CGO_ENABLED=0`):** Never add C bindings (`FriBidi`, `HarfBuzz`, `SheenBidi` C libs). Keep root `go.mod` zero-dependency (use `syscall.NewLazyDLL` on Windows; Unix PTY only under `//go:build !windows`).
2. **Option E Boundaries (Do NOT Cross):**
   - **OWN:** Piped/streamed RTL, AI CLIs (Claude Code/Codex/Gemini CLI), tables/diffs/logs, `UTS #55` token isolation, SGR/`OSC 8` preservation, `DEC 2026`, `OSC 133`, `Ctrl+Y`/`OSC 52` copy, `--a11y`, security guards, `bayan doctor`.
   - **BYPASS:** Alternate-screen 2D TUIs (`CSI ? 1049 h`: `nvim`, `helix`, `emacs -nw`, `htop`, `OpenCode`), `PSReadLine` internals, and raw binary/image frames (`DCS`/Sixel, `APC`/Kitty Gfx, `OSC 1337`).
3. **Pipeline Order:** Always run **Arabic contextual shaping on logical text BEFORE UAX #9 L2 visual reordering**. Never split Arabic words on SGR codes before shaping.
4. **ASCII Fast-Path:** Pure ASCII chunks (`all bytes < 0x80`, idle VT state) MUST pass through byte-for-byte with `0 allocs/op`.
5. **Preserve Working `v0.4.0` Code:** Evolve existing packages incrementally; never rewrite unrelated working modules.
6. **Git Branch Discipline (`feat/v1.0`):** Always work, commit, and document on branch `feat/v1.0` (verify `git branch --show-current` is `feat/v1.0` before editing). NEVER commit directly to `main`.

## 3. Quota-Saving Execution Rules (5-by-5 Protocol)
- Execute **exactly 1 Batch (5 tasks)** per session, strictly in order (`1 → 5`).
- **Per Task:**
  1. Read ONLY the target file(s) for that task.
  2. Implement the minimal change + its focused Unit Test.
  3. Run a **quiet, targeted test** (NEVER `go test -v ./...` on success):
     ```powershell
     go test -race -run TestTargetName ./pkg/target
     ```
  4. Only add `-v` if a specific test fails.
- **End of Batch (After Task 5):**
  1. Run the batch gate from `VERIFICATION.md` (`go test -race ./...` + `go vet ./...`).
  2. Check off `[x]` in `PLAN.md` and write a 3-line **Session Handoff** at the bottom of `PLAN.md`.
  3. Commit all batch changes to branch `feat/v1.0` (never `main`).
  4. **STOP.** Tell the user the batch is complete and ready for `/clear` + next batch.

## 4. Prompt-Cache Discipline
- **Never edit** `INSTRUCTIONS.md`, `ARCHITECTURE.md`, or `DESIGN.md` mid-batch. Only mutate code, tests, and `PLAN.md`.
