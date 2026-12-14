package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

const maxRedactCaptureBytes = 1 << 20 // 1 MiB

func runRecord(args []string) {
	var raw []byte
	var err error
	if len(args) == 0 || args[0] == "-" {
		raw, err = io.ReadAll(io.LimitReader(os.Stdin, maxRedactCaptureBytes))
	} else {
		f, openErr := os.Open(args[0])
		if openErr != nil {
			err = openErr
		} else {
			defer f.Close()
			raw, err = io.ReadAll(io.LimitReader(f, maxRedactCaptureBytes))
		}
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "record: %v\n", err)
		os.Exit(1)
	}
	fmt.Print(RedactCapture(raw))
}

// RedactCapture formats raw ANSI/UTF-8 bytes as an anonymized hex+escape
// diagnostic trace for bug reports, preserving VT CSI/OSC structure while
// redacting printable prose.
func RedactCapture(raw []byte) string {
	if len(raw) > maxRedactCaptureBytes {
		raw = raw[:maxRedactCaptureBytes]
	}
	var b strings.Builder
	b.Grow(len(raw))
	for i := 0; i < len(raw); i++ {
		c := raw[i]
		switch {
		case c == 0x1b:
			b.WriteString("<ESC>")
			if i+1 < len(raw) && raw[i+1] == '[' {
				// Preserve CSI parameter/intermediate/final bytes (0x20..0x7E)
				i++
				b.WriteByte('[')
				for i+1 < len(raw) {
					next := raw[i+1]
					if next >= 0x40 && next <= 0x7E {
						i++
						b.WriteByte(next)
						break
					}
					if next >= 0x20 && next <= 0x3F {
						i++
						b.WriteByte(next)
						continue
					}
					break
				}
			}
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
