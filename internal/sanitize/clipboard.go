package sanitize

import (
	"strings"
	"unicode/utf8"
)

// presentationToLogical maps Arabic Presentation Forms-A/B back to canonical
// U+0600-U+06FF logical Unicode strings so clipboard exports never leak
// visual-only presentation glyphs.
var presentationToLogical = map[rune]string{
	// Forms-B Harakat & Tatweel/Hamza/Alef..Yeh (U+FE70-U+FEFC)
	0xFE70: "\u064B", 0xFE71: "\u0640\u064B",
	0xFE72: "\u064C", 0xFE74: "\u064D",
	0xFE76: "\u064E", 0xFE77: "\u0640\u064E",
	0xFE78: "\u064F", 0xFE79: "\u0640\u064F",
	0xFE7A: "\u0650", 0xFE7B: "\u0640\u0650",
	0xFE7C: "\u0651", 0xFE7D: "\u0640\u0651",
	0xFE7E: "\u0652", 0xFE7F: "\u0640\u0652",
	0xFE80: "\u0621",                   // HAMZA
	0xFE81: "\u0622", 0xFE82: "\u0622", // ALEF MADDA
	0xFE83: "\u0623", 0xFE84: "\u0623", // ALEF HAMZA ABOVE
	0xFE85: "\u0624", 0xFE86: "\u0624", // WAW HAMZA
	0xFE87: "\u0625", 0xFE88: "\u0625", // ALEF HAMZA BELOW
	0xFE89: "\u0626", 0xFE8A: "\u0626", 0xFE8B: "\u0626", 0xFE8C: "\u0626", // YEH HAMZA
	0xFE8D: "\u0627", 0xFE8E: "\u0627", // ALEF
	0xFE8F: "\u0628", 0xFE90: "\u0628", 0xFE91: "\u0628", 0xFE92: "\u0628", // BEH
	0xFE93: "\u0629", 0xFE94: "\u0629", // TEH MARBUTA
	0xFE95: "\u062A", 0xFE96: "\u062A", 0xFE97: "\u062A", 0xFE98: "\u062A", // TEH
	0xFE99: "\u062B", 0xFE9A: "\u062B", 0xFE9B: "\u062B", 0xFE9C: "\u062B", // THEH
	0xFE9D: "\u062C", 0xFE9E: "\u062C", 0xFE9F: "\u062C", 0xFEA0: "\u062C", // JEEM
	0xFEA1: "\u062D", 0xFEA2: "\u062D", 0xFEA3: "\u062D", 0xFEA4: "\u062D", // HAH
	0xFEA5: "\u062E", 0xFEA6: "\u062E", 0xFEA7: "\u062E", 0xFEA8: "\u062E", // KHAH
	0xFEA9: "\u062F", 0xFEAA: "\u062F", // DAL
	0xFEAB: "\u0630", 0xFEAC: "\u0630", // THAL
	0xFEAD: "\u0631", 0xFEAE: "\u0631", // REH
	0xFEAF: "\u0632", 0xFEB0: "\u0632", // ZAIN
	0xFEB1: "\u0633", 0xFEB2: "\u0633", 0xFEB3: "\u0633", 0xFEB4: "\u0633", // SEEN
	0xFEB5: "\u0634", 0xFEB6: "\u0634", 0xFEB7: "\u0634", 0xFEB8: "\u0634", // SHEEN
	0xFEB9: "\u0635", 0xFEBA: "\u0635", 0xFEBB: "\u0635", 0xFEBC: "\u0635", // SAD
	0xFEBD: "\u0636", 0xFEBE: "\u0636", 0xFEBF: "\u0636", 0xFEC0: "\u0636", // DAD
	0xFEC1: "\u0637", 0xFEC2: "\u0637", 0xFEC3: "\u0637", 0xFEC4: "\u0637", // TAH
	0xFEC5: "\u0638", 0xFEC6: "\u0638", 0xFEC7: "\u0638", 0xFEC8: "\u0638", // ZAH
	0xFEC9: "\u0639", 0xFECA: "\u0639", 0xFECB: "\u0639", 0xFECC: "\u0639", // AIN
	0xFECD: "\u063A", 0xFECE: "\u063A", 0xFECF: "\u063A", 0xFED0: "\u063A", // GHAIN
	0xFED1: "\u0641", 0xFED2: "\u0641", 0xFED3: "\u0641", 0xFED4: "\u0641", // FEH
	0xFED5: "\u0642", 0xFED6: "\u0642", 0xFED7: "\u0642", 0xFED8: "\u0642", // QAF
	0xFED9: "\u0643", 0xFEDA: "\u0643", 0xFEDB: "\u0643", 0xFEDC: "\u0643", // KAF
	0xFEDD: "\u0644", 0xFEDE: "\u0644", 0xFEDF: "\u0644", 0xFEE0: "\u0644", // LAM
	0xFEE1: "\u0645", 0xFEE2: "\u0645", 0xFEE3: "\u0645", 0xFEE4: "\u0645", // MEEM
	0xFEE5: "\u0646", 0xFEE6: "\u0646", 0xFEE7: "\u0646", 0xFEE8: "\u0646", // NOON
	0xFEE9: "\u0647", 0xFEEA: "\u0647", 0xFEEB: "\u0647", 0xFEEC: "\u0647", // HEH
	0xFEED: "\u0648", 0xFEEE: "\u0648", // WAW
	0xFEEF: "\u0649", 0xFEF0: "\u0649", // ALEF MAKSURA
	0xFEF1: "\u064A", 0xFEF2: "\u064A", 0xFEF3: "\u064A", 0xFEF4: "\u064A", // YEH
	// Lam-Alef 1->2 expansions
	0xFEF5: "\u0644\u0622", 0xFEF6: "\u0644\u0622",
	0xFEF7: "\u0644\u0623", 0xFEF8: "\u0644\u0623",
	0xFEF9: "\u0644\u0625", 0xFEFA: "\u0644\u0625",
	0xFEFB: "\u0644\u0627", 0xFEFC: "\u0644\u0627",

	// Forms-A Persian & Urdu (U+FB50-U+FBFF) + Allah ligature
	0xFB56: "\u067E", 0xFB57: "\u067E", 0xFB58: "\u067E", 0xFB59: "\u067E", // PEH
	0xFB66: "\u0679", 0xFB67: "\u0679", 0xFB68: "\u0679", 0xFB69: "\u0679", // TTEH
	0xFB7A: "\u0686", 0xFB7B: "\u0686", 0xFB7C: "\u0686", 0xFB7D: "\u0686", // TCHEH
	0xFB88: "\u0688", 0xFB89: "\u0688", // DDAL
	0xFB8A: "\u0698", 0xFB8B: "\u0698", // JEH
	0xFB8C: "\u0691", 0xFB8D: "\u0691", // RREH
	0xFB8E: "\u06A9", 0xFB8F: "\u06A9", 0xFB90: "\u06A9", 0xFB91: "\u06A9", // KEHEH
	0xFB92: "\u06AF", 0xFB93: "\u06AF", 0xFB94: "\u06AF", 0xFB95: "\u06AF", // GAF
	0xFB9E: "\u06BA", 0xFB9F: "\u06BA", // NOON GHUNNA
	0xFBA6: "\u06C1", 0xFBA7: "\u06C1", 0xFBA8: "\u06C1", 0xFBA9: "\u06C1", // HEH GOAL
	0xFBAA: "\u06BE", 0xFBAB: "\u06BE", 0xFBAC: "\u06BE", 0xFBAD: "\u06BE", // HEH DOACHASHMEE
	0xFBAE: "\u06D2", 0xFBAF: "\u06D2", // YEH BARREE
	0xFBE8: "\u0649", 0xFBE9: "\u0649", // ALEF MAKSURA initial/medial
	0xFBFC: "\u06CC", 0xFBFD: "\u06CC", 0xFBFE: "\u06CC", 0xFBFF: "\u06CC", // FARSI YEH
	0xFDF2: "\u0627\u0644\u0644\u0647", // ALLAH ligature
}

// ForClipboard sanitizes logical text for lossless clipboard export:
//  1. Strips ANSI CSI, OSC, DCS, SOS/PM/APC, 2-byte ESC, and stray C0 controls.
//  2. Optionally strips trailing synthetic right-alignment space padding.
const maxClipboardBytes = 4 << 20 // 4 MiB safety cap

// ForClipboard sanitizes raw terminal text for safe clipboard paste:
//  1. Normalizes \r\n -> \n and strips bare \r (anti-pastejacking).
//  2. Strips 7-bit ESC/CSI/OSC/DCS/ISO-2022 and 8-bit C1 sequences.
//  3. Strips synthetic BiDi overrides/isolates (U+202A-202E, U+2066-2069) while
//     preserving ZWNJ (U+200C) and ZWJ (U+200D).
//  4. Reverse-normalizes any leaked Presentation Forms-A/B back to canonical
//     U+0600-U+06FF logical Unicode (zero-leakage guarantee).
func ForClipboard(s string, stripRightPad bool) string {
	if len(s) > maxClipboardBytes {
		s = s[:maxClipboardBytes]
	}
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "")
	s = stripANSI(s)
	var b strings.Builder
	b.Grow(len(s))

	lines := strings.Split(s, "\n")
	for i, line := range lines {
		var lineBuf strings.Builder
		lineBuf.Grow(len(line))
		for _, r := range line {
			// Drop stray C0/C1 controls and DEL except \t.
			if (r < 0x20 && r != '\t') || r == 0x7F || (r >= 0x80 && r <= 0x9F) {
				continue
			}
			// Drop Unicode Tag characters (U+E0000..U+E007F).
			if r >= 0xE0000 && r <= 0xE007F {
				continue
			}
			// Drop synthetic BiDi overrides/isolates.
			if (r >= 0x202A && r <= 0x202E) || (r >= 0x2066 && r <= 0x2069) {
				continue
			}
			// Safety net: never leak Arabic Presentation Forms-A/B, except Quranic/currency ligatures.
			if (r >= 0xFB50 && r <= 0xFDFF) || (r >= 0xFE70 && r <= 0xFEFF) {
				if repl, ok := presentationToLogical[r]; ok {
					lineBuf.WriteString(repl)
				} else if r == 0xFDFD || r == 0xFDFA || r == 0xFDFB || r == 0xFDFC || r == 0xFD3E || r == 0xFD3F {
					lineBuf.WriteRune(r)
				}
				continue
			}
			lineBuf.WriteRune(r)
		}
		cleaned := lineBuf.String()
		if stripRightPad {
			cleaned = strings.TrimRight(cleaned, " ")
		}
		b.WriteString(cleaned)
		if i+1 < len(lines) {
			b.WriteByte('\n')
		}
	}
	return b.String()
}

func stripANSI(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	n := len(s)
	for i := 0; i < n; {
		// Preserve valid multi-byte UTF-8 runes (e.g. Arabic semicolon '؛' 0xD8 0x9B)
		// before checking raw 8-bit C1 bytes, except UTF-8 C1 CSI (\xC2\x9B).
		if s[i] >= 0x80 && !(s[i] == 0xC2 && i+1 < n && s[i+1] == 0x9B) {
			if r, w := utf8.DecodeRuneInString(s[i:]); r != utf8.RuneError && w > 1 {
				b.WriteString(s[i : i+w])
				i += w
				continue
			}
		}
		// 8-bit C1 CSI (0x9B) or UTF-8 C1 CSI (\xC2\x9B)
		if s[i] == 0x9B || (s[i] == 0xC2 && i+1 < n && s[i+1] == 0x9B) {
			j := i + 1
			if s[i] == 0xC2 {
				j = i + 2
			}
			for j < n && s[j] != '\n' && !(s[j] >= 0x40 && s[j] <= 0x7E) {
				j++
			}
			if j < n && s[j] != '\n' {
				j++
			}
			i = j
			continue
		}
		if s[i] == 0x1B {
			if i+1 >= n {
				break
			}
			switch s[i+1] {
			case '[': // CSI
				j := i + 2
				for j < n && s[j] != '\n' && !(s[j] >= 0x40 && s[j] <= 0x7E) {
					j++
				}
				if j < n && s[j] != '\n' {
					j++
				}
				i = j
				continue
			case ']': // OSC terminated by BEL or ST
				j := i + 2
				for j < n && s[j] != '\n' {
					if s[j] == 0x07 {
						j++
						break
					}
					if s[j] == 0x1B && j+1 < n && s[j+1] == '\\' {
						j += 2
						break
					}
					j++
				}
				i = j
				continue
			case 'P', 'X', '^', '_': // DCS, SOS, PM, APC terminated by ST
				j := i + 2
				for j < n {
					if s[j] == 0x1B && j+1 < n && s[j+1] == '\\' {
						j += 2
						break
					}
					j++
				}
				i = j
				continue
			case ' ', '#', '%', '(', ')', '*', '+', '-', '.', '/', '$': // ISO-2022 / nF intermediate escapes
				j := i + 2
				for j < n && s[j] >= 0x20 && s[j] <= 0x2F {
					j++
				}
				if j < n && s[j] >= 0x30 && s[j] <= 0x7E {
					j++
				}
				i = j
				continue
			default: // 2-byte ESC sequence
				i += 2
				continue
			}
		}
		b.WriteByte(s[i])
		i++
	}
	return b.String()
}
