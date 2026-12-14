package doctor

import (
	"encoding/binary"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf16"
)

// Severity indicates diagnostic finding level.
type Severity string

const (
	SeverityOK    Severity = "OK"
	SeverityInfo  Severity = "INFO"
	SeverityWarn  Severity = "WARN"
	SeverityError Severity = "ERROR"
)

// Finding represents a single diagnostic check result.
type Finding struct {
	Code     string
	Severity Severity
	Message  string
}

// FontInfo holds parsed OpenType/TrueType metadata from cmap, post, hhea/hmtx, and name.
type FontInfo struct {
	FamilyName   string
	Version      string
	IsFixedPitch bool
	HasRune      func(rune) bool
}

// ParseFont parses an SFNT (TTF/OTF) or TTC binary buffer in pure Go.
func ParseFont(data []byte) (*FontInfo, error) {
	if len(data) < 12 {
		return nil, fmt.Errorf("font too small (%d bytes)", len(data))
	}

	offset := 0
	tag := string(data[0:4])
	if tag == "ttcf" {
		if len(data) < 16 {
			return nil, fmt.Errorf("truncated TTC header")
		}
		numFonts := binary.BigEndian.Uint32(data[8:12])
		if numFonts == 0 {
			return nil, fmt.Errorf("empty TTC collection")
		}
		offU64 := uint64(binary.BigEndian.Uint32(data[12:16]))
		if offU64+12 > uint64(len(data)) {
			return nil, fmt.Errorf("invalid sfnt offset %d", offU64)
		}
		offset = int(offU64)
	}
	if uint64(offset)+12 > uint64(len(data)) {
		return nil, fmt.Errorf("invalid sfnt offset %d", offset)
	}

	numTables := int(binary.BigEndian.Uint16(data[offset+4 : offset+6]))
	dirStart := offset + 12
	if uint64(dirStart)+uint64(numTables)*16 > uint64(len(data)) {
		return nil, fmt.Errorf("truncated sfnt table directory")
	}

	tables := make(map[string][]byte, numTables)
	for i := 0; i < numTables; i++ {
		rec := data[dirStart+i*16 : dirStart+(i+1)*16]
		tName := string(rec[0:4])
		tOff := uint64(binary.BigEndian.Uint32(rec[8:12]))
		tLen := uint64(binary.BigEndian.Uint32(rec[12:16]))
		if tOff+tLen <= uint64(len(data)) {
			tables[tName] = data[int(tOff):int(tOff+tLen)]
		}
	}

	info := &FontInfo{
		IsFixedPitch: true,
		HasRune:      func(rune) bool { return false },
	}

	if post, ok := tables["post"]; ok && len(post) >= 16 {
		isFixed := binary.BigEndian.Uint32(post[12:16])
		info.IsFixedPitch = isFixed != 0
	}

	// Cross-check hmtx advance widths if hhea + hmtx are present.
	if info.IsFixedPitch {
		if hhea, okH := tables["hhea"]; okH && len(hhea) >= 36 {
			if hmtx, okM := tables["hmtx"]; okM {
				numHMetrics := int(binary.BigEndian.Uint16(hhea[34:36]))
				if numHMetrics > 2 && len(hmtx) >= numHMetrics*4 {
					var firstNonZero uint16
					for i := 0; i < numHMetrics && i < 64; i++ {
						adv := binary.BigEndian.Uint16(hmtx[i*4 : i*4+2])
						if adv == 0 {
							continue
						}
						if firstNonZero == 0 {
							firstNonZero = adv
						} else if adv != firstNonZero {
							info.IsFixedPitch = false
							break
						}
					}
				}
			}
		}
	}

	if nameTbl, ok := tables["name"]; ok {
		info.FamilyName, info.Version = parseNameTable(nameTbl)
	}

	if cmapTbl, ok := tables["cmap"]; ok {
		if fn := parseCmapTable(cmapTbl); fn != nil {
			info.HasRune = fn
		}
	}

	return info, nil
}

// AnalyzeFont evaluates a parsed FontInfo against D1 font-survival rules.
func AnalyzeFont(fi *FontInfo) []Finding {
	if fi == nil {
		return nil
	}
	var out []Finding

	if !fi.IsFixedPitch {
		out = append(out, Finding{
			Code:     "FONT_NOT_MONOSPACE",
			Severity: SeverityError,
			Message:  fmt.Sprintf("Font %q is proportional; AtlasEngine will pull Arabic letters apart. Switch to DejaVu Sans Mono or Courier New.", fi.FamilyName),
		})
	}

	// Nerd Fonts < v3.0.0 MDI icon collision on U+FB50-U+FDFF
	if strings.Contains(strings.ToLower(fi.FamilyName), "nerd font") {
		if major, ok := parseMajorVersion(fi.Version); ok && major < 3 {
			out = append(out, Finding{
				Code:     "FONT_NERD_V2_COLLISION",
				Severity: SeverityError,
				Message:  fmt.Sprintf("Legacy Nerd Font v%d detected (%q); MDI icons overwrite U+FB50-U+FDFF and corrupt Persian letters. Upgrade to Nerd Fonts v3.0.0+.", major, fi.FamilyName),
			})
		}
	}

	hasArabicBase := fi.HasRune(0x0627) || fi.HasRune(0x0628) // ا or ب
	hasFormsB := fi.HasRune(0xFE8E) && fi.HasRune(0xFE91) && fi.HasRune(0xFEB3) && fi.HasRune(0xFEFB)
	hasAnyFormsB := fi.HasRune(0xFE91) || fi.HasRune(0xFE8E)
	hasLamAlef := fi.HasRune(0xFEF5) || fi.HasRune(0xFEF7) || fi.HasRune(0xFEF9) || fi.HasRune(0xFEFB)

	switch {
	case !hasArabicBase && !hasAnyFormsB:
		out = append(out, Finding{
			Code:     "FONT_NO_ARABIC_CMAP",
			Severity: SeverityWarn,
			Message:  fmt.Sprintf("Font %q has zero Arabic coverage; DirectWrite will fall back to a proportional system font. Recommend DejaVu Sans Mono (Tier 1) or Courier New (Tier 2).", fi.FamilyName),
		})
	case hasArabicBase && !hasAnyFormsB:
		out = append(out, Finding{
			Code:     "FONT_MISSING_FORMS_B",
			Severity: SeverityWarn,
			Message:  fmt.Sprintf("Font %q supports OpenType Arabic (U+0600-U+06FF) only and lacks Presentation Forms-B (U+FE70-U+FEFF, e.g. Cascadia Mono #717). Recommend DejaVu Sans Mono or Courier New.", fi.FamilyName),
		})
	case hasAnyFormsB && !hasLamAlef:
		out = append(out, Finding{
			Code:     "FONT_MISSING_LAM_ALEF",
			Severity: SeverityWarn,
			Message:  fmt.Sprintf("Font %q lacks Lam-Alef Presentation Forms (U+FEF5-U+FEFC, e.g. Vazir Code trap). Add DejaVu Sans Mono or Courier New as fallback.", fi.FamilyName),
		})
	case !hasFormsB:
		out = append(out, Finding{
			Code:     "FONT_MISSING_FORMS_B",
			Severity: SeverityWarn,
			Message:  fmt.Sprintf("Font %q has incomplete Arabic Presentation Forms-B coverage (U+FE70-U+FEFF). Recommend DejaVu Sans Mono or Courier New.", fi.FamilyName),
		})
	}

	return out
}

func parseMajorVersion(ver string) (int, bool) {
	v := strings.ToLower(strings.TrimSpace(ver))
	v = strings.TrimPrefix(v, "version ")
	v = strings.TrimPrefix(v, "v")
	if v == "" {
		return 0, false
	}
	dot := strings.IndexAny(v, ".- ")
	if dot > 0 {
		v = v[:dot]
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0, false
	}
	return n, true
}

func parseNameTable(tbl []byte) (family, version string) {
	if len(tbl) < 6 {
		return "", ""
	}
	count := int(binary.BigEndian.Uint16(tbl[2:4]))
	strOffset := int(binary.BigEndian.Uint16(tbl[4:6]))
	if 6+count*12 > len(tbl) || strOffset > len(tbl) {
		return "", ""
	}
	for i := 0; i < count; i++ {
		rec := tbl[6+i*12 : 6+(i+1)*12]
		platID := binary.BigEndian.Uint16(rec[0:2])
		nameID := binary.BigEndian.Uint16(rec[6:8])
		length := int(binary.BigEndian.Uint16(rec[8:10]))
		off := strOffset + int(binary.BigEndian.Uint16(rec[10:12]))
		if off < 0 || length <= 0 || off+length > len(tbl) {
			continue
		}
		if nameID != 1 && nameID != 5 {
			continue
		}
		raw := tbl[off : off+length]
		var val string
		if platID == 3 || platID == 0 {
			if len(raw)%2 == 0 {
				u16 := make([]uint16, len(raw)/2)
				for k := range u16 {
					u16[k] = binary.BigEndian.Uint16(raw[k*2 : k*2+2])
				}
				val = string(utf16.Decode(u16))
			}
		} else {
			val = string(raw)
		}
		if nameID == 1 && family == "" {
			family = val
		} else if nameID == 5 && version == "" {
			version = val
		}
	}
	return family, version
}

func parseCmapTable(tbl []byte) func(rune) bool {
	if len(tbl) < 4 {
		return nil
	}
	numTables := int(binary.BigEndian.Uint16(tbl[2:4]))
	if 4+numTables*8 > len(tbl) {
		return nil
	}
	var fmt12Off, fmt4Off int
	for i := 0; i < numTables; i++ {
		rec := tbl[4+i*8 : 4+(i+1)*8]
		plat := binary.BigEndian.Uint16(rec[0:2])
		enc := binary.BigEndian.Uint16(rec[2:4])
		subOffU := uint64(binary.BigEndian.Uint32(rec[4:8]))
		if subOffU+4 > uint64(len(tbl)) {
			continue
		}
		subOff := int(subOffU)
		format := binary.BigEndian.Uint16(tbl[subOff : subOff+2])
		if format == 12 && (plat == 3 && enc == 10 || plat == 0) && fmt12Off == 0 {
			fmt12Off = subOff
		} else if format == 4 && (plat == 3 && enc == 1 || plat == 0) && fmt4Off == 0 {
			fmt4Off = subOff
		}
	}
	if fmt12Off > 0 {
		if fn := parseCmapFormat12(tbl[fmt12Off:]); fn != nil {
			return fn
		}
	}
	if fmt4Off > 0 {
		return parseCmapFormat4(tbl[fmt4Off:])
	}
	return nil
}

func parseCmapFormat12(sub []byte) func(rune) bool {
	if len(sub) < 16 {
		return nil
	}
	nGroupsU := uint64(binary.BigEndian.Uint32(sub[12:16]))
	if 16+nGroupsU*12 > uint64(len(sub)) {
		return nil
	}
	nGroups := int(nGroupsU)
	type grp struct{ start, end uint32 }
	groups := make([]grp, nGroups)
	for i := 0; i < nGroups; i++ {
		g := sub[16+i*12 : 16+(i+1)*12]
		groups[i] = grp{
			start: binary.BigEndian.Uint32(g[0:4]),
			end:   binary.BigEndian.Uint32(g[4:8]),
		}
	}
	return func(r rune) bool {
		if r < 0 {
			return false
		}
		u := uint32(r)
		lo, hi := 0, len(groups)-1
		for lo <= hi {
			mid := (lo + hi) / 2
			if u < groups[mid].start {
				hi = mid - 1
			} else if u > groups[mid].end {
				lo = mid + 1
			} else {
				return true
			}
		}
		return false
	}
}

func parseCmapFormat4(sub []byte) func(rune) bool {
	if len(sub) < 14 {
		return nil
	}
	segCount := int(binary.BigEndian.Uint16(sub[6:8])) / 2
	endOff := 14
	startOff := endOff + segCount*2 + 2
	if startOff+segCount*2 > len(sub) {
		return nil
	}
	type seg struct{ start, end uint16 }
	segs := make([]seg, segCount)
	for i := 0; i < segCount; i++ {
		segs[i] = seg{
			end:   binary.BigEndian.Uint16(sub[endOff+i*2 : endOff+i*2+2]),
			start: binary.BigEndian.Uint16(sub[startOff+i*2 : startOff+i*2+2]),
		}
	}
	return func(r rune) bool {
		if r < 0 || r > 0xFFFF {
			return false
		}
		u := uint16(r)
		lo, hi := 0, len(segs)-1
		for lo <= hi {
			mid := (lo + hi) / 2
			if u < segs[mid].start {
				hi = mid - 1
			} else if u > segs[mid].end {
				lo = mid + 1
			} else {
				return true
			}
		}
		return false
	}
}
