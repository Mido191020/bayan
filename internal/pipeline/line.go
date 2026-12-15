package pipeline

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/Mido191020/bayan/pkg/bidi"
	"github.com/Mido191020/bayan/pkg/shaper"
)

// ParseSGRLine parses a single line containing SGR (\x1b[...m) and OSC 8 (\x1b]8;...;...\x1b\\)
// sequences into logical StyledRunes, an interned StyleTable, and a LinkTable.
func ParseStyledLine(line string) ([]StyledRune, *StyleTable, *LinkTable) {
	st := NewStyleTable()
	lt := NewLinkTable()
	out := make([]StyledRune, 0, len(line))
	var curStyle uint16
	var curLink uint16
	var curSGR []string

	i := 0
	for i < len(line) {
		// CSI sequence (\x1b[...)
		if line[i] == '\x1b' && i+1 < len(line) && line[i+1] == '[' {
			j := i + 2
			for j < len(line) && (line[j] < 0x40 || line[j] > 0x7E) {
				j++
			}
			if j < len(line) {
				seq := line[i : j+1]
				if line[j] == 'm' {
					body := seq[2 : len(seq)-1]
					if body == "" || body == "0" {
						curSGR = curSGR[:0]
						curStyle = 0
					} else {
						parts := strings.Split(body, ";")
						for pi := 0; pi < len(parts); pi++ {
							p := parts[pi]
							if p == "" || p == "0" {
								curSGR = curSGR[:0]
								continue
							}
							if (p == "38" || p == "48") && pi+1 < len(parts) {
								if parts[pi+1] == "5" && pi+2 < len(parts) {
									p = strings.Join(parts[pi:pi+3], ";")
									pi += 2
								} else if parts[pi+1] == "2" && pi+4 < len(parts) {
									p = strings.Join(parts[pi:pi+5], ";")
									pi += 4
								}
							}
							if len(curSGR) >= 16 {
								copy(curSGR, curSGR[1:])
								curSGR[15] = p
							} else {
								curSGR = append(curSGR, p)
							}
						}
						if len(curSGR) == 0 {
							curStyle = 0
						} else {
							curStyle = st.Intern("\x1b[" + strings.Join(curSGR, ";") + "m")
						}
					}
				}
				i = j + 1
				continue
			}
			// Strip unterminated CSI sequence to EOL.
			i = len(line)
			continue
		}
		// OSC sequence (\x1b]... or UTF-8 C1 OSC \xc2\x9d...)
		if (line[i] == '\x1b' && i+1 < len(line) && line[i+1] == ']') ||
			(line[i] == 0xC2 && i+1 < len(line) && line[i+1] == 0x9D) {
			end := -1
			stLen := 0
			for j := i + 2; j < len(line); j++ {
				if line[j] == '\x07' {
					end = j
					stLen = 1
					break
				}
				if line[j] == '\x1b' && j+1 < len(line) && line[j+1] == '\\' {
					end = j
					stLen = 2
					break
				}
				if line[j] == 0xC2 && j+1 < len(line) && line[j+1] == 0x9C {
					end = j
					stLen = 2
					break
				}
			}
			if end == -1 {
				// Strip unterminated OSC sequences to EOL/EOF.
				i = len(line)
				continue
			}
			payload := line[i+2 : end]
			if len(payload) >= 2 && payload[0] == '8' && payload[1] == ';' {
				rest := payload[2:]
				if semi := strings.IndexByte(rest, ';'); semi >= 0 {
					params := rest[:semi]
					uri := rest[semi+1:]
					if uri == "" {
						curLink = 0
					} else {
						curLink = lt.Intern(params, uri)
					}
				}
			}
			i = end + stLen
			continue
		}
		// Strip unsupported ESC sequences (e.g. ESC c / RIS, ESC ( B, DCS/SOS/PM/APC).
		if line[i] == '\x1b' {
			if i+1 < len(line) && (line[i+1] == 'P' || line[i+1] == 'X' || line[i+1] == '^' || line[i+1] == '_') {
				end := -1
				stLen := 0
				for j := i + 2; j < len(line); j++ {
					if line[j] == '\x07' {
						end = j
						stLen = 1
						break
					}
					if line[j] == '\x1b' && j+1 < len(line) && line[j+1] == '\\' {
						end = j
						stLen = 2
						break
					}
					if line[j] == 0xC2 && j+1 < len(line) && line[j+1] == 0x9C {
						end = j
						stLen = 2
						break
					}
				}
				if end == -1 {
					i = len(line)
				} else {
					i = end + stLen
				}
				continue
			}
			j := i + 1
			for j < len(line) && line[j] >= 0x20 && line[j] <= 0x2F {
				j++
			}
			if j < len(line) {
				i = j + 1
			} else {
				i = len(line)
			}
			continue
		}
		// Decode next UTF-8 rune
		r := rune(line[i])
		w := 1
		if r >= 0x80 {
			r, w = utf8.DecodeRuneInString(line[i:])
			if w <= 0 {
				w = 1
			}
		}
		out = append(out, StyledRune{
			Rune:     r,
			StyleID:  curStyle,
			LinkID:   curLink,
			LogIndex: uint32(len(out)),
		})
		i += w
	}
	return out, st, lt
}

// ParseSGRLine is a convenience wrapper around ParseStyledLine for callers that only need SGR.
func ParseSGRLine(line string) ([]StyledRune, *StyleTable) {
	styled, st, _ := ParseStyledLine(line)
	return styled, st
}

// ProcessStyledLine shapes logical runes BEFORE splitting on SGR attributes,
// then applies UAX #9 visual reordering and emits minimal SGR and OSC 8 transitions.
func ProcessStyledLine(styled []StyledRune, styles *StyleTable, opts bidi.Options, links ...*LinkTable) string {
	if len(styled) == 0 {
		return ""
	}
	if styles == nil {
		styles = NewStyleTable()
	}
	var lt *LinkTable
	if len(links) > 0 && links[0] != nil {
		lt = links[0]
	} else {
		lt = NewLinkTable()
	}

	logicalRunes := make([]rune, len(styled))
	for i, sr := range styled {
		logicalRunes[i] = sr.Rune
	}

	// 1. Shape logical text first so mid-word SGR highlights never break joining.
	shaped := shaper.ShapeLogical(logicalRunes)
	shapedStyled := make([]StyledRune, len(shaped))
	shapedRunes := make([]rune, len(shaped))
	for i, g := range shaped {
		var src StyledRune
		if g.LogIndex >= 0 && g.LogIndex < len(styled) {
			src = styled[g.LogIndex]
		}
		shapedStyled[i] = StyledRune{
			Rune:      g.Rune,
			StyleID:   src.StyleID,
			LinkID:    src.LinkID,
			LogIndex:  uint32(g.LogIndex),
			CellWidth: g.CellWidth,
		}
		shapedRunes[i] = g.Rune
	}

	// 2. Cluster combining marks with their base runes so UAX #9 never detaches tashkeel.
	baseRunes := make([]rune, 0, len(shapedRunes))
	clusters := make([][]int, 0, len(shapedRunes))
	for i, r := range shapedRunes {
		isMark := unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Mc, r) || unicode.Is(unicode.Me, r)
		if isMark && len(clusters) > 0 {
			clusters[len(clusters)-1] = append(clusters[len(clusters)-1], i)
		} else {
			baseRunes = append(baseRunes, r)
			clusters = append(clusters, []int{i})
		}
	}

	// Apply UAX #9 L4 mirroring and visual reordering on base runes.
	levels, _ := bidi.ResolveLevels(baseRunes, opts.BaseDir)
	mirrored := bidi.ApplyL4Mirroring(baseRunes, levels)
	for k, c := range clusters {
		shapedStyled[c[0]].Rune = mirrored[k]
	}
	baseOrder := bidi.ReorderIndices(baseRunes, opts)
	order := make([]int, 0, len(shapedStyled))
	for _, k := range baseOrder {
		order = append(order, clusters[k]...)
	}

	// 3. Emit visual runes with minimal SGR + OSC 8 diffs.
	var b strings.Builder
	b.Grow(len(shapedStyled) * 3)
	var curStyle, curLink uint16
	for _, idx := range order {
		sr := shapedStyled[idx]
		lt.EmitLinkDiff(&b, curLink, sr.LinkID)
		curLink = sr.LinkID
		styles.EmitSGRDiff(&b, curStyle, sr.StyleID)
		curStyle = sr.StyleID
		b.WriteRune(sr.Rune)
	}
	styles.EmitSGRDiff(&b, curStyle, 0)
	lt.EmitLinkDiff(&b, curLink, 0)
	return b.String()
}
