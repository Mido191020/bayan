package tui

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Mido191020/bayan/internal/agy"
	"github.com/Mido191020/bayan/internal/bidi"
	"github.com/Mido191020/bayan/internal/sanitize"
	"github.com/Mido191020/bayan/internal/term"
)

type renderedTurn struct {
	turn      agy.TurnMessage
	startLine int
	endLine   int
}

// Run starts the flicker-free alternate-screen split-pane TUI inside PowerShell / Windows Terminal.
func Run(ctx context.Context, agyDir, initialConvID string, initialRaw bool) error {
	rd, err := term.OpenReader()
	if err != nil {
		return err
	}
	defer rd.Close()

	// Enter alternate screen buffer and hide cursor; always restore on exit.
	fmt.Print("\x1b[?1049h\x1b[?25l")
	defer fmt.Print("\x1b[?25h\x1b[?1049l")

	cols, rows := term.TerminalSize()
	sessions, activeID, _ := agy.DiscoverSessions(agyDir, 50)

	currentID := initialConvID
	if currentID == "" {
		currentID = activeID
	}

	autoFollow := initialConvID == ""
	rawMode := initialRaw
	pickerOpen := false
	pickerIdx := 0

	var conv *agy.ConversationView
	if currentID != "" {
		conv, _ = agy.LoadConversation(agyDir, currentID)
	}

	selectedTurn := -1
	if conv != nil && len(conv.Turns) > 0 {
		selectedTurn = len(conv.Turns) - 1
	}

	followBottom := true
	scrollOffset := 0

	var lines []string
	var turnBounds []renderedTurn
	var lastHistorySig, lastTranscriptSig string

	var statusMsg string
	var statusUntil time.Time
	setStatus := func(msg string) {
		statusMsg = msg
		statusUntil = time.Now().Add(3 * time.Second)
	}

	rebuildLayout := func() {
		if conv == nil || len(conv.Turns) == 0 {
			lines = []string{"", "  No turns yet in this AGY conversation."}
			turnBounds = nil
			selectedTurn = -1
			return
		}
		if selectedTurn < 0 || selectedTurn >= len(conv.Turns) {
			selectedTurn = len(conv.Turns) - 1
		}

		renderW := cols - 2
		if renderW < 24 {
			renderW = 24
		}
		opts := bidi.Options{
			Width:       renderW,
			Color:       true,
			RightAlign:  true,
			DisableBiDi: rawMode,
		}

		var all []string
		bounds := make([]renderedTurn, len(conv.Turns))

		for i, t := range conv.Turns {
			start := len(all)
			isSel := i == selectedTurn
			all = append(all, formatTurnHeader(t, i+1, len(conv.Turns), isSel, cols))

			if t.RawContent != "" {
				rendered := bidi.RenderTerminalMarkdown(t.RawContent, opts)
				for _, ln := range strings.Split(rendered, "\n") {
					all = append(all, " "+ln)
				}
			}

			if len(t.ToolCalls) > 0 {
				var names []string
				for _, tc := range t.ToolCalls {
					names = append(names, sanitize.ForClipboard(tc.Name, false))
				}
				all = append(all, fmt.Sprintf(" \x1b[38;5;242m⚙ Tools: %s\x1b[0m", strings.Join(names, ", ")))
			}
			all = append(all, "")
			bounds[i] = renderedTurn{
				turn:      t,
				startLine: start,
				endLine:   len(all) - 1,
			}
		}

		lines = all
		turnBounds = bounds

		viewH := max(1, rows-3)
		maxScroll := max(0, len(lines)-viewH)
		if followBottom {
			scrollOffset = maxScroll
		} else if scrollOffset > maxScroll {
			scrollOffset = maxScroll
		}
	}

	refreshDiskSignatures := func() (changed bool) {
		hSig := fileSig(filepath.Join(agyDir, "history.jsonl"))
		tSig := ""
		if currentID != "" {
			if p, _, ok := agy.ResolveTranscriptPath(agyDir, currentID); ok {
				tSig = fileSig(p)
			}
		}
		if hSig != lastHistorySig || tSig != lastTranscriptSig {
			lastHistorySig = hSig
			lastTranscriptSig = tSig
			return true
		}
		return false
	}

	reloadData := func() {
		sessions, activeID, _ = agy.DiscoverSessions(agyDir, 50)
		if autoFollow && activeID != "" && activeID != currentID {
			currentID = activeID
			followBottom = true
		}
		if currentID == "" && len(sessions) > 0 {
			currentID = sessions[0].ID
		}
		if currentID != "" {
			if loaded, err := agy.LoadConversation(agyDir, currentID); err == nil {
				prevCount := 0
				if conv != nil {
					prevCount = len(conv.Turns)
				}
				conv = loaded
				if len(conv.Turns) > prevCount && followBottom {
					selectedTurn = len(conv.Turns) - 1
				}
			}
		}
		rebuildLayout()
	}

	ensureTurnVisible := func() {
		if selectedTurn < 0 || selectedTurn >= len(turnBounds) {
			return
		}
		viewH := max(1, rows-3)
		b := turnBounds[selectedTurn]
		if b.startLine < scrollOffset {
			scrollOffset = b.startLine
		} else if b.startLine >= scrollOffset+viewH {
			scrollOffset = max(0, b.startLine-2)
		}
		followBottom = scrollOffset >= max(0, len(lines)-viewH)
	}

	refreshDiskSignatures()
	rebuildLayout()

	draw := func() {
		var buf strings.Builder
		buf.WriteString("\x1b[H")

		// 1. Top Status Bar
		wsLabel := "no-session"
		for _, s := range sessions {
			if s.ID == currentID {
				if s.WorkspaceName != "" {
					wsLabel = s.WorkspaceName
				} else {
					wsLabel = s.ID
				}
				break
			}
		}
		modeLabel := "BiDi"
		if rawMode {
			modeLabel = "RAW"
		}
		liveLabel := "Paused"
		if autoFollow {
			liveLabel = "● Live"
		}
		turnLabel := "0/0"
		if len(turnBounds) > 0 && selectedTurn >= 0 {
			turnLabel = fmt.Sprintf("%d/%d", selectedTurn+1, len(turnBounds))
		}
		header := fmt.Sprintf(" %s · bayan  |  %s  |  Turn %s  |  %s  |  %s ", bidi.ShapeArabicVisual("بيان"), sanitize.ForClipboard(wsLabel, false), turnLabel, modeLabel, liveLabel)
		buf.WriteString("\x1b[48;5;24;97;1m")
		buf.WriteString(padOrClipASCII(header, cols))
		buf.WriteString("\x1b[0m\x1b[K\n")

		// 2. Main Viewport
		viewH := max(1, rows-3)
		if pickerOpen {
			buf.WriteString("\x1b[1;38;5;117m Select AGY Session (↑/↓ move, Enter select, Esc close):\x1b[0m\x1b[K\n")
			maxRows := viewH - 1
			startIdx := 0
			if pickerIdx >= maxRows {
				startIdx = pickerIdx - maxRows + 1
			}
			for r := 0; r < maxRows; r++ {
				idx := startIdx + r
				if idx < len(sessions) {
					s := sessions[idx]
					prefix := "   "
					if idx == pickerIdx {
						prefix = " ▶ "
						buf.WriteString("\x1b[48;5;237;97m")
					}
					line := fmt.Sprintf("%s[%s] %s (%s)", prefix, sanitize.ForClipboard(s.WorkspaceName, false), bidi.TransformANSILine(sanitize.ForClipboard(s.Preview, false), 0), s.UpdatedLabel)
					buf.WriteString(padOrClipRunes(line, cols))
					buf.WriteString("\x1b[0m\x1b[K\n")
				} else {
					buf.WriteString("\x1b[K\n")
				}
			}
		} else {
			for r := 0; r < viewH; r++ {
				li := scrollOffset + r
				if li >= 0 && li < len(lines) {
					buf.WriteString(lines[li])
				}
				buf.WriteString("\x1b[K\n")
			}
		}

		// 3. Feedback / Status Line
		if statusMsg != "" && time.Now().Before(statusUntil) {
			buf.WriteString("\x1b[38;5;84;1m ")
			buf.WriteString(padOrClipRunes(sanitize.ForClipboard(statusMsg, false), max(1, cols-1)))
			buf.WriteString("\x1b[0m\x1b[K\n")
		} else {
			buf.WriteString("\x1b[38;5;244m AGY Dir: ")
			buf.WriteString(padOrClipRunes(sanitize.ForClipboard(agyDir, false), max(1, cols-22)))
			buf.WriteString(" (read-only)\x1b[0m\x1b[K\n")
		}

		// 4. Keybinding Footer
		help := " ↑/↓ Scroll  [/] Turn  c Copy MD  1-9 Copy Code  r Raw/BiDi  s Sessions  f Live  q Quit"
		buf.WriteString("\x1b[48;5;235;38;5;252m")
		buf.WriteString(padOrClipASCII(help, cols))
		buf.WriteString("\x1b[0m\x1b[K")

		_, _ = os.Stdout.WriteString(buf.String())
	}

	draw()

	lastPoll := time.Now()
	for {
		select {
		case <-ctx.Done():
			return nil
		default:
		}

		if ev, ok := rd.PollEvent(80); ok {
			viewH := max(1, rows-3)
			maxScroll := max(0, len(lines)-viewH)

			if pickerOpen {
				switch ev.Action {
				case term.KeyEscape, term.KeyQuit:
					pickerOpen = false
				case term.KeyUp:
					if pickerIdx > 0 {
						pickerIdx--
					}
				case term.KeyDown:
					if pickerIdx+1 < len(sessions) {
						pickerIdx++
					}
				case term.KeyEnter:
					if pickerIdx >= 0 && pickerIdx < len(sessions) {
						currentID = sessions[pickerIdx].ID
						autoFollow = currentID == activeID
						pickerOpen = false
						followBottom = true
						reloadData()
						setStatus("Switched to session " + currentID)
					}
				case term.KeyChar:
					if ev.Rune == 'k' && pickerIdx > 0 {
						pickerIdx--
					} else if ev.Rune == 'j' && pickerIdx+1 < len(sessions) {
						pickerIdx++
					} else if ev.Rune == 'q' || ev.Rune == 's' {
						pickerOpen = false
					}
				case term.KeyResize:
					if ev.Cols > 0 && ev.Rows > 0 {
						cols, rows = ev.Cols, ev.Rows
						rebuildLayout()
					}
				}
				draw()
				continue
			}

			switch ev.Action {
			case term.KeyQuit:
				return nil
			case term.KeyEscape:
				return nil
			case term.KeyResize:
				if ev.Cols > 0 && ev.Rows > 0 {
					cols, rows = ev.Cols, ev.Rows
					rebuildLayout()
				}
			case term.KeyUp:
				scrollOffset = max(0, scrollOffset-2)
				followBottom = false
			case term.KeyDown:
				scrollOffset = min(maxScroll, scrollOffset+2)
				followBottom = scrollOffset >= maxScroll
			case term.KeyPageUp:
				scrollOffset = max(0, scrollOffset-max(4, viewH/2))
				followBottom = false
			case term.KeyPageDown:
				scrollOffset = min(maxScroll, scrollOffset+max(4, viewH/2))
				followBottom = scrollOffset >= maxScroll
			case term.KeyHome:
				scrollOffset = 0
				followBottom = false
			case term.KeyEnd:
				scrollOffset = maxScroll
				followBottom = true
			case term.KeyChar:
				switch ev.Rune {
				case 'q', 'Q':
					return nil
				case 'k':
					scrollOffset = max(0, scrollOffset-2)
					followBottom = false
				case 'j':
					scrollOffset = min(maxScroll, scrollOffset+2)
					followBottom = scrollOffset >= maxScroll
				case '[':
					if selectedTurn > 0 {
						selectedTurn--
						rebuildLayout()
						ensureTurnVisible()
					}
				case ']':
					if selectedTurn+1 < len(turnBounds) {
						selectedTurn++
						rebuildLayout()
						ensureTurnVisible()
					}
				case 'r', 'R':
					rawMode = !rawMode
					rebuildLayout()
					if rawMode {
						setStatus("Switched to RAW logical text (BiDi disabled)")
					} else {
						setStatus("Switched to Arabic BiDi + Shaping mode")
					}
				case 'f', 'F':
					autoFollow = !autoFollow
					if autoFollow {
						followBottom = true
						reloadData()
						setStatus("Live Auto-Follow enabled")
					} else {
						setStatus("Live Auto-Follow paused")
					}
				case 's', 'S':
					sessions, activeID, _ = agy.DiscoverSessions(agyDir, 50)
					pickerIdx = 0
					for i, s := range sessions {
						if s.ID == currentID {
							pickerIdx = i
							break
						}
					}
					pickerOpen = true
				case 'c', 'C':
					if selectedTurn >= 0 && selectedTurn < len(turnBounds) {
						raw := turnBounds[selectedTurn].turn.RawContent
						if raw == "" {
							setStatus("Selected turn has no text to copy")
						} else if err := term.CopyToClipboard(raw); err != nil {
							setStatus("Clipboard error: " + err.Error())
						} else {
							setStatus(fmt.Sprintf("✓ Copied untouched logical Markdown of Turn #%d!", selectedTurn+1))
						}
					}
				default:
					if ev.Rune >= '1' && ev.Rune <= '9' {
						idx := int(ev.Rune - '1')
						copyCodeBlockFromSelection(turnBounds, selectedTurn, idx, setStatus)
					}
				}
			}
			draw()
		}

		if time.Since(lastPoll) >= 250*time.Millisecond {
			lastPoll = time.Now()
			if refreshDiskSignatures() {
				reloadData()
				if len(sessions) == 0 {
					pickerIdx = 0
				} else if pickerIdx >= len(sessions) {
					pickerIdx = len(sessions) - 1
				}
				draw()
			} else if statusMsg != "" && time.Now().After(statusUntil) {
				statusMsg = ""
				draw()
			}
		}
	}
}

func copyCodeBlockFromSelection(bounds []renderedTurn, selectedTurn, blockIdx int, setStatus func(string)) {
	if selectedTurn >= 0 && selectedTurn < len(bounds) {
		blocks := bounds[selectedTurn].turn.CodeBlocks
		if blockIdx < len(blocks) {
			if err := term.CopyToClipboard(blocks[blockIdx].Code); err != nil {
				setStatus("Clipboard error: " + err.Error())
			} else {
				setStatus(fmt.Sprintf("✓ Copied code block #%d (%s) to Windows Clipboard!", blockIdx+1, blocks[blockIdx].Lang))
			}
			return
		}
	}
	// Fallback: search backwards for the nearest turn with that code block index.
	for i := len(bounds) - 1; i >= 0; i-- {
		if blockIdx < len(bounds[i].turn.CodeBlocks) {
			cb := bounds[i].turn.CodeBlocks[blockIdx]
			if err := term.CopyToClipboard(cb.Code); err != nil {
				setStatus("Clipboard error: " + err.Error())
			} else {
				setStatus(fmt.Sprintf("✓ Copied code block #%d (%s) from Turn #%d!", blockIdx+1, cb.Lang, i+1))
			}
			return
		}
	}
	setStatus(fmt.Sprintf("No code block #%d in selected or recent turns", blockIdx+1))
}

func formatTurnHeader(t agy.TurnMessage, num, total int, selected bool, cols int) string {
	role := "AGY"
	color := "\x1b[38;5;78;1m"
	if t.Role == "user" {
		role = "YOU"
		color = "\x1b[38;5;75;1m"
	}
	selMark := " "
	if selected {
		selMark = "▶"
	}
	label := fmt.Sprintf(" %s [%d/%d] %s", selMark, num, total, role)
	if t.Model != "" {
		label += " (" + sanitize.ForClipboard(t.Model, false) + ")"
	}
	if len(t.CodeBlocks) > 0 {
		label += fmt.Sprintf(" [%d code]", len(t.CodeBlocks))
	}
	label += " "

	dashCount := max(4, cols-bidi.VisibleWidth(label)-2)
	ruleColor := "\x1b[38;5;238m"
	if selected {
		ruleColor = "\x1b[38;5;75m"
	}
	return color + label + "\x1b[0m" + ruleColor + strings.Repeat("─", dashCount) + "\x1b[0m"
}

func fileSig(path string) string {
	info, err := os.Stat(path)
	if err != nil {
		return ""
	}
	return fmt.Sprintf("%d:%d", info.Size(), info.ModTime().UnixNano())
}

func padOrClipASCII(s string, width int) string {
	return padOrClipRunes(s, width)
}

func padOrClipRunes(s string, width int) string {
	if width <= 0 {
		return ""
	}
	var b strings.Builder
	b.Grow(len(s))
	curW := 0
	for i := 0; i < len(s); {
		if s[i] == 0x1B && i+1 < len(s) && s[i+1] == '[' {
			j := i + 2
			for j < len(s) && !(s[j] >= 0x40 && s[j] <= 0x7E) {
				j++
			}
			if j < len(s) {
				j++
			}
			b.WriteString(s[i:j])
			i = j
			continue
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		if size <= 0 {
			size = 1
		}
		rw := bidi.VisibleWidth(string(r))
		if curW+rw > width {
			break
		}
		b.WriteRune(r)
		curW += rw
		i += size
	}
	if curW < width {
		b.WriteString(strings.Repeat(" ", width-curW))
	}
	return b.String()
}
