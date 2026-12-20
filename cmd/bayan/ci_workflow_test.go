package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const workflowUsesKey = `(?i:uses|'uses'|"uses")\s*:`

var (
	workflowUsesLineRe = regexp.MustCompile(`^\s*(-\s+)?` + workflowUsesKey + `\s*(\S+)\s*$`)
	workflowUsesKeyRe  = regexp.MustCompile(`(^|[\s,{])` + workflowUsesKey)
	workflowCommentRe  = regexp.MustCompile(`(^|\s+)#.*$`)
	pinnedActionRefRe  = regexp.MustCompile(`^([^@\s]+)@([0-9a-f]{40})$`)
)

func verifyWorkflowActionPinning(workflowName, content string, requiredActions []string) error {
	found := make(map[string]bool)
	lines := strings.Split(content, "\n")
	for idx, rawLine := range lines {
		line := workflowCommentRe.ReplaceAllString(rawLine, "")
		m := workflowUsesLineRe.FindStringSubmatch(line)
		if m == nil {
			// Only allow one action per block-style line. Reject inline mappings
			// and unsupported values instead of silently missing another action.
			if workflowUsesKeyRe.MatchString(line) {
				return fmt.Errorf("%s:%d unsupported uses syntax, use a block-style step with a pinned SHA", workflowName, idx+1)
			}
			continue
		}
		ref := strings.Trim(m[2], `"'`)
		pm := pinnedActionRefRe.FindStringSubmatch(ref)
		if pm == nil {
			return fmt.Errorf("%s:%d uses unpinned or non-40-hex action ref %q", workflowName, idx+1, ref)
		}
		found[pm[1]] = true
	}
	for _, req := range requiredActions {
		if !found[req] {
			return fmt.Errorf("%s missing required pinned action %q", workflowName, req)
		}
	}
	return nil
}

func TestVerifyWorkflowActionPinning(t *testing.T) {
	t.Run("simulated dependabot SHA bump passes", func(t *testing.T) {
		yml := `
jobs:
  test:
    steps:
      - uses: actions/checkout@0123456789abcdef0123456789abcdef01234567 # v7
      - "uses": 'actions/setup-go@fedcba9876543210fedcba9876543210fedcba98' # v7
      # - uses: actions/checkout@main
`
		if err := verifyWorkflowActionPinning("ci.yml", yml, []string{"actions/checkout", "actions/setup-go"}); err != nil {
			t.Fatalf("expected bumped 40-hex SHA to pass, got: %v", err)
		}
	})

	const pinned = `
jobs:
  test:
    steps:
      - uses: actions/checkout@0123456789abcdef0123456789abcdef01234567 # v7
`
	t.Run("missing required action", func(t *testing.T) {
		err := verifyWorkflowActionPinning("ci.yml", pinned, []string{"actions/checkout", "actions/setup-go"})
		if err == nil || !strings.Contains(err.Error(), "missing required pinned action \"actions/setup-go\"") {
			t.Fatalf("expected a missing setup-go error, got %v", err)
		}
	})

	// Keep the required action present so a missing-action error can't mask a skipped step.
	for _, step := range []string{
		"uses: actions/checkout@v7",
		"uses: actions/checkout@main",
		"'uses': actions/setup-go@v7",
		`"uses" : "actions/setup-go@main"`,
		"{ uses: actions/setup-go@v7 }",
		`{name: Setup, "uses": "actions/setup-go@main"}`,
		"uses: >-\n          actions/setup-go@main",
	} {
		t.Run(step, func(t *testing.T) {
			err := verifyWorkflowActionPinning("ci.yml", pinned+"      - "+step+"\n", []string{"actions/checkout"})
			if err == nil || !strings.Contains(err.Error(), "ci.yml:6") {
				t.Fatalf("expected a pinning error on line 6, got %v", err)
			}
		})
	}
}

func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatalf("could not locate go.mod from %s", dir)
		}
		dir = parent
	}
}

func TestCICDWorkflowsAndInstallerInvariants(t *testing.T) {
	root := repoRoot(t)

	ciBytes, err := os.ReadFile(filepath.Join(root, ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatalf("read ci.yml: %v", err)
	}
	ci := string(ciBytes)
	for _, want := range []string{
		"windows-latest",
		"ubuntu-latest",
		"macos-latest",
		`CGO_ENABLED: "1"`,
		"permissions:",
		"gofmt -l .",
		"go vet ./...",
		"go build",
		"go test -race",
		"test/vtharness",
		"install.ps1",
		"scripts/manual_matrix_check.ps1",
	} {
		if !strings.Contains(ci, want) {
			t.Errorf("ci.yml missing %q", want)
		}
	}
	if err := verifyWorkflowActionPinning("ci.yml", ci, []string{
		"actions/checkout",
		"actions/setup-go",
	}); err != nil {
		t.Errorf("ci.yml action pinning: %v", err)
	}

	relBytes, err := os.ReadFile(filepath.Join(root, ".github", "workflows", "release.yml"))
	if err != nil {
		t.Fatalf("read release.yml: %v", err)
	}
	rel := string(relBytes)
	for _, want := range []string{
		"id-token: write",
		"attestations: write",
		"dist/checksums.txt",
		"bayan_smoke.exe",
		"syft",
	} {
		if !strings.Contains(rel, want) {
			t.Errorf("release.yml missing %q", want)
		}
	}
	if err := verifyWorkflowActionPinning("release.yml", rel, []string{
		"actions/checkout",
		"actions/setup-go",
		"sigstore/cosign-installer",
		"goreleaser/goreleaser-action",
		"actions/attest-build-provenance",
	}); err != nil {
		t.Errorf("release.yml action pinning: %v", err)
	}

	instBytes, err := os.ReadFile(filepath.Join(root, "install.ps1"))
	if err != nil {
		t.Fatalf("read install.ps1: %v", err)
	}
	inst := string(instBytes)
	for _, want := range []string{
		"bayan_${Tag}_windows_${Arch}",
		"checksums.txt",
		"Get-FileHash",
		`Windows Terminal\Fragments\bayan`,
		"Cascadia Mono, Courier New",
	} {
		if !strings.Contains(inst, want) {
			t.Errorf("install.ps1 missing %q", want)
		}
	}

	manifestBytes, err := os.ReadFile(filepath.Join(root, "cmd", "bayan", "bayan.exe.manifest"))
	if err != nil {
		t.Fatalf("read bayan.exe.manifest: %v", err)
	}
	manifest := string(manifestBytes)
	for _, want := range []string{
		"{8e0f7a12-bfb3-4fe8-b9a5-48fd50a15a9a}",
		`level="asInvoker"`,
		"activeCodePage",
		"longPathAware",
	} {
		if !strings.Contains(manifest, want) {
			t.Errorf("bayan.exe.manifest missing %q", want)
		}
	}

	ps1Bytes, err := os.ReadFile(filepath.Join(root, "scripts", "manual_matrix_check.ps1"))
	if err != nil {
		t.Fatalf("read manual_matrix_check.ps1: %v", err)
	}
	ps1 := string(ps1Bytes)
	if strings.Contains(ps1, "??") {
		t.Errorf("manual_matrix_check.ps1 must not use PS7-only ?? operator")
	}
	if strings.Contains(ps1, `C:\Users\Mido`) {
		t.Errorf("manual_matrix_check.ps1 must not contain personal C:\\Users\\Mido path")
	}
}
