package main

import (
	"fmt"
	"strings"
)

// RedactCapture formats raw ANSI/UTF-8 bytes as an anonymized hex+escape
// diagnostic trace for bug reports, redacting printable ASCII words.
func RedactCapture(raw []byte) string {
	var b strings.Builder
	for _, c := range raw {
		switch {
		case c == 0x1b:
			b.WriteString("<ESC>")
		case c == '\n':
			b.WriteString("<LF>\n")
		case c == '\r':
			b.WriteString("<CR>")
		case c >= 0x20 && c <= 0x7E:
			b.WriteByte('x')
		case c >= 0x80:
			b.WriteByte('x')
		default:
			fmt.Fprintf(&b, "\\x%02x", c)
		}
	}
	return b.String()
}
