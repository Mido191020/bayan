//go:generate go run gen_tables.go

package bidi

// BidiClass represents the Unicode Bidirectional Character Type (UAX #9).
type BidiClass uint8

const (
	ClassUnknown BidiClass = iota
	ClassL
	ClassR
	ClassAL
	ClassEN
	ClassES
	ClassET
	ClassAN
	ClassCS
	ClassNSM
	ClassBN
	ClassB
	ClassS
	ClassWS
	ClassON
	ClassLRE
	ClassLRO
	ClassRLE
	ClassRLO
	ClassPDF
	ClassLRI
	ClassRLI
	ClassFSI
	ClassPDI
)

// BracketKind represents whether a rune is an opening, closing, or non-bracket.
type BracketKind uint8

const (
	BracketNone BracketKind = iota
	BracketOpen
	BracketClose
)

// ClassOf returns the UAX #9 Bidi_Class of r in O(1) time.
func ClassOf(r rune) BidiClass {
	if r < 0 || r > 0x10FFFF {
		return ClassL
	}
	blk := bidiClassIndex[uint32(r)>>8]
	return BidiClass(bidiClassBlocks[blk][uint32(r)&0xFF])
}

// BracketOf returns the Bidi_Paired_Bracket_Type and paired rune for r.
func BracketOf(r rune) (BracketKind, rune) {
	if r < 0 || r > 0x10FFFF {
		return BracketNone, 0
	}
	hi := uint32(r) >> 8
	lo := uint32(r) & 0xFF
	k := BracketKind(bidiBracketTypeBlocks[bidiBracketTypeIndex[hi]][lo])
	if k == BracketNone {
		return BracketNone, 0
	}
	pair := rune(bidiBracketPairBlocks[bidiBracketPairIndex[hi]][lo])
	return k, pair
}

// MirrorOf returns the Bidi_Mirroring_Glyph of r, or 0 if none exists.
func MirrorOf(r rune) rune {
	if r < 0 || r > 0x10FFFF {
		return 0
	}
	blk := bidiMirrorIndex[uint32(r)>>8]
	return rune(bidiMirrorBlocks[blk][uint32(r)&0xFF])
}
