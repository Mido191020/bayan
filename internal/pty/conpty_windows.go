//go:build windows

package pty

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"github.com/Mido191020/bayan/internal/agy"
	"github.com/Mido191020/bayan/internal/bidi"
	"github.com/Mido191020/bayan/internal/term"
)

var (
	k32 = syscall.NewLazyDLL("kernel32.dll")

	procCreatePseudoConsole               = k32.NewProc("CreatePseudoConsole")
	procResizePseudoConsole               = k32.NewProc("ResizePseudoConsole")
	procClosePseudoConsole                = k32.NewProc("ClosePseudoConsole")
	procReleasePseudoConsole              = k32.NewProc("ReleasePseudoConsole")
	procInitializeProcThreadAttributeList = k32.NewProc("InitializeProcThreadAttributeList")
	procUpdateProcThreadAttribute         = k32.NewProc("UpdateProcThreadAttribute")
	procDeleteProcThreadAttributeList     = k32.NewProc("DeleteProcThreadAttributeList")
	procCreateProcessW                    = k32.NewProc("CreateProcessW")
	procResumeThread                      = k32.NewProc("ResumeThread")
	procCancelIoEx                        = k32.NewProc("CancelIoEx")
	procGetStdHandle                      = k32.NewProc("GetStdHandle")
	procGetConsoleMode                    = k32.NewProc("GetConsoleMode")
	procSetConsoleMode                    = k32.NewProc("SetConsoleMode")
	procWaitForSingleObject               = k32.NewProc("WaitForSingleObject")
)

func hasReleasePseudoConsole() bool {
	return procReleasePseudoConsole.Find() == nil
}

const (
	procThreadAttributePseudoConsole = 0x00020016
	extendedStartupInfoPresent       = 0x00080000

	stdInputHandle  = ^uintptr(9)  // -10
	stdOutputHandle = ^uintptr(10) // -11

	enableWindowInput               = 0x0008
	enableExtendedFlags             = 0x0080
	enableVirtualTerminalInput      = 0x0200
	enableVirtualTerminalProcessing = 0x0004
	disableNewlineAutoReturn        = 0x0008
)

type startupInfoEx struct {
	StartupInfo   syscall.StartupInfo
	AttributeList unsafe.Pointer
}

// RunOptions configures ConPTY wrapping and BiDi filtering behavior.
type RunOptions struct {
	BidiTransform bool
}

// RunWrappedWithOptions executes cmdArgs inside a Windows ConPTY pseudo-console
// with explicit RunOptions.
func RunWrappedWithOptions(ctx context.Context, cmdArgs []string, agyDir string, opts RunOptions) (int, error) {
	return runWithIOOptions(ctx, cmdArgs, agyDir, os.Stdin, os.Stdout, true, opts)
}

// RunWithIO executes cmdArgs inside ConPTY using caller-supplied I/O streams.
// When useHostConsole is true, host console modes are switched to VT pass-through
// and Ctrl+Y triggers lossless logical Markdown copy from agyDir.
func RunWithIO(
	ctx context.Context,
	cmdArgs []string,
	agyDir string,
	stdin io.Reader,
	stdout io.Writer,
	useHostConsole bool,
) (int, error) {
	return runWithIOOptions(ctx, cmdArgs, agyDir, stdin, stdout, useHostConsole, RunOptions{BidiTransform: true})
}

func runWithIOOptions(
	ctx context.Context,
	cmdArgs []string,
	agyDir string,
	stdin io.Reader,
	stdout io.Writer,
	useHostConsole bool,
	opts RunOptions,
) (int, error) {
	if len(cmdArgs) == 0 {
		return 1, fmt.Errorf("missing command to run")
	}

	exePath, err := exec.LookPath(cmdArgs[0])
	if err != nil {
		return 1, fmt.Errorf("find %q: %w", cmdArgs[0], err)
	}

	lowerExe := strings.ToLower(exePath)
	isBatch := strings.HasSuffix(lowerExe, ".bat") || strings.HasSuffix(lowerExe, ".cmd")

	var argParts []string
	argParts = append(argParts, syscall.EscapeArg(exePath))
	for _, a := range cmdArgs[1:] {
		if isBatch && strings.ContainsAny(a, "&|<>^%!\r\n") {
			return 1, fmt.Errorf("unsafe cmd.exe metacharacter in argument for batch target %q", exePath)
		}
		argParts = append(argParts, syscall.EscapeArg(a))
	}
	appNamePtr, err := syscall.UTF16PtrFromString(exePath)
	if err != nil {
		return 1, fmt.Errorf("encode executable path: %w", err)
	}
	cmdLinePtr, err := syscall.UTF16PtrFromString(strings.Join(argParts, " "))
	if err != nil {
		return 1, fmt.Errorf("encode command line: %w", err)
	}

	cols, rows := term.TerminalSize()
	if cols < 40 {
		cols = 100
	}
	if rows < 10 {
		rows = 30
	}

	var hInRead, hInWrite syscall.Handle
	if err := syscall.CreatePipe(&hInRead, &hInWrite, nil, 0); err != nil {
		return 1, fmt.Errorf("create input pipe: %w", err)
	}
	var hOutRead, hOutWrite syscall.Handle
	if err := syscall.CreatePipe(&hOutRead, &hOutWrite, nil, 0); err != nil {
		_ = syscall.CloseHandle(hInRead)
		_ = syscall.CloseHandle(hInWrite)
		return 1, fmt.Errorf("create output pipe: %w", err)
	}

	var hPC uintptr
	r, _, ptyErr := procCreatePseudoConsole.Call(
		packCoord(cols, rows),
		uintptr(hInRead),
		uintptr(hOutWrite),
		0,
		uintptr(unsafe.Pointer(&hPC)),
	)
	if r != 0 || hPC == 0 {
		_ = syscall.CloseHandle(hInRead)
		_ = syscall.CloseHandle(hInWrite)
		_ = syscall.CloseHandle(hOutRead)
		_ = syscall.CloseHandle(hOutWrite)
		return 1, fmt.Errorf("CreatePseudoConsole failed (hr=0x%x): %v", uint32(r), ptyErr)
	}

	// Child owns these pipe ends via ConPTY; close parent's duplicates now.
	_ = syscall.CloseHandle(hInRead)
	_ = syscall.CloseHandle(hOutWrite)

	var attrSize uintptr
	_, _, _ = procInitializeProcThreadAttributeList.Call(0, 1, 0, uintptr(unsafe.Pointer(&attrSize)))
	if attrSize == 0 {
		_, _, _ = procClosePseudoConsole.Call(hPC)
		_ = syscall.CloseHandle(hInWrite)
		_ = syscall.CloseHandle(hOutRead)
		return 1, fmt.Errorf("InitializeProcThreadAttributeList: failed to query attribute buffer size")
	}
	attrBuf := make([]byte, attrSize)
	if ok, _, err := procInitializeProcThreadAttributeList.Call(
		uintptr(unsafe.Pointer(&attrBuf[0])),
		1,
		0,
		uintptr(unsafe.Pointer(&attrSize)),
	); ok == 0 {
		_, _, _ = procClosePseudoConsole.Call(hPC)
		_ = syscall.CloseHandle(hInWrite)
		_ = syscall.CloseHandle(hOutRead)
		return 1, fmt.Errorf("InitializeProcThreadAttributeList: %w", err)
	}
	defer func() {
		_, _, _ = procDeleteProcThreadAttributeList.Call(uintptr(unsafe.Pointer(&attrBuf[0])))
		runtime.KeepAlive(attrBuf)
	}()

	if ok, _, err := procUpdateProcThreadAttribute.Call(
		uintptr(unsafe.Pointer(&attrBuf[0])),
		0,
		procThreadAttributePseudoConsole,
		hPC,
		unsafe.Sizeof(hPC),
		0,
		0,
	); ok == 0 {
		_, _, _ = procClosePseudoConsole.Call(hPC)
		_ = syscall.CloseHandle(hInWrite)
		_ = syscall.CloseHandle(hOutRead)
		return 1, fmt.Errorf("UpdateProcThreadAttribute: %w", err)
	}

	hJob, jobErr := createKillOnCloseJob()
	if jobErr != nil {
		_, _, _ = procClosePseudoConsole.Call(hPC)
		_ = syscall.CloseHandle(hInWrite)
		_ = syscall.CloseHandle(hOutRead)
		return 1, jobErr
	}
	var jobClosed atomic.Bool
	closeJobOnce := func() {
		if jobClosed.CompareAndSwap(false, true) {
			_ = closeJobObject(hJob)
		}
	}
	defer closeJobOnce()

	var siEx startupInfoEx
	siEx.StartupInfo.Cb = uint32(unsafe.Sizeof(siEx))
	siEx.StartupInfo.Flags = syscall.STARTF_USESTDHANDLES
	siEx.AttributeList = unsafe.Pointer(&attrBuf[0])

	var pi syscall.ProcessInformation
	ok, _, procErr := procCreateProcessW.Call(
		uintptr(unsafe.Pointer(appNamePtr)),
		uintptr(unsafe.Pointer(cmdLinePtr)),
		0,
		0,
		0,
		extendedStartupInfoPresent|createSuspended,
		0,
		0,
		uintptr(unsafe.Pointer(&siEx)),
		uintptr(unsafe.Pointer(&pi)),
	)
	runtime.KeepAlive(appNamePtr)
	runtime.KeepAlive(attrBuf)
	runtime.KeepAlive(cmdLinePtr)

	if ok == 0 {
		_, _, _ = procClosePseudoConsole.Call(hPC)
		_ = syscall.CloseHandle(hInWrite)
		_ = syscall.CloseHandle(hOutRead)
		return 1, fmt.Errorf("CreateProcessW(%s): %w", exePath, procErr)
	}
	if err := assignProcessToJob(hJob, pi.Process); err != nil {
		_ = syscall.TerminateProcess(pi.Process, 1)
		_ = syscall.CloseHandle(pi.Thread)
		_ = syscall.CloseHandle(pi.Process)
		_, _, _ = procClosePseudoConsole.Call(hPC)
		_ = syscall.CloseHandle(hInWrite)
		_ = syscall.CloseHandle(hOutRead)
		return 1, err
	}
	_, _, _ = procResumeThread.Call(uintptr(pi.Thread))
	_ = syscall.CloseHandle(pi.Thread)
	defer syscall.CloseHandle(pi.Process)

	if hasReleasePseudoConsole() {
		_, _, _ = procReleasePseudoConsole.Call(hPC)
	}

	if useHostConsole {
		restoreConsole := setupHostConsoleModes()
		defer restoreConsole()
	}

	outFile := os.NewFile(uintptr(hOutRead), "conpty-out")
	inFile := os.NewFile(uintptr(hInWrite), "conpty-in")

	filter := bidi.NewStreamFilter(cols, stdout)
	if !opts.BidiTransform {
		filter.SetPassthrough(true)
	}

	chunkCh := make(chan []byte, 64)
	go func() {
		buf := make([]byte, 8192)
		for {
			n, readErr := outFile.Read(buf)
			if n > 0 {
				cp := make([]byte, n)
				copy(cp, buf[:n])
				chunkCh <- cp
			}
			if readErr != nil {
				close(chunkCh)
				return
			}
		}
	}()

	outDone := make(chan struct{})
	go func() {
		defer close(outDone)
		idleTimer := time.NewTimer(time.Hour)
		idleTimer.Stop()
		defer idleTimer.Stop()

		for {
			select {
			case chunk, more := <-chunkCh:
				if !more {
					_ = filter.FlushPartial(true)
					return
				}
				_, _ = filter.Write(chunk)
				if !idleTimer.Stop() {
					select {
					case <-idleTimer.C:
					default:
					}
				}
				idleTimer.Reset(8 * time.Millisecond)

			case <-idleTimer.C:
				_ = filter.Tick(time.Now())
				_ = filter.FlushPartial(false)
				if filter.HasPendingWork() {
					idleTimer.Reset(8 * time.Millisecond)
				}
			}
		}
	}()

	var auxWG sync.WaitGroup
	stopCh := make(chan struct{})
	if useHostConsole && stdin != nil {
		auxWG.Add(1)
		go func() {
			defer auxWG.Done()
			forwardHostStdin(stopCh, inFile, filter, agyDir, &auxWG)
		}()
	} else if stdin != nil {
		go func() {
			if f, ok := stdin.(*os.File); ok {
				go func() {
					<-stopCh
					_, _, _ = procCancelIoEx.Call(f.Fd(), 0)
				}()
			}
			_, _ = io.Copy(inFile, stdin)
		}()
	}

	if useHostConsole {
		auxWG.Add(1)
		go func() {
			defer auxWG.Done()
			watchTerminalResize(stopCh, hPC, filter, cols, rows)
		}()
	}

	// Wait for child process exit or caller context cancellation.
	waitDone := make(chan uint32, 1)
	go func() {
		_, _ = syscall.WaitForSingleObject(pi.Process, syscall.INFINITE)
		var code uint32
		_ = syscall.GetExitCodeProcess(pi.Process, &code)
		waitDone <- code
	}()

	var exitCode uint32
	select {
	case exitCode = <-waitDone:
	case <-ctx.Done():
		_ = syscall.TerminateProcess(pi.Process, 1)
		exitCode = <-waitDone
	}

	close(stopCh)
	_ = inFile.Close()
	// Terminate any surviving grandchild processes in the Job Object before
	// waiting on ClosePseudoConsole / outDone so inherited pipe handles cannot hang teardown.
	closeJobOnce()
	auxDone := make(chan struct{})
	go func() {
		auxWG.Wait()
		close(auxDone)
	}()
	select {
	case <-auxDone:
	case <-time.After(1 * time.Second):
	}
	// Call ClosePseudoConsole on a separate goroutine from the outR drainer so
	// pre-Win11 24H2 builds cannot deadlock while flushing the output pipe.
	closeDone := make(chan struct{})
	go func() {
		_, _, _ = procClosePseudoConsole.Call(hPC)
		close(closeDone)
	}()

	select {
	case <-closeDone:
	case <-time.After(2 * time.Second):
	}

	select {
	case <-outDone:
	case <-time.After(2 * time.Second):
		_, _, _ = procCancelIoEx.Call(uintptr(hOutRead), 0)
		_ = outFile.Close()
		<-outDone
		return int(exitCode), nil
	}
	_ = outFile.Close()

	return int(exitCode), nil
}

func packCoord(cols, rows int) uintptr {
	return uintptr(uint16(cols)) | (uintptr(uint16(rows)) << 16)
}

func setupHostConsoleModes() func() {
	hIn, _, _ := procGetStdHandle.Call(stdInputHandle)
	hOut, _, _ := procGetStdHandle.Call(stdOutputHandle)

	var origIn, origOut uint32
	var hasIn, hasOut bool

	if hIn != 0 && hIn != uintptr(syscall.InvalidHandle) {
		if r, _, _ := procGetConsoleMode.Call(hIn, uintptr(unsafe.Pointer(&origIn))); r != 0 {
			hasIn = true
			newIn := uint32(enableVirtualTerminalInput | enableWindowInput | enableExtendedFlags)
			_, _, _ = procSetConsoleMode.Call(hIn, uintptr(newIn))
		}
	}
	if hOut != 0 && hOut != uintptr(syscall.InvalidHandle) {
		if r, _, _ := procGetConsoleMode.Call(hOut, uintptr(unsafe.Pointer(&origOut))); r != 0 {
			hasOut = true
			newOut := origOut | enableVirtualTerminalProcessing | disableNewlineAutoReturn
			_, _, _ = procSetConsoleMode.Call(hOut, uintptr(newOut))
		}
	}

	return func() {
		if hasIn {
			_, _, _ = procSetConsoleMode.Call(hIn, uintptr(origIn))
		}
		if hasOut {
			_, _, _ = procSetConsoleMode.Call(hOut, uintptr(origOut))
		}
	}
}

func forwardHostStdin(stopCh <-chan struct{}, dst *os.File, filter *bidi.StreamFilter, agyDir string, auxWG *sync.WaitGroup) {
	hIn, _, _ := procGetStdHandle.Call(stdInputHandle)
	var mode uint32
	isConsole := hIn != 0 && hIn != uintptr(syscall.InvalidHandle) && func() bool {
		r, _, _ := procGetConsoleMode.Call(hIn, uintptr(unsafe.Pointer(&mode)))
		return r != 0
	}()
	if hIn != 0 && hIn != uintptr(syscall.InvalidHandle) {
		go func() {
			<-stopCh
			_, _, _ = procCancelIoEx.Call(hIn, 0)
		}()
	}

	var copyInFlight atomic.Bool
	buf := make([]byte, 4096)
	for {
		select {
		case <-stopCh:
			return
		default:
		}

		if isConsole {
			waitRes, _, _ := procWaitForSingleObject.Call(hIn, 50)
			if waitRes != 0 {
				continue
			}
		}

		n, err := os.Stdin.Read(buf)
		if n > 0 {
			chunk := buf[:n]
			if containsCtrlY(chunk) {
				if copyInFlight.CompareAndSwap(false, true) {
					auxWG.Add(1)
					go func() {
						defer auxWG.Done()
						defer copyInFlight.Store(false)
						copyLatestAssistantToClipboard(agyDir, filter)
					}()
				}
				chunk = stripCtrlY(chunk)
			}
			if len(chunk) > 0 {
				if _, wErr := dst.Write(chunk); wErr != nil {
					return
				}
			}
		}
		if err != nil {
			return
		}
	}
}

func containsCtrlY(b []byte) bool {
	for i := 0; i < len(b); i++ {
		if _, ok := matchCtrlYSeq(b, i); ok {
			return true
		}
	}
	return false
}

func stripCtrlY(b []byte) []byte {
	out := make([]byte, 0, len(b))
	for i := 0; i < len(b); {
		if end, ok := matchCtrlYSeq(b, i); ok {
			i = end
			continue
		}
		out = append(out, b[i])
		i++
	}
	return out
}

// matchCtrlYSeq matches layout-independent Ctrl+Y in:
//  1. Legacy VT: raw 0x19
//  2. Windows Terminal win32-input-mode: CSI Vk;Sc;Uc;Kd;Cs;Rc_ (Vk=89, Kd=1, Ctrl & !AltGr)
//  3. Kitty CSI u: CSI code[:shifted[:base]];mod u (Ctrl & !Alt, base=121 or code=121)
func matchCtrlYSeq(b []byte, i int) (int, bool) {
	if b[i] == 0x19 {
		return i + 1, true
	}
	if i+2 >= len(b) || b[i] != 0x1b || b[i+1] != '[' {
		return 0, false
	}

	// Scan CSI parameters up to final byte (0x40..0x7E)
	j := i + 2
	for j < len(b) && b[j] >= 0x20 && b[j] <= 0x3F {
		j++
	}
	if j >= len(b) {
		return 0, false
	}
	final := b[j]
	params := string(b[i+2 : j])

	switch final {
	case '_': // win32-input-mode: Vk;Sc;Uc;Kd;Cs;Rc
		parts := strings.Split(params, ";")
		if len(parts) < 5 {
			return 0, false
		}
		vk, err1 := strconv.Atoi(parts[0])
		kd := 0
		if parts[3] != "" {
			kd, _ = strconv.Atoi(parts[3])
		}
		cs := 0
		if parts[4] != "" {
			cs, _ = strconv.Atoi(parts[4])
		}
		if err1 == nil && term.IsCtrlYWin32KeyEvent(uint32(kd), uint16(vk), uint32(cs)) {
			return j + 1, true
		}

	case 'u': // Kitty CSI u: code[:shifted[:base]];mod
		parts := strings.Split(params, ";")
		if len(parts) < 2 {
			return 0, false
		}
		mod, errMod := strconv.Atoi(parts[1])
		if errMod != nil || mod < 1 {
			return 0, false
		}
		m := mod - 1
		hasCtrl := (m & 4) != 0
		hasAlt := (m & 2) != 0
		if !hasCtrl || hasAlt {
			return 0, false
		}
		sub := strings.Split(parts[0], ":")
		code, _ := strconv.Atoi(sub[0])
		base := 0
		if len(sub) >= 3 && sub[2] != "" {
			base, _ = strconv.Atoi(sub[2])
		}
		if base == 121 || (base == 0 && code == 121) {
			return j + 1, true
		}
	}
	return 0, false
}

func copyLatestAssistantToClipboard(agyDir string, filter *bidi.StreamFilter) {
	if agyDir == "" {
		return
	}
	_, activeID, err := agy.DiscoverSessions(agyDir, 1)
	if err != nil || activeID == "" {
		return
	}
	conv, err := agy.LoadConversation(agyDir, activeID)
	if err != nil {
		return
	}
	for i := len(conv.Turns) - 1; i >= 0; i-- {
		if conv.Turns[i].Role == "assistant" && strings.TrimSpace(conv.Turns[i].RawContent) != "" {
			if err := term.CopyToClipboard(conv.Turns[i].RawContent); err == nil {
				_ = filter.WriteRaw("\x1b]0;✓ bayan: Copied clean logical Markdown to Clipboard!\x07")
			}
			return
		}
	}
}

func watchTerminalResize(stopCh <-chan struct{}, hPC uintptr, filter *bidi.StreamFilter, initCols, initRows int) {
	cols, rows := initCols, initRows
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-stopCh:
			return
		case <-ticker.C:
			nc, nr := term.TerminalSize()
			if nc <= 0 || nr <= 0 {
				continue
			}
			if nc != cols || nr != rows {
				cols, rows = nc, nr
				_, _, _ = procResizePseudoConsole.Call(hPC, packCoord(cols, rows))
				filter.SetWidth(cols)
			}
		}
	}
}
