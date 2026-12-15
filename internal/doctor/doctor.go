package doctor

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/Mido191020/bayan/internal/bidi"
	"github.com/Mido191020/bayan/internal/termcap"
)

// WTSettings represents the subset of Windows Terminal settings.json inspected by bayan doctor.
type WTSettings struct {
	DefaultProfile string `json:"defaultProfile"`
	Compatibility  struct {
		TextMeasurement string `json:"textMeasurement"`
	} `json:"compatibility"`
	Profiles struct {
		Defaults struct {
			Font struct {
				Face string `json:"face"`
			} `json:"font"`
		} `json:"defaults"`
		List []struct {
			GUID string `json:"guid"`
			Name string `json:"name"`
			Font struct {
				Face string `json:"face"`
			} `json:"font"`
		} `json:"list"`
	} `json:"profiles"`
}

// ParseWTSettings parses Windows Terminal settings.json (stripping JSONC // comments and trailing commas).
func ParseWTSettings(raw []byte) (*WTSettings, error) {
	cleaned := stripJSONC(string(raw))
	var cfg WTSettings
	if err := json.Unmarshal([]byte(cleaned), &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

// CheckWTSettings evaluates Windows Terminal settings.json and returns findings plus active font face.
func CheckWTSettings(cfg *WTSettings) (fontFace string, findings []Finding) {
	if cfg == nil {
		return "", nil
	}
	if strings.EqualFold(strings.TrimSpace(cfg.Compatibility.TextMeasurement), "vintage") {
		findings = append(findings, Finding{
			Code:     "WT_TEXT_MEASUREMENT_CHECK",
			Severity: SeverityWarn,
			Message:  `Windows Terminal compatibility.textMeasurement is "vintage"; switch to "grapheme" (default in WT v1.22+) for accurate Harakat/ZWJ cell widths.`,
		})
	}

	fontFace = cfg.Profiles.Defaults.Font.Face
	for _, p := range cfg.Profiles.List {
		if cfg.DefaultProfile != "" && strings.EqualFold(p.GUID, cfg.DefaultProfile) && p.Font.Face != "" {
			fontFace = p.Font.Face
			break
		}
	}
	if fontFace == "" {
		fontFace = "Cascadia Mono" // Windows Terminal default
	}
	return fontFace, findings
}

// Run executes all bayan doctor checks and writes the diagnostic report to w.
func Run(w io.Writer) int {
	var findings []Finding

	// 1. OS / ConPTY / Codepage checks
	findings = append(findings, checkOSRuntime()...)

	// 2. Termcap & Multiplexer check
	res := termcap.Resolve("", false)
	findings = append(findings, Finding{
		Code:     "TERMCAP_MODE",
		Severity: SeverityInfo,
		Message:  fmt.Sprintf("Resolved BiDi mode: mode=%s transform=%v accessible=%v reason=%s", res.Mode, res.Transform, res.Accessible, res.Reason),
	})
	if os.Getenv("TMUX") != "" {
		findings = append(findings, Finding{
			Code:     "TMUX_DETECTED",
			Severity: SeverityWarn,
			Message:  "$TMUX detected: bayan defaults to passthrough to prevent pane bleed. Use --bidi-mode=force only if your outer terminal lacks native BiDi.",
		})
	}

	// 3. Windows Terminal settings.json & Font cmap inspection
	for _, settingsPath := range findWTSettingsPaths() {
		const maxSettingsBytes = 2 * 1024 * 1024
		info, err := os.Stat(settingsPath)
		if err != nil || info.Size() > maxSettingsBytes {
			continue
		}
		raw, err := os.ReadFile(settingsPath)
		if err != nil {
			continue
		}
		cfg, err := ParseWTSettings(raw)
		if err != nil {
			findings = append(findings, Finding{
				Code:     "WT_SETTINGS_PARSE_ERR",
				Severity: SeverityWarn,
				Message:  fmt.Sprintf("Could not parse Windows Terminal settings.json (%s): %v", settingsPath, err),
			})
			continue
		}
		face, wtFindings := CheckWTSettings(cfg)
		findings = append(findings, wtFindings...)
		findings = append(findings, Finding{
			Code:     "WT_FONT_FACE",
			Severity: SeverityInfo,
			Message:  fmt.Sprintf("Active Windows Terminal font: %q (from %s)", face, settingsPath),
		})
		fontFindings := inspectFontFaces(face, loadFontFromDisk)
		findings = append(findings, fontFindings...)
		if needsWTFontFix(face, fontFindings) {
			findings = append(findings, Finding{
				Code:     "WT_FONT_FIX_HINT",
				Severity: SeverityInfo,
				Message:  `Zero-download Windows Terminal fix: "font": { "face": "Cascadia Mono, Courier New" }`,
			})
		}
	}

	if strings.EqualFold(strings.TrimSpace(os.Getenv("TERM_PROGRAM")), "vscode") {
		findings = append(findings, Finding{
			Code:     "VSCODE_FONT_HINT",
			Severity: SeverityInfo,
			Message:  `VS Code integrated terminal fix: "terminal.integrated.fontFamily": "'Cascadia Mono', 'Courier New', monospace"`,
		})
	}

	exitCode := 0
	fmt.Fprintln(w, "bayan doctor — RTL Terminal Diagnostics")
	fmt.Fprintln(w, "========================================")
	for _, f := range findings {
		if f.Severity == SeverityError {
			exitCode = 1
		}
		fmt.Fprintf(w, "[%-5s] %-26s %s\n", f.Severity, f.Code, f.Message)
	}

	// 4. 2-second visual calibration lines [A] vs [B]
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Visual Calibration (if [A] looks right and [B] looks backwards, your terminal already has native BiDi — set BAYAN_BIDI_MODE=off):")
	fmt.Fprintf(w, "  [A] Raw logical : %s\n", "مرحبا لا")
	fmt.Fprintf(w, "  [B] Bayan visual: %s\n", bidi.TransformANSILine("مرحبا لا", 0))
	return exitCode
}

func wtSettingsCandidates(localAppData string) []string {
	if localAppData == "" {
		return nil
	}
	return []string{
		filepath.Join(localAppData, "Packages", "Microsoft.WindowsTerminal_8wekyb3d8bbwe", "LocalState", "settings.json"),
		filepath.Join(localAppData, "Packages", "Microsoft.WindowsTerminalPreview_8wekyb3d8bbwe", "LocalState", "settings.json"),
		filepath.Join(localAppData, "Microsoft", "Windows Terminal", "settings.json"),
	}
}

func findWTSettingsPaths() []string {
	var found []string
	for _, c := range wtSettingsCandidates(os.Getenv("LOCALAPPDATA")) {
		if _, err := os.Stat(c); err == nil {
			found = append(found, c)
		}
	}
	return found
}

func parseFontFaces(face string) []string {
	parts := strings.Split(face, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		trimmed := strings.Trim(strings.TrimSpace(p), `"'`)
		trimmed = strings.TrimSpace(trimmed)
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func loadFontFromDisk(face string) (*FontInfo, string, error) {
	fontPath := findFontFile(face)
	if fontPath == "" {
		return nil, "", nil
	}
	const maxFontBytes = 64 * 1024 * 1024
	fiStat, err := os.Stat(fontPath)
	if err != nil || fiStat.Size() > maxFontBytes {
		return nil, fontPath, fmt.Errorf("could not be stat'd or exceeds 64 MiB")
	}
	fData, err := os.ReadFile(fontPath)
	if err != nil {
		return nil, fontPath, err
	}
	fi, err := ParseFont(fData)
	if err != nil {
		return nil, fontPath, err
	}
	return fi, fontPath, nil
}

func inspectFontFaces(face string, loader func(string) (*FontInfo, string, error)) []Finding {
	faces := parseFontFaces(face)
	if len(faces) == 0 {
		return nil
	}
	var parsed []*FontInfo
	var sources []string
	var loadErrs []Finding
	for _, f := range faces {
		fi, fontPath, err := loader(f)
		if err != nil {
			loadErrs = append(loadErrs, Finding{
				Code:     "FONT_UNREADABLE",
				Severity: SeverityWarn,
				Message:  fmt.Sprintf("Could not read/parse font %q (%s): %v", f, filepath.Base(fontPath), err),
			})
			continue
		}
		if fi == nil {
			continue
		}
		parsed = append(parsed, fi)
		if fontPath != "" {
			sources = append(sources, filepath.Base(fontPath))
		} else if fi.FamilyName != "" {
			sources = append(sources, fi.FamilyName)
		} else {
			sources = append(sources, f)
		}
	}

	if len(parsed) == 0 {
		if len(loadErrs) > 0 {
			return loadErrs
		}
		return []Finding{{
			Code:     "FONT_NOT_FOUND",
			Severity: SeverityWarn,
			Message:  fmt.Sprintf("Font file for %q was not found in Windows Fonts directories (may be an MSIX/Store-packaged font such as WindowsApps Cascadia Mono).", face),
		}}
	}

	if len(parsed) == 1 {
		fFindings := AnalyzeFont(parsed[0])
		if len(fFindings) == 0 {
			return []Finding{{
				Code:     "FONT_OK",
				Severity: SeverityOK,
				Message:  fmt.Sprintf("Font %q (%s) supports monospace Arabic + Presentation Forms-B + Lam-Alef.", face, sources[0]),
			}}
		}
		return fFindings
	}

	// Evaluate the union of glyph coverage across the fallback chain (WT 1.21+).
	var fFindings []Finding
	allFixed := true
	for _, fi := range parsed {
		if !fi.IsFixedPitch {
			allFixed = false
		}
		if strings.Contains(strings.ToLower(fi.FamilyName), "nerd font") {
			if major, ok := parseMajorVersion(fi.Version); ok && major < 3 {
				fFindings = append(fFindings, Finding{
					Code:     "FONT_NERD_V2_COLLISION",
					Severity: SeverityError,
					Message:  fmt.Sprintf("Legacy Nerd Font v%d detected (%q); MDI icons overwrite U+FB50-U+FDFF and corrupt Persian letters. Upgrade to Nerd Fonts v3.0.0+.", major, fi.FamilyName),
				})
			}
		}
	}
	union := &FontInfo{
		FamilyName:   face,
		IsFixedPitch: allFixed,
		HasRune: func(r rune) bool {
			for _, fi := range parsed {
				if fi.HasRune != nil && fi.HasRune(r) {
					return true
				}
			}
			return false
		},
	}
	fFindings = append(fFindings, AnalyzeFont(union)...)
	if len(fFindings) == 0 {
		return []Finding{{
			Code:     "FONT_OK",
			Severity: SeverityOK,
			Message:  fmt.Sprintf("Font %q (%s) supports monospace Arabic + Presentation Forms-B + Lam-Alef.", face, strings.Join(sources, ", ")),
		}}
	}
	return fFindings
}

func needsWTFontFix(face string, fontFindings []Finding) bool {
	for _, f := range fontFindings {
		switch f.Code {
		case "FONT_MISSING_FORMS_B", "FONT_NO_ARABIC_CMAP", "FONT_MISSING_LAM_ALEF":
			return true
		case "FONT_NOT_FOUND":
			if strings.Contains(strings.ToLower(face), "cascadia") && !strings.Contains(face, ",") {
				return true
			}
		}
	}
	return false
}

func findFontFile(face string) string {
	dirs := []string{}
	if winDir := os.Getenv("WINDIR"); winDir != "" {
		dirs = append(dirs, filepath.Join(winDir, "Fonts"))
	}
	if local := os.Getenv("LOCALAPPDATA"); local != "" {
		dirs = append(dirs, filepath.Join(local, "Microsoft", "Windows", "Fonts"))
	}
	normTarget := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(face), " ", ""))
	if normTarget == "" {
		return ""
	}
	// Map common Windows system font display names to their 8.3 filenames.
	aliases := map[string]string{
		"couriernew":    "cour",
		"consolas":      "consola",
		"lucidaconsole": "lucon",
	}
	if alias, ok := aliases[normTarget]; ok {
		normTarget = alias
	}
	var fallback string
	for _, dir := range dirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			ext := strings.ToLower(filepath.Ext(e.Name()))
			if ext != ".ttf" && ext != ".otf" && ext != ".ttc" {
				continue
			}
			base := strings.ToLower(strings.TrimSuffix(e.Name(), ext))
			if base == normTarget {
				return filepath.Join(dir, e.Name())
			}
			if fallback == "" && strings.Contains(base, normTarget) {
				fallback = filepath.Join(dir, e.Name())
			}
		}
	}
	return fallback
}

func stripJSONC(s string) string {
	s = strings.TrimPrefix(s, "\uFEFF")
	var b strings.Builder
	b.Grow(len(s))
	inStr := false
	escaped := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if inStr {
			b.WriteByte(c)
			if escaped {
				escaped = false
			} else if c == '\\' {
				escaped = true
			} else if c == '"' {
				inStr = false
			}
			continue
		}
		if c == '"' {
			inStr = true
			b.WriteByte(c)
			continue
		}
		if c == '/' && i+1 < len(s) && s[i+1] == '/' {
			for i < len(s) && s[i] != '\n' {
				i++
			}
			if i < len(s) {
				b.WriteByte('\n')
			}
			continue
		}
		if c == '/' && i+1 < len(s) && s[i+1] == '*' {
			i += 2
			for i+1 < len(s) && !(s[i] == '*' && s[i+1] == '/') {
				i++
			}
			i++
			continue
		}
		b.WriteByte(c)
	}
	// Strip trailing commas before } or ]
	res := b.String()
	var out strings.Builder
	out.Grow(len(res))
	inStr = false
	escaped = false
	for i := 0; i < len(res); i++ {
		c := res[i]
		if inStr {
			out.WriteByte(c)
			if escaped {
				escaped = false
			} else if c == '\\' {
				escaped = true
			} else if c == '"' {
				inStr = false
			}
			continue
		}
		if c == '"' {
			inStr = true
			out.WriteByte(c)
			continue
		}
		if c == ',' {
			j := i + 1
			for j < len(res) && (res[j] == ' ' || res[j] == '\t' || res[j] == '\r' || res[j] == '\n') {
				j++
			}
			if j < len(res) && (res[j] == '}' || res[j] == ']') {
				continue
			}
		}
		out.WriteByte(c)
	}
	return out.String()
}
