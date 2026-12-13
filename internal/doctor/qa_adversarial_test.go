package doctor

import (
	"bytes"
	"encoding/binary"
	"testing"
)

func TestQA_ParseFontMalformedAnd32BitOverflow(t *testing.T) {
	// Empty, tiny, and random garbage buffers must never panic.
	inputs := [][]byte{
		nil,
		{},
		{0x00, 0x01, 0x00, 0x00},
		[]byte("ttcf\x00\x01\x00\x00\x00\x00\x00\x01"),
		bytes.Repeat([]byte{0xFF}, 64),
	}
	for i, buf := range inputs {
		if _, err := ParseFont(buf); err == nil {
			t.Fatalf("case %d: expected error for malformed font, got nil", i)
		}
	}

	// TTC header with high-bit offset (0x80000000): on 32-bit platforms int(uint32) is negative!
	ttc := make([]byte, 32)
	copy(ttc[0:4], "ttcf")
	binary.BigEndian.PutUint32(ttc[8:12], 1)
	binary.BigEndian.PutUint32(ttc[12:16], 0x80000000)
	if _, err := ParseFont(ttc); err == nil {
		t.Fatalf("expected error for TTC offset 0x80000000, got nil")
	}

	// SFNT with numTables = 0xFFFF and truncated directory
	sfnt := make([]byte, 32)
	binary.BigEndian.PutUint32(sfnt[0:4], 0x00010000)
	binary.BigEndian.PutUint16(sfnt[4:6], 0xFFFF)
	if _, err := ParseFont(sfnt); err == nil {
		t.Fatalf("expected error for truncated sfnt directory, got nil")
	}
}

func TestQA_ParseWTSettingsJSONCWithURLsAndComments(t *testing.T) {
	raw := []byte(`{
		// Top-level comment
		"$schema": "https://aka.ms/terminal-profiles-schema", // inline comment after URL
		/* block comment */
		"defaultProfile": "{1234}",
		"compatibility": { "textMeasurement": "vintage", },
		"profiles": {
			"defaults": { "font": { "face": "Cascadia Code", }, },
			"list": [
				{ "guid": "{1234}", "name": "PowerShell", "font": { "face": "DejaVu Sans Mono" } },
			],
		},
	}`)
	cfg, err := ParseWTSettings(raw)
	if err != nil {
		t.Fatalf("ParseWTSettings failed on valid JSONC with URL: %v", err)
	}
	face, findings := CheckWTSettings(cfg)
	if face != "DejaVu Sans Mono" {
		t.Fatalf("expected DejaVu Sans Mono, got %q", face)
	}
	if len(findings) == 0 || findings[0].Code != "WT_TEXT_MEASUREMENT_CHECK" {
		t.Fatalf("expected WT_TEXT_MEASUREMENT_CHECK warning, got %+v", findings)
	}
}
