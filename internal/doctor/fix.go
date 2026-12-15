package doctor

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// FixOptions configures opt-in font repair for Windows Terminal and VS Code.
type FixOptions struct {
	WTPath     string
	VSCodePath string
	Yes        bool
	In         io.Reader
	Out        io.Writer
}

// DefaultFixOptions discovers Windows Terminal and VS Code settings.json paths.
func DefaultFixOptions(yes bool) FixOptions {
	opts := FixOptions{
		Yes: yes,
		In:  os.Stdin,
		Out: os.Stdout,
	}
	if local := os.Getenv("LOCALAPPDATA"); local != "" {
		wtCandidates := []string{
			filepath.Join(local, "Packages", "Microsoft.WindowsTerminal_8wekyb3d8bbwe", "LocalState", "settings.json"),
			filepath.Join(local, "Packages", "Microsoft.WindowsTerminalPreview_8wekyb3d8bbwe", "LocalState", "settings.json"),
			filepath.Join(local, "Microsoft", "Windows Terminal", "settings.json"),
		}
		for _, p := range wtCandidates {
			if _, err := os.Stat(p); err == nil {
				opts.WTPath = p
				break
			}
		}
	}
	if appData := os.Getenv("APPDATA"); appData != "" {
		vsc := filepath.Join(appData, "Code", "User", "settings.json")
		if _, err := os.Stat(vsc); err == nil {
			opts.VSCodePath = vsc
		}
	}
	return opts
}

// FixFontFiles inspects and optionally repairs font settings for WT and VS Code.
func FixFontFiles(opts FixOptions) error {
	if opts.Out == nil {
		opts.Out = os.Stdout
	}
	if opts.In == nil {
		opts.In = os.Stdin
	}
	reader := bufio.NewReader(opts.In)

	if opts.WTPath != "" {
		if err := fixTarget(opts.WTPath, "Windows Terminal", `"face"`, `"Cascadia Mono, Courier New"`, opts.Yes, reader, opts.Out); err != nil {
			return err
		}
	}
	if opts.VSCodePath != "" {
		if err := fixTarget(opts.VSCodePath, "VS Code", `"terminal.integrated.fontFamily"`, `"Consolas, Courier New"`, opts.Yes, reader, opts.Out); err != nil {
			return err
		}
	}
	return nil
}

func fixTarget(path, label, jsonKey, fallbackSnippet string, yes bool, reader *bufio.Reader, out io.Writer) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	content := string(raw)

	// Validate JSONC parses cleanly after stripping comments/trailing commas.
	clean := stripJSONC(content)
	var parsed map[string]any
	if err := json.Unmarshal([]byte(clean), &parsed); err != nil {
		fmt.Fprintf(out, "[WARN] %s (%s): could not safely parse JSONC; no changes made.\n", label, path)
		fmt.Fprintf(out, "  Paste manually: %s: %s\n", jsonKey, fallbackSnippet)
		return nil
	}

	// Find `"face"` or `"terminal.integrated.fontFamily"` outside comments with escape awareness.
	valStart, valEnd, ok := findJSONCStringValue(content, jsonKey)
	if !ok {
		fmt.Fprintf(out, "[INFO] %s (%s): %s not set; add manually to preserve comments/structure:\n", label, path, jsonKey)
		fmt.Fprintf(out, "  %s: %s\n", jsonKey, fallbackSnippet)
		return nil
	}

	curFont := content[valStart:valEnd]
	if strings.Contains(strings.ToLower(curFont), "courier new") {
		fmt.Fprintf(out, "[OK] %s (%s): %s already includes Courier New (%q)\n", label, path, jsonKey, curFont)
		return nil
	}

	newFont := "Courier New"
	if strings.TrimSpace(curFont) != "" {
		newFont = curFont + ", Courier New"
	}

	updated := content[:valStart] + newFont + content[valEnd:]
	var verify map[string]any
	if err := json.Unmarshal([]byte(stripJSONC(updated)), &verify); err != nil {
		fmt.Fprintf(out, "[WARN] %s (%s): proposed edit failed JSONC validation; no changes made.\n", label, path)
		fmt.Fprintf(out, "  Paste manually: %s: %s\n", jsonKey, fallbackSnippet)
		return nil
	}

	fmt.Fprintf(out, "[FIX] %s: %s\n", label, path)
	fmt.Fprintf(out, "  Proposed %s: %q -> %q\n", jsonKey, curFont, newFont)

	if !yes {
		fmt.Fprint(out, "  Apply this change? [y/N]: ")
		line, _ := reader.ReadString('\n')
		ans := strings.TrimSpace(strings.ToLower(line))
		if ans != "y" && ans != "yes" {
			fmt.Fprintln(out, "  Skipped (no changes made).")
			return nil
		}
	}

	bakPath := path + ".bayan.bak"
	if _, statErr := os.Stat(bakPath); os.IsNotExist(statErr) {
		if err := os.WriteFile(bakPath, raw, 0644); err != nil {
			return fmt.Errorf("backup %s: %w", bakPath, err)
		}
	} else if statErr != nil {
		return fmt.Errorf("stat backup %s: %w", bakPath, statErr)
	}

	if err := os.WriteFile(path, []byte(updated), 0644); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	fmt.Fprintf(out, "  Updated %s (backup: %s)\n", path, bakPath)
	return nil
}

// findJSONCStringValue locates the inner byte range [start, end) of the string value
// for jsonKey (e.g. `"face"`), skipping // and /* */ comments and handling escaped quotes.
func findJSONCStringValue(s, jsonKey string) (int, int, bool) {
	n := len(s)
	i := 0
	for i < n {
		// Skip line comments
		if i+1 < n && s[i] == '/' && s[i+1] == '/' {
			i += 2
			for i < n && s[i] != '\n' {
				i++
			}
			continue
		}
		// Skip block comments
		if i+1 < n && s[i] == '/' && s[i+1] == '*' {
			i += 2
			for i+1 < n && !(s[i] == '*' && s[i+1] == '/') {
				i++
			}
			i += 2
			continue
		}
		// String literal
		if s[i] == '"' {
			strStart := i
			i++
			for i < n {
				if s[i] == '\\' {
					if i+1 >= n {
						return 0, 0, false
					}
					i += 2
					continue
				}
				if s[i] == '"' {
					i++
					break
				}
				i++
			}
			if i > n {
				return 0, 0, false
			}
			tok := s[strStart:i]
			if tok != jsonKey {
				continue
			}
			// Skip whitespace and comments before ':'
			j := skipJSONCWSAndComments(s, i)
			if j >= n || s[j] != ':' {
				continue
			}
			j = skipJSONCWSAndComments(s, j+1)
			if j >= n || s[j] != '"' {
				continue
			}
			valStart := j + 1
			j++
			for j < n {
				if s[j] == '\\' {
					if j+1 >= n {
						return 0, 0, false
					}
					j += 2
					continue
				}
				if s[j] == '"' {
					return valStart, j, true
				}
				j++
			}
			return 0, 0, false
		}
		i++
	}
	return 0, 0, false
}

func skipJSONCWSAndComments(s string, j int) int {
	n := len(s)
	for j < n {
		switch {
		case s[j] == ' ' || s[j] == '\t' || s[j] == '\r' || s[j] == '\n':
			j++
		case j+1 < n && s[j] == '/' && s[j+1] == '/':
			j += 2
			for j < n && s[j] != '\n' {
				j++
			}
		case j+1 < n && s[j] == '/' && s[j+1] == '*':
			j += 2
			for j+1 < n && !(s[j] == '*' && s[j+1] == '/') {
				j++
			}
			if j+1 < n {
				j += 2
			} else {
				return n
			}
		default:
			return j
		}
	}
	return j
}
