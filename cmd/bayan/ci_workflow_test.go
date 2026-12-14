package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func repoRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	return filepath.Clean(filepath.Join(wd, "..", ".."))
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
		`CGO_ENABLED: "0"`,
		"gofmt -l .",
		"go vet ./...",
		"test/vtharness",
		"install.ps1",
		"scripts/manual_matrix_check.ps1",
		"actions/checkout@v7",
		"actions/setup-go@v7",
	} {
		if !strings.Contains(ci, want) {
			t.Errorf("ci.yml missing %q", want)
		}
	}

	relBytes, err := os.ReadFile(filepath.Join(root, ".github", "workflows", "release.yml"))
	if err != nil {
		t.Fatalf("read release.yml: %v", err)
	}
	rel := string(relBytes)
	for _, want := range []string{
		"actions/checkout@v7",
		"actions/setup-go@v7",
		"actions/attest-build-provenance@v4",
		"id-token: write",
		"attestations: write",
		"sha256sum *.zip *.tar.gz > checksums.txt",
		"bayan_smoke.exe",
	} {
		if !strings.Contains(rel, want) {
			t.Errorf("release.yml missing %q", want)
		}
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
}
