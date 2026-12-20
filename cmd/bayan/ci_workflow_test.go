package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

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
		"actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7",
		"actions/setup-go@d8cbb8045d7f43706b9177cceb36c1f91a6644d5 # v7",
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
		"actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7",
		"actions/setup-go@d8cbb8045d7f43706b9177cceb36c1f91a6644d5 # v7",
		"actions/attest-build-provenance@4d101475d8b20a2381f78447822ac1eab6504dd8 # v4",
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
