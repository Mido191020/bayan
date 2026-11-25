package agy

import "time"

// SessionSummary describes an Antigravity CLI conversation found on disk.
type SessionSummary struct {
	ID            string    `json:"id"`
	Workspace     string    `json:"workspace"`
	WorkspaceName string    `json:"workspaceName"`
	Preview       string    `json:"preview"`
	UpdatedAt     time.Time `json:"updatedAt"`
	UpdatedLabel  string    `json:"updatedLabel"`
	HasFullLog    bool      `json:"hasFullLog"`
	HasLock       bool      `json:"hasLock"`
	TranscriptLen int64     `json:"transcriptBytes"`
}

// CodeBlock holds a fenced code snippet extracted verbatim from logical Markdown.
type CodeBlock struct {
	Lang string `json:"lang"`
	Code string `json:"code"`
}

// ToolCallSummary describes a single tool invocation emitted by a model step.
type ToolCallSummary struct {
	Name    string `json:"name"`
	Summary string `json:"summary,omitempty"`
}

// ToolOutputPreview holds a compact preview of a MODEL GENERIC tool result.
type ToolOutputPreview struct {
	StepIndex int    `json:"stepIndex"`
	Content   string `json:"content"`
	Truncated bool   `json:"truncated,omitempty"`
	Error     string `json:"error,omitempty"`
}

// TurnMessage represents a user or assistant turn in a conversation.
type TurnMessage struct {
	StepIndex   int                 `json:"stepIndex"`
	Role        string              `json:"role"` // "user" | "assistant"
	Type        string              `json:"type"`
	Status      string              `json:"status"`
	Model       string              `json:"model,omitempty"`
	CreatedAt   string              `json:"createdAt,omitempty"`
	RawContent  string              `json:"rawContent"`
	Direction   string              `json:"direction"` // "rtl" | "ltr"
	Thinking    string              `json:"thinking,omitempty"`
	CodeBlocks  []CodeBlock         `json:"codeBlocks,omitempty"`
	ToolCalls   []ToolCallSummary   `json:"toolCalls,omitempty"`
	ToolOutputs []ToolOutputPreview `json:"toolOutputs,omitempty"`
	IsTruncated bool                `json:"isTruncated,omitempty"`
}

// ConversationView contains the full parsed transcript and metadata for one session.
type ConversationView struct {
	ID             string        `json:"id"`
	Workspace      string        `json:"workspace,omitempty"`
	SourceFile     string        `json:"sourceFile"`
	UsedFullLog    bool          `json:"usedFullLog"`
	UpdatedAt      time.Time     `json:"updatedAt"`
	Turns          []TurnMessage `json:"turns"`
	TotalRawSteps  int           `json:"totalRawSteps"`
	SkippedPartial bool          `json:"skippedPartial,omitempty"`
}
