package pipeline

import "unicode/utf8"

// MaxLineBytes is the 1 MB unfinished-line ceiling to prevent OOM on
// adversarial streams without newlines.
const MaxLineBytes = 1 << 20

// ApplyLineCeiling truncates an unfinished line at MaxLineBytes (1 MB)
// without splitting a multi-byte UTF-8 rune.
func ApplyLineCeiling(line []byte) []byte {
	if len(line) <= MaxLineBytes {
		return line
	}
	cut := MaxLineBytes
	minCut := MaxLineBytes - (utf8.UTFMax - 1)
	if minCut < 0 {
		minCut = 0
	}
	for cut > minCut && !utf8.RuneStart(line[cut]) {
		cut--
	}
	return line[:cut]
}

// ProcessLogicalA11y passes logical text through without Presentation Forms-B
// shaping (U+FE70-U+FEFF) or visual reordering so screen readers read natural Arabic.
func ProcessLogicalA11y(line string) string {
	return line
}
