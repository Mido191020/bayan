## Summary
<!-- Briefly describe what this PR does and why. -->

## Type of Change
- [ ] Bug fix (non-breaking change which fixes an issue)
- [ ] New feature (non-breaking change which adds functionality)
- [ ] Documentation / Governance update

## AI & Verification Checklist (Required)
- [ ] **AI Disclosure:** I did not use AI tools, OR I used AI tools and personally verified every line per [AI_POLICY.md](../AI_POLICY.md).
- [ ] **Real Behavioral Tests:** Added/updated non-vacuous tests that fail without the fix and pass with it.
- [ ] **Checks Pass:**
  - `gofmt -l .` is empty
  - `CGO_ENABLED=0 go vet ./...` passes
  - `CGO_ENABLED=1 go test -race -count=1 -p 1 ./...` passes
  - `(cd test/vtharness && CGO_ENABLED=1 go test -race -count=1 ./...)` passes
