# Security Policy

## Security Posture

`bayan` is designed as a minimal-footprint, local-only terminal utility:

- **Zero network access & zero telemetry:** `bayan` makes no outbound HTTP/network connections and collects no analytics or usage data.
- **Zero third-party dependencies:** Built strictly against the Go standard library (`CGO_ENABLED=0`), minimizing supply-chain attack surface.
- **No binary patching:** `bayan` never modifies `WindowsTerminal.exe`, target CLI executables, or user transcript files—transcript reading in `internal/agy` is strictly read-only.
- **Input validation:** Conversation IDs passed via CLI flags are validated against `^[a-zA-Z0-9_-]+$` (`agy.IsValidConversationID`) to prevent path traversal.
- **Verifiable releases:** Official GitHub Releases include a `checksums.txt` (SHA-256) file for all pre-built archives.

## Supported Versions

Security fixes are applied to the latest minor release on the `main` branch.

| Version | Supported |
| ------- | --------- |
| `1.0.x` | Yes       |
| `0.4.x` | Yes       |
| `< 0.4` | No        |

## Reporting a Vulnerability

If you discover a security vulnerability (for example, path traversal, terminal escape-sequence injection, or unsafe process spawning):

1. **Please do not open a public GitHub issue** with exploit details.
2. Report it privately using [GitHub Security Advisories](https://github.com/Mido191020/bayan/security/advisories/new) on this repository.
3. Include a clear description of the issue, steps to reproduce, and affected version/OS.

We aim to acknowledge reports within 72 hours and coordinate a fix and release promptly.
