package termcap

import (
	"os"
	"strconv"
	"strings"

	"github.com/Mido191020/bayan/internal/term"
)

// BidiMode represents the user-selected or resolved BiDi operating mode.
type BidiMode string

const (
	ModeAuto  BidiMode = "auto"
	ModeForce BidiMode = "force"
	ModeOff   BidiMode = "off"
)

// Resolution is the passive terminal capability and BiDi mode decision.
type Resolution struct {
	Mode       BidiMode
	Transform  bool
	Accessible bool
	Reason     string
}

// Resolve determines whether bayan should apply BiDi transformation or pass
// raw logical text through, using strictly passive environment inspection
// (zero active DA1/DECRQM terminal probes).
//
// Precedence: CLI flags > BAYAN_BIDI_MODE / BAYAN_ACCESSIBLE > passive auto.
func Resolve(cliMode string, cliAccessible bool) Resolution {
	cliParsed := parseMode(cliMode)
	mode := cliParsed
	if mode == "" {
		mode = parseMode(os.Getenv("BAYAN_BIDI_MODE"))
	}
	if mode == "" {
		mode = ModeAuto
	}

	if cliAccessible {
		return Resolution{
			Mode:       mode,
			Transform:  false,
			Accessible: true,
			Reason:     "accessible",
		}
	}
	if cliParsed == ModeForce {
		return Resolution{Mode: ModeForce, Transform: true, Reason: "cli force"}
	}
	if cliParsed == ModeOff {
		return Resolution{Mode: ModeOff, Transform: false, Reason: "cli off"}
	}
	if term.IsTruthyEnv(os.Getenv("BAYAN_ACCESSIBLE")) {
		return Resolution{
			Mode:       mode,
			Transform:  false,
			Accessible: true,
			Reason:     "accessible",
		}
	}

	switch mode {
	case ModeForce:
		return Resolution{Mode: ModeForce, Transform: true, Reason: "env force"}
	case ModeOff:
		return Resolution{Mode: ModeOff, Transform: false, Reason: "env off"}
	default:
		transform, reason := detectAuto()
		return Resolution{Mode: ModeAuto, Transform: transform, Reason: reason}
	}
}

func parseMode(raw string) BidiMode {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "auto":
		return ModeAuto
	case "force":
		return ModeForce
	case "off":
		return ModeOff
	default:
		return ""
	}
}

func detectAuto() (bool, string) {
	// Native-BiDi / multiplexer passthrough guards must run before outer-terminal
	// env vars (which may be inherited inside tmux/screen).
	if os.Getenv("TMUX") != "" {
		return false, "tmux"
	}
	if os.Getenv("STY") != "" {
		return false, "screen"
	}

	// Explicit outer terminals take precedence over inherited VTE/Konsole vars.
	if os.Getenv("WT_SESSION") != "" {
		return true, "windows-terminal"
	}
	if os.Getenv("KITTY_WINDOW_ID") != "" {
		return true, "kitty"
	}
	if os.Getenv("GHOSTTY_RESOURCES_DIR") != "" {
		return true, "ghostty"
	}
	if os.Getenv("ALACRITTY_WINDOW_ID") != "" || os.Getenv("ALACRITTY_SOCKET") != "" {
		return true, "alacritty"
	}
	if os.Getenv("WEZTERM_PANE") != "" || os.Getenv("WEZTERM_EXECUTABLE") != "" {
		return true, "wezterm"
	}
	termProg := strings.ToLower(strings.TrimSpace(os.Getenv("TERM_PROGRAM")))
	if termProg == "mintty" {
		return false, "mintty-native-bidi"
	}
	switch termProg {
	case "vscode", "wezterm", "iterm.app", "iterm2", "ghostty", "alacritty", "kitty":
		return true, termProg
	}

	// Native-BiDi / terminal passthrough guards.
	if vte := strings.TrimSpace(os.Getenv("VTE_VERSION")); vte != "" {
		if n, err := strconv.Atoi(vte); err == nil && n >= 5800 {
			return false, "vte>=5800"
		}
	}
	if os.Getenv("KONSOLE_VERSION") != "" {
		return false, "konsole"
	}

	// Default (e.g. inbox Windows conhost): transform enabled.
	return true, "default"
}
