package a11y

import "os"

// Status describes the detected accessibility and contrast preferences.
type Status struct {
	ScreenReaderActive bool
	Source             string // "SPI_GETSCREENREADER", "Narrator.exe", "env:BAYAN_A11Y", "flag:--a11y"
	HighContrast       bool
	NoColor            bool
}

// Detect checks CLI flags, environment variables (BAYAN_A11Y, NO_COLOR),
// and OS accessibility APIs (SPI_GETSCREENREADER, Narrator.exe, SPI_GETHIGHCONTRAST).
func Detect(flagA11y bool) Status {
	st := Status{
		NoColor: os.Getenv("NO_COLOR") != "",
	}
	if flagA11y {
		st.ScreenReaderActive = true
		st.Source = "flag:--a11y"
	} else if os.Getenv("BAYAN_A11Y") == "1" {
		st.ScreenReaderActive = true
		st.Source = "env:BAYAN_A11Y"
	}
	detectPlatform(&st)
	if st.Source == "" {
		st.Source = "none"
	}
	return st
}
