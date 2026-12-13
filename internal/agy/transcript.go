package agy

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/Mido191020/bayan/internal/bidi"
)

const (
	scannerInitBufSize = 128 * 1024
	scannerMaxBufSize  = 32 * 1024 * 1024 // 32 MB per JSONL line
	maxToolOutputRunes = 3000
)

var (
	reUserRequestTag   = regexp.MustCompile(`(?s)<USER_REQUEST>\r?\n?(.*?)\r?\n?</USER_REQUEST>`)
	reMetaBlock        = regexp.MustCompile(`(?s)<ADDITIONAL_METADATA>.*?</ADDITIONAL_METADATA>`)
	reSettingsBlock    = regexp.MustCompile(`(?s)<USER_SETTINGS_CHANGE>.*?</USER_SETTINGS_CHANGE>`)
	reSystemNoticeTags = regexp.MustCompile(`(?s)<SYSTEM_MESSAGE>.*?</SYSTEM_MESSAGE>`)
)

type rawTranscriptStep struct {
	StepIndex       int           `json:"step_index"`
	Source          string        `json:"source"`
	Type            string        `json:"type"`
	Status          string        `json:"status"`
	CreatedAt       string        `json:"created_at"`
	Model           string        `json:"model"`
	Content         string        `json:"content"`
	Thinking        string        `json:"thinking"`
	Error           string        `json:"error"`
	TruncatedFields []string      `json:"truncated_fields"`
	ToolCalls       []rawToolCall `json:"tool_calls"`
}

type rawToolCall struct {
	Name string         `json:"name"`
	Args map[string]any `json:"args"`
}

// LoadConversation parses an AGY transcript_full.jsonl (or fallback transcript.jsonl)
// read-only, returning logical Markdown turns and extracted code blocks.
func LoadConversation(agyDir, conversationID string) (*ConversationView, error) {
	if !IsValidConversationID(conversationID) {
		return nil, fmt.Errorf("invalid conversation id: %q", conversationID)
	}

	tPath, isFull, ok := ResolveTranscriptPath(agyDir, conversationID)
	if !ok {
		return nil, os.ErrNotExist
	}

	info, err := os.Stat(tPath)
	if err != nil {
		return nil, err
	}

	f, err := os.Open(tPath)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	view := &ConversationView{
		ID:          conversationID,
		SourceFile:  tPath,
		UsedFullLog: isFull,
		UpdatedAt:   info.ModTime(),
		Turns:       make([]TurnMessage, 0, 32),
	}

	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, scannerInitBufSize), scannerMaxBufSize)

	var nonEmptyLines []string
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" {
			nonEmptyLines = append(nonEmptyLines, line)
		}
	}
	if err := scanner.Err(); err != nil && !errors.Is(err, os.ErrClosed) {
		return nil, fmt.Errorf("scan transcript %s: %w", tPath, err)
	}

	view.TotalRawSteps = len(nonEmptyLines)

	for idx, line := range nonEmptyLines {
		var step rawTranscriptStep
		if err := json.Unmarshal([]byte(line), &step); err != nil {
			// Safely tolerate an incomplete trailing line while agy.exe is mid-write.
			if idx == len(nonEmptyLines)-1 {
				view.SkippedPartial = true
				break
			}
			continue
		}

		switch {
		case step.Source == "USER_EXPLICIT" || step.Type == "USER_INPUT":
			clean := ExtractUserPrompt(step.Content)
			if clean == "" {
				continue
			}
			view.Turns = append(view.Turns, TurnMessage{
				StepIndex:   step.StepIndex,
				Role:        "user",
				Type:        step.Type,
				Status:      step.Status,
				CreatedAt:   step.CreatedAt,
				RawContent:  clean,
				Direction:   bidi.ClassifyDirection(clean),
				CodeBlocks:  ExtractCodeBlocks(clean),
				IsTruncated: len(step.TruncatedFields) > 0,
			})

		case step.Source == "MODEL" && step.Type == "GENERIC":
			// Attach tool output preview onto the preceding assistant turn when available.
			if len(view.Turns) > 0 && view.Turns[len(view.Turns)-1].Role == "assistant" {
				preview, truncated := truncateRunes(step.Content, maxToolOutputRunes)
				last := &view.Turns[len(view.Turns)-1]
				last.ToolOutputs = append(last.ToolOutputs, ToolOutputPreview{
					StepIndex: step.StepIndex,
					Content:   preview,
					Truncated: truncated,
					Error:     step.Error,
				})
			}

		case step.Source == "MODEL":
			calls := summarizeToolCalls(step.ToolCalls)
			content := strings.TrimSpace(step.Content)
			thinking := strings.TrimSpace(step.Thinking)
			if content == "" && thinking == "" && len(calls) == 0 {
				continue
			}

			dir := "ltr"
			var codeBlocks []CodeBlock
			if content != "" {
				dir = bidi.ClassifyDirection(content)
				codeBlocks = ExtractCodeBlocks(content)
			}

			view.Turns = append(view.Turns, TurnMessage{
				StepIndex:   step.StepIndex,
				Role:        "assistant",
				Type:        step.Type,
				Status:      step.Status,
				Model:       step.Model,
				CreatedAt:   step.CreatedAt,
				RawContent:  content,
				Direction:   dir,
				Thinking:    thinking,
				CodeBlocks:  codeBlocks,
				ToolCalls:   calls,
				IsTruncated: len(step.TruncatedFields) > 0,
			})

		default:
			// Ignore SYSTEM_MESSAGE / CHECKPOINT steps.
		}
	}

	return view, nil
}

// ExtractUserPrompt extracts the clean user message from AGY's wrapped USER_INPUT payload.
func ExtractUserPrompt(raw string) string {
	if m := reUserRequestTag.FindStringSubmatch(raw); m != nil {
		return strings.Trim(m[1], "\r\n")
	}
	cleaned := reMetaBlock.ReplaceAllString(raw, "")
	cleaned = reSettingsBlock.ReplaceAllString(cleaned, "")
	cleaned = reSystemNoticeTags.ReplaceAllString(cleaned, "")
	return strings.TrimSpace(cleaned)
}

// ExtractCodeBlocks extracts fenced code blocks verbatim from logical Markdown.
func ExtractCodeBlocks(md string) []CodeBlock {
	normalized := strings.ReplaceAll(md, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")

	var blocks []CodeBlock
	i := 0
	for i < len(lines) {
		trimmed := strings.TrimSpace(lines[i])
		ch, minLen, lang, ok := parseFenceStart(trimmed)
		if !ok {
			i++
			continue
		}
		i++
		var codeLines []string
		for i < len(lines) {
			if isFenceEnd(strings.TrimSpace(lines[i]), ch, minLen) {
				i++
				break
			}
			codeLines = append(codeLines, lines[i])
			i++
		}
		blocks = append(blocks, CodeBlock{
			Lang: lang,
			Code: strings.Join(codeLines, "\n"),
		})
	}
	return blocks
}

func parseFenceStart(trimmed string) (byte, int, string, bool) {
	if len(trimmed) < 3 {
		return 0, 0, "", false
	}
	ch := trimmed[0]
	if ch != '`' && ch != '~' {
		return 0, 0, "", false
	}
	count := 0
	for count < len(trimmed) && trimmed[count] == ch {
		count++
	}
	if count < 3 {
		return 0, 0, "", false
	}
	rest := strings.TrimSpace(trimmed[count:])
	if ch == '`' && strings.ContainsRune(rest, '`') {
		return 0, 0, "", false
	}
	lang := rest
	if idx := strings.IndexAny(lang, " \t"); idx >= 0 {
		lang = lang[:idx]
	}
	return ch, count, lang, true
}

func isFenceEnd(trimmed string, ch byte, minLen int) bool {
	if len(trimmed) < minLen {
		return false
	}
	count := 0
	for count < len(trimmed) && trimmed[count] == ch {
		count++
	}
	if count < minLen {
		return false
	}
	return strings.TrimSpace(trimmed[count:]) == ""
}

func summarizeToolCalls(raw []rawToolCall) []ToolCallSummary {
	if len(raw) == 0 {
		return nil
	}
	out := make([]ToolCallSummary, 0, len(raw))
	for _, tc := range raw {
		summary := ""
		for _, key := range []string{"toolSummary", "Path", "CommandLine", "query", "Description", "TaskId"} {
			if val, ok := tc.Args[key]; ok && val != nil {
				s := strings.TrimSpace(fmt.Sprintf("%v", val))
				// Some stored tool args contain double-encoded JSON strings (e.g. "\"Run linter\"").
				if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
					var unquoted string
					if err := json.Unmarshal([]byte(s), &unquoted); err == nil {
						s = unquoted
					}
				}
				if s != "" {
					summary, _ = truncateRunes(s, 120)
					break
				}
			}
		}
		out = append(out, ToolCallSummary{
			Name:    tc.Name,
			Summary: summary,
		})
	}
	return out
}

func truncateRunes(s string, max int) (string, bool) {
	runes := []rune(s)
	if max <= 0 {
		return "", len(runes) > 0
	}
	if len(runes) <= max {
		return s, false
	}
	return string(runes[:max]) + "\n... [truncated]", true
}
