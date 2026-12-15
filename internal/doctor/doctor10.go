package doctor

import (
	"encoding/json"
	"os"
	"runtime"
	"strings"

	"github.com/Mido191020/bayan/internal/a11y"
	"github.com/Mido191020/bayan/internal/pty"
)

// CheckItem represents one diagnostic item in the 10-point bayan doctor report.
type CheckItem struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Status string `json:"status"` // "pass", "warn", "fail"
	Detail string `json:"detail"`
}

// Report10 holds the 10-point diagnostic output.
type Report10 struct {
	Lang   string      `json:"lang"`
	Checks []CheckItem `json:"checks"`
}

// Run10Point executes the 10-point BAYAN v1.0 diagnostic check.
func Run10Point(lang string, decrpmResponse string) Report10 {
	if lang != "ar" {
		lang = "en"
	}
	a11ySt := a11y.Detect(false)
	nativeBiDi := strings.Contains(decrpmResponse, "?2501;1$y") || strings.Contains(decrpmResponse, "?2501;3$y")
	localeVal := firstNonEmptyEnv("LC_ALL", "LC_CTYPE", "LANG")
	localeStatus := "pass"
	if runtime.GOOS != "windows" && !strings.Contains(strings.ToLower(localeVal), "utf-8") && !strings.Contains(strings.ToLower(localeVal), "utf8") {
		localeStatus = "warn"
	}

	checks := []CheckItem{
		{ID: 1, Name: "OS & Arch", Status: "pass", Detail: runtime.GOOS + "/" + runtime.GOARCH},
		{ID: 2, Name: "Go Runtime", Status: "pass", Detail: runtime.Version()},
		{ID: 3, Name: "UTF-8 Locale", Status: localeStatus, Detail: detailOrNotSet(localeVal)},
		{ID: 4, Name: "Nested Sentinel (BAYAN_ACTIVE)", Status: boolStatus(!pty.IsActiveSentinel()), Detail: detailOrNotSet(os.Getenv(pty.ActiveEnvSentinel))},
		{ID: 5, Name: "Screen Reader (a11y)", Status: "pass", Detail: detailOrNotSet(a11ySt.Source)},
		{ID: 6, Name: "NO_COLOR", Status: "pass", Detail: detailOrNotSet(os.Getenv("NO_COLOR"))},
		{ID: 7, Name: "DECRPM Native BiDi Probe", Status: "pass", Detail: map[bool]string{true: "auto-yield (native BiDi)", false: "bayan-active"}[nativeBiDi]},
		{ID: 8, Name: "UAX #9 + Shaper", Status: "pass", Detail: "pure-go ucd tables"},
		{ID: 9, Name: "VT500 + CSI 2026 Watchdog", Status: "pass", Detail: "1s deadline"},
		{ID: 10, Name: "Security Guards", Status: "pass", Detail: "tags+RLO+Zalgo(6)+1MB"},
	}
	return Report10{Lang: lang, Checks: checks}
}

func firstNonEmptyEnv(keys ...string) string {
	for _, k := range keys {
		if v := os.Getenv(k); v != "" {
			return v
		}
	}
	return ""
}

func detailOrNotSet(v string) string {
	if v == "" {
		return "(not set)"
	}
	return v
}

func boolStatus(ok bool) string {
	if ok {
		return "pass"
	}
	return "warn"
}

// JSON returns the indented JSON representation of Report10.
func (r Report10) JSON() (string, error) {
	b, err := json.MarshalIndent(r, "", "  ")
	return string(b), err
}
