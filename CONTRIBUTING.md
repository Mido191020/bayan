# Contributing to Bayan

Thank you for contributing to Bayan! We keep contributions fast, focused, and strictly pure-stdlib Go 1.24 (zero external dependencies in `go.mod`).

## Two Contribution Lanes

### 1. Direct-PR Lane (15-Minute Wins)
Open a PR directly without filing an issue first for:
- Documentation, typo, or `README.md` / `docs/` clarifications
- UCD / RTL / BiDi test cases in `pkg/bidi`, `pkg/shaper`, or `internal/pipeline`
- Small, self-contained bug fixes with a clear failing-then-passing test

### 2. Issue-First Lane
Open an issue (or comment on an existing one) before writing code for:
- New CLI subcommands or flags
- Architectural changes to `pkg/bidi`, `pkg/shaper`, `pkg/vt`, or ConPTY/PTY wrappers
- Changes to `go.mod` (note: external dependencies are not accepted for core packages)

## Standard Test & Verification Commands

Run these before opening any PR:

```powershell
gofmt -l .
$env:CGO_ENABLED=0; go vet ./...
$env:CGO_ENABLED=1; go test -race -count=1 -p 1 ./...
cd test/vtharness; $env:CGO_ENABLED=1; go test -race -count=1 ./...
```

See [AI_POLICY.md](AI_POLICY.md) for our policy on AI-assisted contributions.
