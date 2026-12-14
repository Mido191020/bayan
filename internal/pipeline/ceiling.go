package pipeline

// MaxLineBytes is the 1 MB unfinished-line ceiling to prevent OOM on
// adversarial streams without newlines.
const MaxLineBytes = 1 << 20

// ApplyLineCeiling truncates an unfinished line at MaxLineBytes (1 MB).
func ApplyLineCeiling(line []byte) []byte {
	if len(line) > MaxLineBytes {
		return line[:MaxLineBytes]
	}
	return line
}

// ProcessLogicalA11y passes logical text through without Presentation Forms-B
// shaping (U+FE70-U+FEFF) or visual reordering so screen readers read natural Arabic.
func ProcessLogicalA11y(line string) string {
	return line
}
