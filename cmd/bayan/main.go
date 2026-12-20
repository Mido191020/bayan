package main

//go:generate rsrc -manifest bayan.exe.manifest -arch amd64 -o rsrc_windows_amd64.syso
//go:generate rsrc -manifest bayan.exe.manifest -arch arm64 -o rsrc_windows_arm64.syso

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"runtime/debug"
	"strings"
	"syscall"

	"github.com/Mido191020/bayan/internal/a11y"
	"github.com/Mido191020/bayan/internal/agy"
	"github.com/Mido191020/bayan/internal/bidi"
	"github.com/Mido191020/bayan/internal/pipeline"
	"github.com/Mido191020/bayan/internal/pty"
	"github.com/Mido191020/bayan/internal/term"
	"github.com/Mido191020/bayan/internal/termcap"
	"github.com/Mido191020/bayan/internal/tui"
	pkgbidi "github.com/Mido191020/bayan/pkg/bidi"
)

var version string

// GoReleaser sets version with -X. A plain go install embeds it in the module info.
func init() {
	if version != "" {
		return
	}
	version = "dev"
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		version = info.Main.Version
	}
}

func main() {
	term.InitConsole()

	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "--version", "-v", "version":
			fmt.Printf("bayan %s\n", version)
			return
		case "-h", "--help", "help":
			printUsage()
			return
		case "agy":
			runAGY(os.Args[2:])
			return
		case "run":
			runWrappedCmd(os.Args[2:])
			return
		case "watch":
			runWatch(os.Args[2:])
			return
		case "last":
			runLast(os.Args[2:])
			return
		case "render":
			runRender(os.Args[2:])
			return
		case "demo":
			runDemo(os.Args[2:])
			return
		case "init":
			runInit(os.Args[2:])
			return
		case "record":
			runRecord(os.Args[2:])
			return
		case "doctor":
			runDoctor(os.Args[2:])
			return
		default:
			if !strings.HasPrefix(os.Args[1], "-") {
				fmt.Fprintf(os.Stderr, "bayan: unknown subcommand %q\n\n", os.Args[1])
				printUsageTo(os.Stderr)
				os.Exit(2)
			}
		}
	}

	// Default invocation: if stdin is piped and no watch/conversation flags force TUI,
	// act as a clean PowerShell pipeline BiDi filter.
	if term.IsStdinPiped() && !hasWatchOnlyFlag(os.Args[1:]) {
		runRender(os.Args[1:])
		return
	}

	runWatch(os.Args[1:])
}

func hasWatchOnlyFlag(args []string) bool {
	for _, a := range args {
		if a == "-c" || a == "--conversation" || a == "--agy-dir" ||
			strings.HasPrefix(a, "-c=") || strings.HasPrefix(a, "--conversation=") || strings.HasPrefix(a, "--agy-dir=") {
			return true
		}
	}
	return false
}

func printUsage() {
	printUsageTo(os.Stdout)
}

func printUsageTo(w io.Writer) {
	fmt.Fprintf(w, `bayan %s — Single-Window ConPTY Arabic Fix, Live TUI & PowerShell Filter

Usage:
  bayan agy [agy args...]          Run agy IN PLACE inside a single PowerShell window (ConPTY + Ctrl+Y copy)
  bayan run <cmd> [args...]        Wrap any CLI tool in ConPTY Arabic BiDi + shaping
  bayan [watch flags]              Launch interactive live split-pane TUI (default)
  <cmd> | bayan [--width N]        Pipe PowerShell output through BiDi & Arabic shaper
  bayan last [flags]               Print latest AGY turn(s) cleanly in PowerShell
  bayan render [flags] [file|-]    Render a Markdown/text file or stdin with BiDi
  bayan demo [--width N]           Run the 6 mixed Arabic/SQL/Windows-path test cases
  bayan init pwsh                  Print PowerShell $PROFILE setup snippet
  bayan record [file|-]            Redact raw terminal capture for bug reports
  bayan doctor                     Diagnose Windows Terminal font, codepage, and ConPTY setup
  bayan --version                  Print version and exit

In-Place ConPTY Hotkeys (bayan agy / bayan run):
  Ctrl+Y                           Copy latest AGY response (100%% clean logical Markdown) to Clipboard

BiDi Mode & Accessibility Flags (agy, run, render, last, watch):
  --bidi-mode <auto|force|off>     Override BiDi mode (CLI > BAYAN_BIDI_MODE > passive auto)
  --accessible, --a11y             Raw logical passthrough for screen readers (NVDA / Narrator)

Watch Flags:
  -c, --conversation <id>          Watch a specific AGY conversation ID
  --agy-dir <path>                 Override AGY data directory
  --raw                            Start in raw logical mode (BiDi disabled)

Last Flags:
  -n <count>                       Number of recent turns to print (default 1)
  -c, --conversation <id>          Target conversation ID (defaults to active)
  --copy                           Copy untouched logical Markdown to Windows Clipboard
  --width <cols>                   Wrap width (default auto terminal width)
  --raw                            Disable BiDi shaping (raw logical text)
`, version)
}

func extractBidiFlags(args []string) (bidiMode string, accessible bool, rest []string) {
	rest = make([]string, 0, len(args))
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			rest = append(rest, args[i:]...)
			break
		}
		switch {
		case a == "--accessible" || a == "--a11y":
			accessible = true
		case strings.HasPrefix(a, "--accessible="):
			val := strings.TrimPrefix(a, "--accessible=")
			if val == "" || val == "1" || strings.EqualFold(val, "true") {
				accessible = true
			} else if val == "0" || strings.EqualFold(val, "false") {
				accessible = false
			} else {
				fmt.Fprintf(os.Stderr, "invalid --accessible value %q\n", val)
				os.Exit(2)
			}
		case strings.HasPrefix(a, "--a11y="):
			val := strings.TrimPrefix(a, "--a11y=")
			if val == "" || val == "1" || strings.EqualFold(val, "true") {
				accessible = true
			} else if val == "0" || strings.EqualFold(val, "false") {
				accessible = false
			} else {
				fmt.Fprintf(os.Stderr, "invalid --a11y value %q\n", val)
				os.Exit(2)
			}
		case a == "--bidi-mode":
			if i+1 >= len(args) {
				fmt.Fprintln(os.Stderr, "bayan: --bidi-mode requires a value (auto, force, or off)")
				os.Exit(2)
			}
			i++
			bidiMode = args[i]
		case strings.HasPrefix(a, "--bidi-mode="):
			bidiMode = strings.TrimPrefix(a, "--bidi-mode=")
		default:
			rest = append(rest, a)
		}
	}
	return bidiMode, accessible, rest
}

func resolveBidiOrExit(bidiMode string, accessible bool) termcap.Resolution {
	if bidiMode != "" {
		switch strings.ToLower(strings.TrimSpace(bidiMode)) {
		case "auto", "force", "off":
		default:
			fmt.Fprintf(os.Stderr, "bayan: invalid --bidi-mode %q (must be auto, force, or off)\n", bidiMode)
			os.Exit(2)
		}
	}
	if a11y.Detect(accessible).ScreenReaderActive {
		accessible = true
	}
	return termcap.Resolve(bidiMode, accessible)
}

func runAGY(args []string) {
	bidiMode, accessible, agyArgs := extractBidiFlags(args)
	res := resolveBidiOrExit(bidiMode, accessible)

	alreadyActive := pty.IsActiveSentinel()
	_ = os.Setenv(pty.ActiveEnvSentinel, "1")
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)

	cmdArgs := append([]string{"agy"}, agyArgs...)
	code, err := pty.RunWrappedWithOptions(ctx, cmdArgs, resolveAGYDir(""), pty.RunOptions{
		BidiTransform: res.Transform && !alreadyActive,
	})
	cancel()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error running wrapped agy: %v\n", err)
		if code == 0 {
			code = 1
		}
		os.Exit(code)
	}
	os.Exit(code)
}

func runWrappedCmd(args []string) {
	fs := flag.NewFlagSet("run", flag.ExitOnError)
	var (
		agyDir     string
		bidiMode   string
		accessible bool
	)
	fs.StringVar(&agyDir, "agy-dir", "", "Path to AGY data directory (used for Ctrl+Y lossless copy)")
	fs.StringVar(&bidiMode, "bidi-mode", "", "BiDi mode: auto, force, or off")
	fs.BoolVar(&accessible, "accessible", false, "Raw logical passthrough for screen readers")
	fs.BoolVar(&accessible, "a11y", false, "Alias for --accessible")
	_ = fs.Parse(args)

	res := resolveBidiOrExit(bidiMode, accessible)

	cmdArgs := fs.Args()
	if len(cmdArgs) == 0 {
		fmt.Fprintln(os.Stderr, "usage: bayan run [--bidi-mode=auto|force|off] [--accessible] [--agy-dir <dir>] <command> [args...]")
		os.Exit(1)
	}
	alreadyActive := pty.IsActiveSentinel()
	_ = os.Setenv(pty.ActiveEnvSentinel, "1")
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)

	code, err := pty.RunWrappedWithOptions(ctx, cmdArgs, resolveAGYDir(agyDir), pty.RunOptions{
		BidiTransform: res.Transform && !alreadyActive,
	})
	cancel()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error running %q: %v\n", cmdArgs[0], err)
		if code == 0 {
			code = 1
		}
		os.Exit(code)
	}
	os.Exit(code)
}

func runWatch(args []string) {
	fs := flag.NewFlagSet("watch", flag.ExitOnError)
	var (
		agyDir     string
		convID     string
		convShort  string
		raw        bool
		bidiMode   string
		accessible bool
	)
	fs.StringVar(&agyDir, "agy-dir", "", "Path to AGY data directory")
	fs.StringVar(&convID, "conversation", "", "Conversation ID")
	fs.StringVar(&convShort, "c", "", "Short alias for --conversation")
	fs.BoolVar(&raw, "raw", false, "Start with BiDi disabled")
	fs.StringVar(&bidiMode, "bidi-mode", "", "BiDi mode: auto, force, or off")
	fs.BoolVar(&accessible, "accessible", false, "Raw logical passthrough for screen readers")
	fs.BoolVar(&accessible, "a11y", false, "Alias for --accessible")
	_ = fs.Parse(args)

	res := resolveBidiOrExit(bidiMode, accessible)
	if !raw && !res.Transform {
		raw = true
	}

	if convID == "" {
		convID = convShort
	}
	if convID != "" && !agy.IsValidConversationID(convID) {
		fmt.Fprintf(os.Stderr, "error: invalid conversation id %q\n", convID)
		os.Exit(1)
	}
	agyDir = resolveAGYDir(agyDir)

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	if err := tui.Run(ctx, agyDir, convID, raw); err != nil {
		fmt.Fprintf(os.Stderr, "error running TUI: %v\n", err)
		os.Exit(1)
	}
}

func runLast(args []string) {
	fs := flag.NewFlagSet("last", flag.ExitOnError)
	var (
		agyDir     string
		convID     string
		convShort  string
		count      int
		width      int
		doCopy     bool
		raw        bool
		noColor    bool
		bidiMode   string
		accessible bool
	)
	fs.StringVar(&agyDir, "agy-dir", "", "Path to AGY data directory")
	fs.StringVar(&convID, "conversation", "", "Conversation ID")
	fs.StringVar(&convShort, "c", "", "Short alias for --conversation")
	fs.IntVar(&count, "n", 1, "Number of turns to display")
	fs.IntVar(&width, "width", 0, "Wrap width")
	fs.BoolVar(&doCopy, "copy", false, "Copy latest turn Markdown to Windows Clipboard")
	fs.BoolVar(&raw, "raw", false, "Disable BiDi shaping")
	fs.BoolVar(&noColor, "no-color", false, "Disable ANSI colors")
	fs.StringVar(&bidiMode, "bidi-mode", "", "BiDi mode: auto, force, or off")
	fs.BoolVar(&accessible, "accessible", false, "Raw logical passthrough for screen readers")
	fs.BoolVar(&accessible, "a11y", false, "Alias for --accessible")
	_ = fs.Parse(args)

	res := resolveBidiOrExit(bidiMode, accessible)
	if !raw && !res.Transform {
		raw = true
	}

	if convID == "" {
		convID = convShort
	}
	if convID != "" && !agy.IsValidConversationID(convID) {
		fmt.Fprintf(os.Stderr, "error: invalid conversation id %q\n", convID)
		os.Exit(2)
	}
	if count < 0 {
		fmt.Fprintf(os.Stderr, "error: invalid -n %d (must be >= 1)\n", count)
		os.Exit(2)
	}
	if count == 0 {
		count = 1
	}
	opts := buildRenderOpts(width, raw, noColor)
	agyDir = resolveAGYDir(agyDir)

	if convID == "" {
		_, activeID, err := agy.DiscoverSessions(agyDir, 1)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error discovering sessions: %v\n", err)
			os.Exit(1)
		}
		convID = activeID
	}
	if convID == "" {
		fmt.Fprintln(os.Stderr, "error: no AGY conversations found")
		os.Exit(1)
	}

	conv, err := agy.LoadConversation(agyDir, convID)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error loading conversation %s: %v\n", convID, err)
		os.Exit(1)
	}

	var nonEmpty []agy.TurnMessage
	for _, t := range conv.Turns {
		if strings.TrimSpace(t.RawContent) != "" {
			nonEmpty = append(nonEmpty, t)
		}
	}
	if len(nonEmpty) == 0 {
		fmt.Fprintln(os.Stderr, "No text turns in this conversation.")
		return
	}

	var selected []agy.TurnMessage
	if count == 1 {
		found := false
		for i := len(nonEmpty) - 1; i >= 0; i-- {
			if nonEmpty[i].Role == "assistant" {
				selected = []agy.TurnMessage{nonEmpty[i]}
				found = true
				break
			}
		}
		if !found {
			selected = []agy.TurnMessage{nonEmpty[len(nonEmpty)-1]}
		}
	} else {
		start := len(nonEmpty) - count
		if start < 0 {
			start = 0
		}
		selected = nonEmpty[start:]
	}

	for idx, t := range selected {
		if idx > 0 {
			fmt.Println()
		}
		if opts.Color {
			fmt.Printf("\x1b[38;5;244m─── %s (#%d) ───\x1b[0m\n", strings.ToUpper(t.Role), t.StepIndex)
		} else {
			fmt.Printf("--- %s (#%d) ---\n", strings.ToUpper(t.Role), t.StepIndex)
		}
		fmt.Println(bidi.RenderTerminalMarkdown(t.RawContent, opts))
	}

	if doCopy {
		latest := selected[len(selected)-1]
		for i := len(selected) - 1; i >= 0; i-- {
			if selected[i].Role == "assistant" {
				latest = selected[i]
				break
			}
		}
		if err := term.CopyToClipboard(latest.RawContent); err != nil {
			fmt.Fprintf(os.Stderr, "warning: clipboard copy failed: %v\n", err)
		} else {
			fmt.Fprintf(os.Stderr, "\n✓ Copied clean logical Markdown (step #%d) to Windows Clipboard.\n", latest.StepIndex)
		}
	}
}

func runRender(args []string) {
	fs := flag.NewFlagSet("render", flag.ExitOnError)
	var (
		width      int
		raw        bool
		noColor    bool
		bidiMode   string
		accessible bool
	)
	fs.IntVar(&width, "width", 0, "Wrap width")
	fs.BoolVar(&raw, "raw", false, "Disable BiDi shaping")
	fs.BoolVar(&noColor, "no-color", false, "Disable ANSI colors")
	fs.StringVar(&bidiMode, "bidi-mode", "", "BiDi mode: auto, force, or off")
	fs.BoolVar(&accessible, "accessible", false, "Raw logical passthrough for screen readers")
	fs.BoolVar(&accessible, "a11y", false, "Alias for --accessible")
	_ = fs.Parse(args)

	res := resolveBidiOrExit(bidiMode, accessible)
	if !raw && !res.Transform {
		raw = true
	}
	opts := buildRenderOpts(width, raw, noColor)

	var rawBytes []byte
	var err error
	target := "-"
	if fs.NArg() > 0 {
		target = fs.Arg(0)
	}

	const maxRenderBytes = 32 * 1024 * 1024
	if target == "-" {
		rawBytes, err = io.ReadAll(io.LimitReader(os.Stdin, maxRenderBytes+1))
		if err == nil && len(rawBytes) > maxRenderBytes {
			fmt.Fprintf(os.Stderr, "error: stdin exceeds %d MiB limit\n", maxRenderBytes/(1024*1024))
			os.Exit(2)
		}
	} else {
		f, openErr := os.Open(target)
		if openErr != nil {
			fmt.Fprintf(os.Stderr, "error reading input: %v\n", openErr)
			os.Exit(1)
		}
		rawBytes, err = io.ReadAll(io.LimitReader(f, maxRenderBytes+1))
		_ = f.Close()
		if err == nil && len(rawBytes) > maxRenderBytes {
			fmt.Fprintf(os.Stderr, "error: file %q exceeds %d MiB limit\n", target, maxRenderBytes/(1024*1024))
			os.Exit(2)
		}
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "error reading input: %v\n", err)
		os.Exit(1)
	}

	text := strings.TrimPrefix(string(rawBytes), "\uFEFF")
	text = strings.ReplaceAll(text, "\r\n", "\n")
	if target == "-" {
		if text == "" {
			return
		}
		lines := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
		for _, line := range lines {
			fmt.Println(renderPipeLine(line, opts))
		}
		return
	}
	out := bidi.RenderTerminalMarkdown(text, opts)
	fmt.Println(out)
}

func runDemo(args []string) {
	fs := flag.NewFlagSet("demo", flag.ExitOnError)
	var (
		width   int
		noColor bool
	)
	fs.IntVar(&width, "width", 0, "Wrap width")
	fs.BoolVar(&noColor, "no-color", false, "Disable ANSI colors")
	_ = fs.Parse(args)

	opts := buildRenderOpts(width, false, noColor)

	samples := []string{
		"1. مرحبا بك، هذا اختبار لعرض اللغة العربية داخل التيرمنال.",
		"2. تم تحديث الملف Daily_Progress_Log.md بنجاح.",
		"3. نفّذ git status وبعدها راجع النتيجة.",
		"4. التاريخ: 2026-11-25 — مدة الدراسة: 2.0 ساعة.",
		`5. المسار: C:\Users\dev\Projects\my-project-os`,
		"6. استخدم FILTER (WHERE ...) مع COUNT(*) حسب المطلوب.",
	}

	md := "## بيان · bayan — Terminal Arabic + Mixed BiDi Verification\n\n" +
		strings.Join(samples, "\n\n") +
		"\n\n```sql\nSELECT COUNT(*) FILTER (WHERE guestcost >= 10) AS expensive_count\nFROM cd.facilities;\n```"

	fmt.Println(bidi.RenderTerminalMarkdown(md, opts))
}

func runInit(args []string) {
	shell := "pwsh"
	if len(args) > 0 {
		shell = strings.ToLower(strings.TrimSpace(args[0]))
	}
	if shell != "pwsh" && shell != "powershell" {
		fmt.Fprintf(os.Stderr, "unsupported shell %q (supported: pwsh, powershell)\n", shell)
		os.Exit(1)
	}

	exePath, err := os.Executable()
	if err != nil || exePath == "" {
		exePath = "bayan.exe"
	} else {
		exePath = filepath.Clean(exePath)
	}

	psQuoted := "'" + strings.ReplaceAll(exePath, "'", "''") + "'"
	fmt.Printf(`# === bayan PowerShell Integration (add to your $PROFILE) ===
[Console]::InputEncoding  = [System.Text.UTF8Encoding]::new($false)
[Console]::OutputEncoding = [System.Text.UTF8Encoding]::new($false)
$OutputEncoding           = [System.Text.UTF8Encoding]::new($false)

function bayan { & %s @args }
function agy-rtl { & %s agy @args }
# Optional: wrap 'agy' itself automatically in single-window ConPTY RTL mode:
# function agy { & %s agy @args }
function Out-Bayan { $input | Out-String | & %s render - }
Set-Alias -Name bay -Value Out-Bayan
# ============================================================
`, psQuoted, psQuoted, psQuoted, psQuoted)
}

func resolveAGYDir(override string) string {
	if override != "" {
		return override
	}
	dir, err := agy.DefaultDir()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error resolving home directory: %v\n", err)
		os.Exit(1)
	}
	return dir
}

func renderPipeLine(line string, opts bidi.Options) string {
	if opts.DisableBiDi {
		return bidi.RenderTerminalMarkdown(line, opts)
	}
	if bidi.IsAlreadyTerminalShaped(line) {
		return line
	}
	styled, styles, links := pipeline.ParseStyledLine(line)
	if len(styled) == 0 {
		return ""
	}
	return pipeline.ProcessStyledLine(styled, styles, pkgbidi.Options{
		IsolateTech: true,
		UseBarriers: true,
	}, links)
}

func buildRenderOpts(widthFlag int, raw, noColor bool) bidi.Options {
	if widthFlag < 0 {
		fmt.Fprintf(os.Stderr, "error: invalid --width %d (must be >= 0)\n", widthFlag)
		os.Exit(2)
	}
	w := widthFlag
	if w <= 0 {
		cols, _ := term.TerminalSize()
		w = cols - 2
		if w > 110 {
			w = 110
		}
		if w < 40 {
			w = 40
		}
	}

	useColor := !noColor
	if useColor {
		if fi, err := os.Stdout.Stat(); err == nil && (fi.Mode()&os.ModeCharDevice) == 0 {
			useColor = false
		}
	}

	return bidi.Options{
		Width:       w,
		Color:       useColor,
		RightAlign:  true,
		DisableBiDi: raw,
	}
}
