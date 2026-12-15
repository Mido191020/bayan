package doctor

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRun10Point_NotSetEnvVars(t *testing.T) {
	t.Setenv("LC_ALL", "")
	t.Setenv("LC_CTYPE", "")
	t.Setenv("LANG", "")
	t.Setenv("BAYAN_ACTIVE", "")
	t.Setenv("NO_COLOR", "")

	rep := Run10Point("en", "")
	for _, c := range rep.Checks {
		if c.ID == 3 || c.ID == 4 || c.ID == 6 {
			if c.Detail != "(not set)" {
				t.Errorf("check %d (%s) Detail = %q, want %q", c.ID, c.Name, c.Detail, "(not set)")
			}
		}
	}
}

func TestFixFontConfig_WindowsTerminal_UpdateBackupIdempotent(t *testing.T) {
	dir := t.TempDir()
	wtPath := filepath.Join(dir, "settings.json")
	orig := `{
  // User comment
  "profiles": {
    "defaults": {
      "font": {
        "face": "Cascadia Mono"
      }
    }
  }
}
`
	if err := os.WriteFile(wtPath, []byte(orig), 0644); err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	err := FixFontFiles(FixOptions{
		WTPath: wtPath,
		Yes:    true,
		In:     strings.NewReader(""),
		Out:    &out,
	})
	if err != nil {
		t.Fatalf("FixFontFiles failed: %v", err)
	}

	// Backup must exist with original content
	bak, err := os.ReadFile(wtPath + ".bayan.bak")
	if err != nil {
		t.Fatalf("expected backup file: %v", err)
	}
	if string(bak) != orig {
		t.Fatalf("backup content mismatch")
	}

	// Updated file must contain "Cascadia Mono, Courier New" and preserve comment
	updated, err := os.ReadFile(wtPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(updated), "Cascadia Mono, Courier New") {
		t.Fatalf("expected updated font face, got:\n%s", string(updated))
	}
	if !strings.Contains(string(updated), "// User comment") {
		t.Fatalf("expected JSONC comment to be preserved, got:\n%s", string(updated))
	}

	// Second run must be idempotent and report [OK]
	out.Reset()
	if err := FixFontFiles(FixOptions{WTPath: wtPath, Yes: true, In: strings.NewReader(""), Out: &out}); err != nil {
		t.Fatalf("second FixFontFiles failed: %v", err)
	}
	if !strings.Contains(out.String(), "[OK]") {
		t.Fatalf("expected [OK] on idempotent run, got:\n%s", out.String())
	}
}

func TestFixFontConfig_VSCode_UpdateBackupIdempotent(t *testing.T) {
	dir := t.TempDir()
	vscPath := filepath.Join(dir, "settings.json")
	orig := `{
  /* VS Code comment */
  "editor.fontSize": 14,
  "terminal.integrated.fontFamily": "Consolas"
}
`
	if err := os.WriteFile(vscPath, []byte(orig), 0644); err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	err := FixFontFiles(FixOptions{
		VSCodePath: vscPath,
		Yes:        true,
		In:         strings.NewReader(""),
		Out:        &out,
	})
	if err != nil {
		t.Fatalf("FixFontFiles failed: %v", err)
	}

	if _, err := os.Stat(vscPath + ".bayan.bak"); err != nil {
		t.Fatalf("expected backup file: %v", err)
	}
	updated, err := os.ReadFile(vscPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(updated), "Consolas, Courier New") {
		t.Fatalf("expected updated fontFamily, got:\n%s", string(updated))
	}
	if !strings.Contains(string(updated), "/* VS Code comment */") {
		t.Fatalf("expected JSONC comment preserved, got:\n%s", string(updated))
	}

	// Idempotent second run
	out.Reset()
	if err := FixFontFiles(FixOptions{VSCodePath: vscPath, Yes: true, In: strings.NewReader(""), Out: &out}); err != nil {
		t.Fatalf("second run failed: %v", err)
	}
	if !strings.Contains(out.String(), "[OK]") {
		t.Fatalf("expected [OK] on idempotent run, got:\n%s", out.String())
	}
}

func TestFixFontConfig_DeclineConfirmationLeavesUntouched(t *testing.T) {
	dir := t.TempDir()
	vscPath := filepath.Join(dir, "settings.json")
	orig := `{"terminal.integrated.fontFamily": "Consolas"}`
	if err := os.WriteFile(vscPath, []byte(orig), 0644); err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	err := FixFontFiles(FixOptions{
		VSCodePath: vscPath,
		Yes:        false,
		In:         strings.NewReader("n\n"),
		Out:        &out,
	})
	if err != nil {
		t.Fatalf("FixFontFiles failed: %v", err)
	}

	got, _ := os.ReadFile(vscPath)
	if string(got) != orig {
		t.Fatalf("file was modified despite user declining")
	}
	if _, err := os.Stat(vscPath + ".bayan.bak"); err == nil {
		t.Fatalf("backup should not be created when user declines")
	}
}

func TestFindJSONCStringValue_UnterminatedEscapeAndComments(t *testing.T) {
	// Must not panic on unterminated string ending in backslash.
	if _, _, ok := findJSONCStringValue(`{"face": "unterminated\`, `"face"`); ok {
		t.Fatalf("expected ok=false for unterminated string")
	}
	// Must skip // and /* */ comments between key, :, and value.
	src := `{
  "face" /* c1 */ : // c2
  "Cascadia Mono"
}`
	start, end, ok := findJSONCStringValue(src, `"face"`)
	if !ok || src[start:end] != "Cascadia Mono" {
		t.Fatalf("findJSONCStringValue with comments = (%d, %d, %v), want %q", start, end, ok, "Cascadia Mono")
	}
}

func TestFixFontConfig_PreservesExistingBackup(t *testing.T) {
	dir := t.TempDir()
	vscPath := filepath.Join(dir, "settings.json")
	orig := `{"terminal.integrated.fontFamily": "Consolas"}`
	bakOrig := `{"original": "keep-me"}`
	if err := os.WriteFile(vscPath, []byte(orig), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(vscPath+".bayan.bak", []byte(bakOrig), 0644); err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	if err := FixFontFiles(FixOptions{VSCodePath: vscPath, Yes: true, In: strings.NewReader(""), Out: &out}); err != nil {
		t.Fatalf("FixFontFiles failed: %v", err)
	}
	gotBak, err := os.ReadFile(vscPath + ".bayan.bak")
	if err != nil {
		t.Fatal(err)
	}
	if string(gotBak) != bakOrig {
		t.Fatalf("existing backup was overwritten: got %q, want %q", string(gotBak), bakOrig)
	}
}

func TestRun10Point_DECRPMModePrefixAndLocale(t *testing.T) {
	// Unrelated CSI ?2026;1$y must NOT falsely report native BiDi.
	rep := Run10Point("en", "\x1b[?2026;1$y")
	for _, c := range rep.Checks {
		if c.ID == 7 && c.Detail == "auto-yield (native BiDi)" {
			t.Fatalf("DECRPM ?2026;1$y falsely triggered native BiDi")
		}
	}
	// Actual ?2501;1$y must report native BiDi.
	rep2 := Run10Point("en", "\x1b[?2501;1$y")
	found := false
	for _, c := range rep2.Checks {
		if c.ID == 7 && c.Detail == "auto-yield (native BiDi)" {
			found = true
		}
	}
	if !found {
		t.Fatalf("DECRPM ?2501;1$y did not report native BiDi")
	}
}

func TestAnalyzeFont_PartialFormsBReportsMissingFormsB(t *testing.T) {
	cmap := map[rune]bool{
		0x0627: true, // Arabic Alef
		0xFE8E: true, // Alef final (hasAnyFormsB)
		0xFEFB: true, // Lam-Alef (hasLamAlef)
		// Missing 0xFEB3 (Seen medial), so hasFormsB == false
	}
	fi := &FontInfo{
		FamilyName: "PartialArabic",
		HasRune:    func(r rune) bool { return cmap[r] },
	}
	findings := AnalyzeFont(fi)
	found := false
	for _, f := range findings {
		if f.Code == "FONT_MISSING_FORMS_B" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected FONT_MISSING_FORMS_B for incomplete Forms-B coverage, got %+v", findings)
	}
}
