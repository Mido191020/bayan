## Summary
Briefly describe what this PR changes and why.

## Related Issues
Closes #

## Checklist
- [ ] Code is formatted with `gofmt` (`gofmt -l .` produces no output)
- [ ] `go vet ./...` passes with no warnings
- [ ] `go test -v -count=1 ./...` passes (with `CGO_ENABLED=0`)
- [ ] Added/updated unit tests for any new shaping, BiDi, ANSI, or transcript behavior
- [ ] Updated `CHANGELOG.md` under `[Unreleased]` (if user-visible)
- [ ] No unintended external dependencies added to `go.mod`
