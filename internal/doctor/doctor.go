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
	if settingsPath := findWTSettingsPath(); settingsPath != "" {
		const maxSettingsBytes = 2 * 1024 * 1024
		if info, err := os.Stat(settingsPath); err == nil && info.Size() <= maxSettingsBytes {
			if raw, err := os.ReadFile(settingsPath); err == nil {
				if cfg, err := ParseWTSettings(raw); err == nil {
					face, wtFindings := CheckWTSettings(cfg)
					findings = append(findings, wtFindings...)
					findings = append(findings, Finding{
						Code:     "WT_FONT_FACE",
						Severity: SeverityInfo,
						Message:  fmt.Sprintf("Active Windows Terminal font: %q (from %s)", face, settingsPath),
					})
					if fontPath := findFontFile(face); fontPath != "" {
						const maxFontBytes = 64 * 1024 * 1024
						if fiStat, statErr := os.Stat(fontPath); statErr == nil && fiStat.Size() <= maxFontBytes {
							if fData, err := os.ReadFile(fontPath); err == nil {
								if fi, err := ParseFont(fData); err == nil {
									fFindings := AnalyzeFont(fi)
									if len(fFindings) == 0 {
										findings = append(findings, Finding{
											Code:     "FONT_OK",
											Severity: SeverityOK,
											Message:  fmt.Sprintf("Font %q (%s) supports monospace Arabic + Presentation Forms-B + Lam-Alef.", face, filepath.Base(fontPath)),
										})
									} else {
										findings = append(findings, fFindings...)
									}
								} else {
									findings = append(findings, Finding{
										Code:     "FONT_UNREADABLE",
										Severity: SeverityWarn,
										Message:  fmt.Sprintf("Could not parse font %q (%s): %v", face, filepath.Base(fontPath), err),
									})
								}
							} else {
								findings = append(findings, Finding{
									Code:     "FONT_UNREADABLE",
									Severity: SeverityWarn,
									Message:  fmt.Sprintf("Could not read font %q (%s): %v", face, fontPath, err),
								})
							}
						} else {
							findings = append(findings, Finding{
								Code:     "FONT_UNREADABLE",
								Severity: SeverityWarn,
								Message:  fmt.Sprintf("Font %q (%s) could not be stat'd or exceeds 64 MiB.", face, fontPath),
							})
						}
					} else {
						findings = append(findings, Finding{
							Code:     "FONT_NOT_FOUND",
							Severity: SeverityWarn,
							Message:  fmt.Sprintf("Font file for %q was not found in Windows Fonts directories (may be an MSIX/Store-packaged font such as WindowsApps Cascadia Mono).", face),
						})
					}
				} else {
					findings = append(findings, Finding{
						Code:     "WT_SETTINGS_PARSE_ERR",
						Severity: SeverityWarn,
						Message:  fmt.Sprintf("Could not parse Windows Terminal settings.json (%s): %v", settingsPath, err),
					})
				}
			}
		}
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

func findWTSettingsPath() string {
	local := os.Getenv("LOCALAPPDATA")
	if local == "" {
		return ""
	}
	candidates := []string{
		filepath.Join(local, "Packages", "Microsoft.WindowsTerminal_8wekyb3d8bbwe", "LocalState", "settings.json"),
		filepath.Join(local, "Packages", "Microsoft.WindowsTerminalPreview_8wekyb3d8bbwe", "LocalState", "settings.json"),
		filepath.Join(local, "Microsoft", "Windows Terminal", "settings.json"),
	}
	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			return c
		}
	}
	return ""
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
			if strings.Contains(base, normTarget) {
				return filepath.Join(dir, e.Name())
			}
		}
	}
	return ""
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
