package shaper

// GetJoiningType returns the Unicode Joining_Type for r in O(1) using 2-stage flat tables.
func GetJoiningType(r rune) JoiningType {
	if r < 0 || r > 0x10FFFF {
		return JoinU
	}
	blk := joiningIndex[r>>8]
	return JoiningType(joiningBlocks[blk][r&0xFF])
}
