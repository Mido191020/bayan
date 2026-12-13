//go:build !windows

package doctor

import "runtime"

func checkOSRuntime() []Finding {
	return []Finding{
		{
			Code:     "CONPTY_RUNTIME",
			Severity: SeverityInfo,
			Message:  "Non-Windows host (" + runtime.GOOS + "/" + runtime.GOARCH + "); ConPTY wrapper runs as direct exec passthrough.",
		},
	}
}
