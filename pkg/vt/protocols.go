package vt

import "time"

// Zone represents the semantic shell prompt/output zone from OSC 133.
type Zone uint8

const (
	ZoneUnknown Zone = iota
	ZonePrompt       // OSC 133;A -> 133;C (conservative, protect live editing)
	ZoneOutput       // OSC 133;C -> 133;D (full BiDi + logical ring)
)

// State tracks the live VT500 protocol state for a terminal stream.
type State struct {
	AltScreen     bool      // CSI ? 1049 h / 47 h -> bypass shaping
	SyncActive    bool      // CSI ? 2026 h -> buffer until 2026 l or SyncDeadline
	SyncDeadline  time.Time // Mandatory 1-second safety timeout
	Zone          Zone
	ActiveSGR     string
	ActiveLinkURI string
	ActiveLinkID  string // Auto-assign id=bN when OSC 8 omits id= so split RTL links stay unified
	Passthrough   bool   // Inside DCS (Sixel), APC (Kitty Gfx), OSC 1337
}
