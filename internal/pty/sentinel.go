package pty

import (
	"os"
	"runtime"
	"strings"
)

// IsActiveSentinel reports whether BAYAN_ACTIVE=1 is already set in the
// current process environment, indicating a nested bayan invocation.
func IsActiveSentinel() bool {
	return os.Getenv(ActiveEnvSentinel) == "1"
}

// WithActiveSentinel returns a copy of env with BAYAN_ACTIVE=1 set.
func WithActiveSentinel(env []string) []string {
	prefix := ActiveEnvSentinel + "="
	out := make([]string, 0, len(env)+1)
	for _, e := range env {
		if runtime.GOOS == "windows" {
			if len(e) >= len(prefix) && strings.EqualFold(e[:len(prefix)], prefix) {
				continue
			}
		} else if strings.HasPrefix(e, prefix) {
			continue
		}
		out = append(out, e)
	}
	out = append(out, prefix+"1")
	return out
}
