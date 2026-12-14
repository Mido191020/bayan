package main

import (
	"fmt"
	"strings"
)

// InitScript returns the shell integration snippet for pwsh, bash, or zsh.
func InitScript(shell string) (string, error) {
	norm := strings.ToLower(strings.TrimSpace(shell))
	switch norm {
	case "pwsh", "powershell":
		return fmt.Sprintf("# BAYAN PowerShell integration\n$env:BAYAN_SHELL = '%s'\nfunction bayan-wrap { bayan -- @args }\n", norm), nil
	case "bash":
		return "# BAYAN Bash integration\nexport BAYAN_SHELL=bash\n", nil
	case "zsh":
		return "# BAYAN Zsh integration\nexport BAYAN_SHELL=zsh\n", nil
	default:
		return "", fmt.Errorf("unsupported shell %q (expected pwsh, bash, or zsh)", shell)
	}
}
