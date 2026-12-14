package doctor

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf16"
)

// buildSyntheticTTF builds a minimal valid SFNT binary with post, name, and cmap (Format 12).
func buildSyntheticTTF(family, version string, fixedPitch uint32, ranges [][2]uint32) []byte {
	// post table (16 bytes minimum)
	post := make([]byte, 32)
	binary.BigEndian.PutUint32(post[0:4], 0x00020000)
	binary.BigEndian.PutUint32(post[12:16], fixedPitch)

	// name table
	encUTF16BE := func(s string) []byte {
		u := utf16.Encode([]rune(s))
		out := make([]byte, len(u)*2)
		for i, c := range u {
			binary.BigEndian.PutUint16(out[i*2:i*2+2], c)
		}
		return out
	}
	famBytes := encUTF16BE(family)
	verBytes := encUTF16BE(version)
	nameHdrSize := 6 + 2*12
	nameTbl := make([]byte, nameHdrSize+len(famBytes)+len(verBytes))
	binary.BigEndian.PutUint16(nameTbl[2:4], 2)
	binary.BigEndian.PutUint16(nameTbl[4:6], uint16(nameHdrSize))
	// record 0: nameID=1 (family)
	binary.BigEndian.PutUint16(nameTbl[6:8], 3)
	binary.BigEndian.PutUint16(nameTbl[8:10], 1)
	binary.BigEndian.PutUint16(nameTbl[12:14], 1)
	binary.BigEndian.PutUint16(nameTbl[14:16], uint16(len(famBytes)))
	binary.BigEndian.PutUint16(nameTbl[16:18], 0)
	// record 1: nameID=5 (version)
	binary.BigEndian.PutUint16(nameTbl[18:20], 3)
	binary.BigEndian.PutUint16(nameTbl[20:22], 1)
	binary.BigEndian.PutUint16(nameTbl[24:26], 5)
	binary.BigEndian.PutUint16(nameTbl[26:28], uint16(len(verBytes)))
	binary.BigEndian.PutUint16(nameTbl[28:30], uint16(len(famBytes)))
	copy(nameTbl[nameHdrSize:], famBytes)
	copy(nameTbl[nameHdrSize+len(famBytes):], verBytes)

	// cmap table with Format 12 subtable at offset 12
	subLen := 16 + len(ranges)*12
	cmap := make([]byte, 12+subLen)
	binary.BigEndian.PutUint16(cmap[2:4], 1)  // numTables
	binary.BigEndian.PutUint16(cmap[4:6], 3)  // platform 3
	binary.BigEndian.PutUint16(cmap[6:8], 10) // encoding 10
	binary.BigEndian.PutUint32(cmap[8:12], 12)
	sub := cmap[12:]
	binary.BigEndian.PutUint16(sub[0:2], 12)
	binary.BigEndian.PutUint32(sub[4:8], uint32(subLen))
	binary.BigEndian.PutUint32(sub[12:16], uint32(len(ranges)))
	for i, r := range ranges {
		g := sub[16+i*12 : 16+(i+1)*12]
		binary.BigEndian.PutUint32(g[0:4], r[0])
		binary.BigEndian.PutUint32(g[4:8], r[1])
		binary.BigEndian.PutUint32(g[8:12], 1)
	}

	type tbl struct {
		tag  string
		data []byte
	}
	tbls := []tbl{{"cmap", cmap}, {"name", nameTbl}, {"post", post}}
	dirSize := 12 + len(tbls)*16
	total := dirSize
	for _, t := range tbls {
		total += len(t.data)
	}
	sfnt := make([]byte, total)
	binary.BigEndian.PutUint32(sfnt[0:4], 0x00010000)
	binary.BigEndian.PutUint16(sfnt[4:6], uint16(len(tbls)))

	cur := dirSize
	for i, t := range tbls {
		rec := sfnt[12+i*16 : 12+(i+1)*16]
		copy(rec[0:4], t.tag)
		binary.BigEndian.PutUint32(rec[8:12], uint32(cur))
		binary.BigEndian.PutUint32(rec[12:16], uint32(len(t.data)))
		copy(sfnt[cur:], t.data)
		cur += len(t.data)
	}
	return sfnt
}

func hasCode(findings []Finding, code string) bool {
	for _, f := range findings {
		if f.Code == code {
			return true
		}
	}
	return false
}

func TestFontDiagnostics(t *testing.T) {
	t.Run("proportional_font_error", func(t *testing.T) {
		ttf := buildSyntheticTTF("Vazirmatn", "Version 33.0", 0, [][2]uint32{{0x0600, 0x06FF}, {0xFE70, 0xFEFF}})
		fi, err := ParseFont(ttf)
		if err != nil {
			t.Fatal(err)
		}
		if !hasCode(AnalyzeFont(fi), "FONT_NOT_MONOSPACE") {
			t.Fatalf("expected FONT_NOT_MONOSPACE")
		}
	})

	t.Run("cascadia_mono_missing_forms_b", func(t *testing.T) {
		ttf := buildSyntheticTTF("Cascadia Mono", "Version 2407.24", 1, [][2]uint32{{0x0020, 0x007E}, {0x0600, 0x06FF}})
		fi, err := ParseFont(ttf)
		if err != nil {
			t.Fatal(err)
		}
		if !hasCode(AnalyzeFont(fi), "FONT_MISSING_FORMS_B") {
			t.Fatalf("expected FONT_MISSING_FORMS_B for Cascadia Mono")
		}
	})

	t.Run("vazir_code_missing_lam_alef", func(t *testing.T) {
		ttf := buildSyntheticTTF("Vazir Code", "Version 1.1.2", 1, [][2]uint32{{0x0600, 0x06FF}, {0xFE70, 0xFEF4}})
		fi, err := ParseFont(ttf)
		if err != nil {
			t.Fatal(err)
		}
		if !hasCode(AnalyzeFont(fi), "FONT_MISSING_LAM_ALEF") {
			t.Fatalf("expected FONT_MISSING_LAM_ALEF for Vazir Code")
		}
	})

	t.Run("nerd_font_v2_collision_error", func(t *testing.T) {
		ttf := buildSyntheticTTF("Hack Nerd Font", "Version 2.3.3", 1, [][2]uint32{{0x0020, 0x007E}, {0xFB50, 0xFDFF}})
		fi, err := ParseFont(ttf)
		if err != nil {
			t.Fatal(err)
		}
		if !hasCode(AnalyzeFont(fi), "FONT_NERD_V2_COLLISION") {
			t.Fatalf("expected FONT_NERD_V2_COLLISION for Nerd Font v2.3.3")
		}
	})

	t.Run("consolas_no_arabic_cmap", func(t *testing.T) {
		ttf := buildSyntheticTTF("Consolas", "Version 7.0", 1, [][2]uint32{{0x0020, 0x007E}})
		fi, err := ParseFont(ttf)
		if err != nil {
			t.Fatal(err)
		}
		if !hasCode(AnalyzeFont(fi), "FONT_NO_ARABIC_CMAP") {
			t.Fatalf("expected FONT_NO_ARABIC_CMAP")
		}
	})

	t.Run("dejavu_sans_mono_clean", func(t *testing.T) {
		ttf := buildSyntheticTTF("DejaVu Sans Mono", "Version 2.37", 1, [][2]uint32{{0x0020, 0x007E}, {0x0600, 0x06FF}, {0xFE70, 0xFEFF}})
		fi, err := ParseFont(ttf)
		if err != nil {
			t.Fatal(err)
		}
		if f := AnalyzeFont(fi); len(f) != 0 {
			t.Fatalf("expected 0 issues for DejaVu Sans Mono, got %+v", f)
		}
	})
}

func TestWTSettingsCheckAndDoctorOutput(t *testing.T) {
	jsonc := `{
		// Windows Terminal config
		"defaultProfile": "{123}",
		"compatibility": { "textMeasurement": "vintage", },
		"profiles": {
			"defaults": { "font": { "face": "DejaVu Sans Mono" } },
			"list": [ { "guid": "{123}", "font": { "face": "Cascadia Mono" } } ],
		}
	}`
	cfg, err := ParseWTSettings([]byte(jsonc))
	if err != nil {
		t.Fatalf("ParseWTSettings failed: %v", err)
	}
	face, findings := CheckWTSettings(cfg)
	if face != "Cascadia Mono" {
		t.Fatalf("expected Cascadia Mono, got %q", face)
	}
	if !hasCode(findings, "WT_TEXT_MEASUREMENT_CHECK") {
		t.Fatalf("expected WT_TEXT_MEASUREMENT_CHECK warning")
	}

	var out bytes.Buffer
	_ = Run(&out)
	if !bytes.Contains(out.Bytes(), []byte("[A] Raw logical")) || !bytes.Contains(out.Bytes(), []byte("[B] Bayan visual")) {
		t.Fatalf("expected calibration lines [A]/[B] in doctor output, got:\n%s", out.String())
	}
}

func TestCommaSeparatedFallbackAndWTPaths(t *testing.T) {
	t.Run("comma_separated_fallback_union_ok", func(t *testing.T) {
		faces := parseFontFaces(`"Cascadia Mono", 'Courier New'`)
		if len(faces) != 2 || faces[0] != "Cascadia Mono" || faces[1] != "Courier New" {
			t.Fatalf("unexpected parsed faces: %#v", faces)
		}

		cascadiaTTF := buildSyntheticTTF("Cascadia Mono", "Version 2407.24", 1, [][2]uint32{{0x0020, 0x007E}, {0x0600, 0x06FF}})
		courierTTF := buildSyntheticTTF("Courier New", "Version 6.92", 1, [][2]uint32{{0x0020, 0x007E}, {0x0600, 0x06FF}, {0xFE70, 0xFEFF}})

		loader := func(name string) (*FontInfo, string, error) {
			switch name {
			case "Cascadia Mono":
				fi, err := ParseFont(cascadiaTTF)
				return fi, "CascadiaMono.ttf", err
			case "Courier New":
				fi, err := ParseFont(courierTTF)
				return fi, "cour.ttf", err
			default:
				return nil, "", nil
			}
		}

		singleFindings := inspectFontFaces("Cascadia Mono", loader)
		if !hasCode(singleFindings, "FONT_MISSING_FORMS_B") {
			t.Fatalf("expected FONT_MISSING_FORMS_B for Cascadia Mono alone, got %+v", singleFindings)
		}
		if !needsWTFontFix("Cascadia Mono", singleFindings) {
			t.Fatalf("expected needsWTFontFix=true for Cascadia Mono alone")
		}

		fallbackFindings := inspectFontFaces("Cascadia Mono, Courier New", loader)
		if !hasCode(fallbackFindings, "FONT_OK") || hasCode(fallbackFindings, "FONT_MISSING_FORMS_B") {
			t.Fatalf("expected FONT_OK for Cascadia Mono + Courier New fallback, got %+v", fallbackFindings)
		}
		if needsWTFontFix("Cascadia Mono, Courier New", fallbackFindings) {
			t.Fatalf("expected needsWTFontFix=false when fallback supplies Forms-B")
		}
	})

	t.Run("all_three_wt_settings_paths_and_vscode_hint", func(t *testing.T) {
		tmp := t.TempDir()
		t.Setenv("LOCALAPPDATA", tmp)
		t.Setenv("TERM_PROGRAM", "vscode")

		candidates := wtSettingsCandidates(tmp)
		if len(candidates) != 3 {
			t.Fatalf("expected 3 WT candidate paths, got %d", len(candidates))
		}
		expectedSuffixes := []string{
			filepath.Join("Packages", "Microsoft.WindowsTerminal_8wekyb3d8bbwe", "LocalState", "settings.json"),
			filepath.Join("Packages", "Microsoft.WindowsTerminalPreview_8wekyb3d8bbwe", "LocalState", "settings.json"),
			filepath.Join("Microsoft", "Windows Terminal", "settings.json"),
		}
		for i, suffix := range expectedSuffixes {
			if !strings.HasSuffix(candidates[i], suffix) {
				t.Fatalf("candidate[%d] = %q, want suffix %q", i, candidates[i], suffix)
			}
			if err := os.MkdirAll(filepath.Dir(candidates[i]), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(candidates[i], []byte(`{"profiles":{"defaults":{"font":{"face":"Cascadia Mono"}}}}`), 0o644); err != nil {
				t.Fatal(err)
			}
		}

		found := findWTSettingsPaths()
		if len(found) != 3 {
			t.Fatalf("expected all 3 WT settings.json paths to be found, got %d: %v", len(found), found)
		}

		var out bytes.Buffer
		_ = Run(&out)
		got := out.String()
		for _, c := range candidates {
			if !strings.Contains(got, c) {
				t.Fatalf("expected doctor output to include %q, got:\n%s", c, got)
			}
		}
		if !strings.Contains(got, `"font": { "face": "Cascadia Mono, Courier New" }`) {
			t.Fatalf("expected zero-download WT snippet in doctor output, got:\n%s", got)
		}
		if !strings.Contains(got, `"terminal.integrated.fontFamily": "'Cascadia Mono', 'Courier New', monospace"`) {
			t.Fatalf("expected VS Code font hint in doctor output, got:\n%s", got)
		}
	})
}
