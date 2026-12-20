## Summary
<!-- Briefly describe what this PR does and why. -->

## Type of Change
- [ ] Bug fix (non-breaking change which fixes an issue)
- [ ] New feature (non-breaking change which adds functionality)
- [ ] Documentation / Governance update

## AI & Verification Checklist (Required)
- [ ] **No AI used:** I wrote all changes in this PR without AI assistance.
- [ ] **AI used:** I used AI tools and personally verified every line per [AI_POLICY.md](https://github.com/Mido191020/bayan/blob/main/AI_POLICY.md).
- [ ] **Real Behavioral Tests:** Added/updated non-vacuous tests that fail without the fix and pass with it (or `N/A` for doc-only PRs).
- [ ] **Checks Pass:**
  - `gofmt -l .` is empty
  - `CGO_ENABLED=0 go vet ./...` passes
  - `CGO_ENABLED=1 go test -race -count=1 -p 1 ./...` passes
  - `(cd test/vtharness && CGO_ENABLED=1 go test -race -count=1 ./...)` passes
