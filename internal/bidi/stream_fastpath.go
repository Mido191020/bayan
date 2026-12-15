package bidi

import (
	"bytes"
	"encoding/binary"
	"strings"
	"unicode"
	"unicode/utf8"
)

func (f *StreamFilter) stepBinaryCircuitBreaker(b byte) bool {
	if f.binaryPassthrough {
		f.outBuf = append(f.outBuf, b)
		f.binCleanBytes++
		if b == 0x00 || isHostileC0(b) {
			f.binCleanC0++
		}
		if f.binCleanBytes >= binaryRecoveryRun && f.binCleanC0*20 < f.binCleanBytes {
			f.binaryPassthrough = false
			f.probeBytes = 0
			f.c0Count = 0
		}
		return true
	}
	if b == 0x00 {
		f.flushLineRaw()
		f.binaryPassthrough = true
		f.binCleanBytes = 0
		f.binCleanC0 = 0
		f.outBuf = append(f.outBuf, b)
		return true
	}
	if isHostileC0(b) {
		f.c0Count++
	}
	f.probeBytes++
	if f.probeBytes >= binaryProbeWindow && f.c0Count*binaryC0Den >= f.probeBytes*binaryC0Num {
		f.flushLineRaw()
		f.binaryPassthrough = true
		f.binCleanBytes = 0
		f.binCleanC0 = 0
		f.outBuf = append(f.outBuf, b)
		return true
	}
	return false
}

func (f *StreamFilter) routeRaw(seq []byte, forceOut bool) {
	if !forceOut && f.mode != ModeAltScreenBypass && !f.rawLine && !f.binaryPassthrough {
		if f.syncProbing {
			f.probeBuf = append(f.probeBuf, seq...)
			return
		}
		if f.mode == ModeAppendProse {
			f.buf = append(f.buf, seq...)
			return
		}
	}
	f.outBuf = append(f.outBuf, seq...)
}

func (f *StreamFilter) routeRawByte(b byte) {
	if f.mode == ModeAppendProse && !f.rawLine && !f.binaryPassthrough {
		if f.syncProbing {
			f.probeBuf = append(f.probeBuf, b)
			return
		}
		f.buf = append(f.buf, b)
		return
	}
	f.outBuf = append(f.outBuf, b)
}

func (f *StreamFilter) routeStringByte(b byte) {
	if f.syncProbing && f.mode != ModeAltScreenBypass {
		f.probeBuf = append(f.probeBuf, b)
		return
	}
	f.outBuf = append(f.outBuf, b)
}

func isPureASCII(b []byte) bool {
	i := 0
	for ; i+8 <= len(b); i += 8 {
		if binary.LittleEndian.Uint64(b[i:])&asciiHighBits != 0 {
			return false
		}
	}
	for ; i < len(b); i++ {
		if b[i] >= 0x80 {
			return false
		}
	}
	return true
}

func mayContainRTL(b []byte) bool {
	for i := 0; i < len(b); i++ {
		c := b[i]
		if c < 0x80 {
			continue
		}
		if c >= 0xD6 && c <= 0xDF {
			return true
		}
		if c == 0xE0 || c == 0xE2 || c == 0xEF {
			return true
		}
	}
	return false
}

func isHostileC0(b byte) bool {
	if b >= 0x20 {
		return false
	}
	switch b {
	case '\t', '\n', '\r', '\x1b', '\b', '\a':
		return false
	default:
		return true
	}
}

func hasBareCR(b []byte) bool {
	for i := 0; i < len(b); i++ {
		if b[i] == '\r' && (i+1 == len(b) || b[i+1] != '\n') {
			return true
		}
	}
	return false
}

func hasStrongLatinRune(s string) bool {
	for _, r := range s {
		if unicode.In(r, unicode.Latin) {
			return true
		}
	}
	return false
}

func hasIncompleteUTF8Tail(b []byte) bool {
	n := len(b)
	start := n - 4
	if start < 0 {
		start = 0
	}
	for i := n - 1; i >= start; i-- {
		if b[i] < 0x80 {
			return false
		}
		if utf8.RuneStart(b[i]) {
			return !utf8.FullRune(b[i:])
		}
	}
	return n > 0
}

func hasIncompleteEscapeTail(b []byte) bool {
	idx := bytes.LastIndexByte(b, '\x1b')
	if idx < 0 {
		return false
	}
	tail := b[idx:]
	if len(tail) == 1 {
		return true
	}
	switch tail[1] {
	case '[':
		for i := 2; i < len(tail); i++ {
			if tail[i] >= 0x40 && tail[i] <= 0x7E {
				return false
			}
		}
		return true
	case ']':
		if bytes.IndexByte(tail[2:], '\x07') >= 0 || bytes.Contains(tail[2:], []byte("\x1b\\")) {
			return false
		}
		return true
	default:
		return false
	}
}

func stripANSISequences(s string) string {
	var b strings.Builder
	i := 0
	for i < len(s) {
		if s[i] == '\x1b' && i+1 < len(s) {
			if s[i+1] == '[' {
				j := i + 2
				for j < len(s) && !(s[j] >= 0x40 && s[j] <= 0x7E) {
					j++
				}
				if j < len(s) {
					j++
				}
				i = j
				continue
			}
			if s[i+1] == ']' {
				j := i + 2
				for j < len(s) && s[j] != '\x07' {
					if s[j] == '\x1b' && j+1 < len(s) && s[j+1] == '\\' {
						j += 2
						break
					}
					j++
				}
				if j < len(s) && s[j] == '\x07' {
					j++
				}
				i = j
				continue
			}
		}
		b.WriteByte(s[i])
		i++
	}
	return b.String()
}
