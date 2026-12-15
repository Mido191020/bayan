//go:build windows

package doctor

import (
	"fmt"
	"syscall"
)

var (
	k32                  = syscall.NewLazyDLL("kernel32.dll")
	procGetConsoleOutCP  = k32.NewProc("GetConsoleOutputCP")
	procReleasePseudoCon = k32.NewProc("ReleasePseudoConsole")
)

func checkOSRuntime() []Finding {
	var out []Finding
	if procGetConsoleOutCP.Find() != nil {
		out = append(out, Finding{
			Code:     "WIN_CODEPAGE_UNKNOWN",
			Severity: SeverityWarn,
			Message:  "GetConsoleOutputCP unavailable.",
		})
	} else {
		cp, _, _ := procGetConsoleOutCP.Call()
		if cp == 0 {
			out = append(out, Finding{
				Code:     "WIN_CODEPAGE_UNKNOWN",
				Severity: SeverityWarn,
				Message:  "No console attached (GetConsoleOutputCP returned 0).",
			})
		} else if cp != 65001 {
			out = append(out, Finding{
				Code:     "WIN_CODEPAGE_NOT_UTF8",
				Severity: SeverityWarn,
				Message:  fmt.Sprintf("Console output codepage is %d (not 65001 UTF-8); run `chcp 65001` or `bayan init pwsh`.", cp),
			})
		} else {
			out = append(out, Finding{
				Code:     "WIN_CODEPAGE_UTF8",
				Severity: SeverityOK,
				Message:  "Console output codepage is 65001 (UTF-8).",
			})
		}
	}

	if procReleasePseudoCon.Find() == nil {
		out = append(out, Finding{
			Code:     "CONPTY_RUNTIME",
			Severity: SeverityOK,
			Message:  "ConPTY runtime: inbox-24h2+ (ReleasePseudoConsole supported).",
		})
	} else {
		out = append(out, Finding{
			Code:     "CONPTY_RUNTIME",
			Severity: SeverityInfo,
			Message:  "ConPTY runtime: inbox-legacy (Job Object + separate-goroutine teardown active).",
		})
	}
	return out
}
