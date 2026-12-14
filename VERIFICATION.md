# BAYAN v1.0 — Verification & Anti-Hallucination Gates

> **Golden Rule:** Never claim a task is done from reading code alone. Every task requires a real passing command output.

## 1. Per-Task Verification (Quiet & Targeted — Saves Quota)
Run ONLY the targeted test for the task you just wrote (omit `-v` unless it fails):
```powershell
go test -race -run TestSpecificName ./pkg/target
```
If it fails, inspect ONLY the failing test with `-v`:
```powershell
go test -race -v -run TestSpecificName ./pkg/target
```

## 2. Per-Batch Gate (Run ONCE After Task 5 of Every Batch)
```powershell
go vet ./...
go test -race -count=1 ./...
```
**Cross-compile check (Batch 5+):**
```powershell
$env:CGO_ENABLED="0"; $env:GOOS="windows"; $env:GOARCH="arm64"; go build ./cmd/bayan
$env:CGO_ENABLED="0"; $env:GOOS="linux";   $env:GOARCH="amd64"; go build ./cmd/bayan
```

## 3. Specialized Conformance Gates (Run in Their Respective Batches)
- **Batch 1 (UCD Conformance & Fuzz):**
  ```powershell
  go test -run TestUCD ./pkg/bidi
  go test -fuzz=FuzzBidi -fuzztime=20s ./pkg/bidi
  ```
- **Batch 2 (Shaper Fuzz):**
  ```powershell
  go test -fuzz=FuzzShaper -fuzztime=20s ./pkg/shaper
  ```
- **Batch 4 (VT Parser Fuzz):**
  ```powershell
  go test -fuzz=FuzzVTParser -fuzztime=30s ./pkg/vt
  ```
- **Batch 6 (Accessibility & Security Invariants):**
  - Assert `--a11y` emits **0** runes in `U+FE70–U+FEFF` and matches logical input byte-for-byte.
  - Assert `U+E0000–U+E007F` tags are stripped and unbalanced `RLO` (`U+202E`) never leaks past `\n`.
- **Batch 7 (Performance Budget):**
  ```powershell
  go test -bench=BenchmarkASCIIFastPath -benchmem ./internal/pipeline
  # Required: 0 allocs/op on ASCII fast-path
  go test -bench=BenchmarkArabicLine80 -benchmem ./internal/pipeline
  # Target: < 50,000 ns/op (50 us)
  ```
- **Batch 8 (Supply Chain):**
  ```powershell
  govulncheck ./...
  goreleaser check
  ```

## 4. Definition of Done (Per Batch)
1. All 5 tasks implemented with unit tests covering happy path + edge cases.
2. `go vet ./...` and `go test -race -count=1 ./...` exit `0`.
3. Zero unintended edits outside the batch's target packages (`git diff --stat` verified).
4. `PLAN.md` checkboxes updated + 3-line Session Handoff written.
