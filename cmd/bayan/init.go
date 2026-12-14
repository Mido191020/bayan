package main

import "fmt"

// InitScript returns the shell integration snippet for pwsh, bash, or zsh.
func InitScript(shell string) (string, error) {
	switch shell {
	case "pwsh", "powershell":
		return "# BAYAN PowerShell integration\n$env:BAYAN_SHELL = 'pwsh'\nfunction bayan-wrap { bayan -- $args }\n", nil
	case "bash":
		return "# BAYAN Bash integration\nexport BAYAN_SHELL=bash\n", nil
	case "zsh":
		return "# BAYAN Zsh integration\nexport BAYAN_SHELL=zsh\n", nil
	default:
		return "", fmt.Errorf("unsupported shell %q (expected pwsh, bash, or zsh)", shell)
	}
}
