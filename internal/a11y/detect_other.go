//go:build !windows

package a11y

func detectPlatform(st *Status) {
	// Non-Windows relies on --a11y, BAYAN_A11Y=1, and NO_COLOR.
}
