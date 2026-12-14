//go:build windows

package a11y

import (
	"strings"
	"syscall"
	"unsafe"
)

const (
	spiGetScreenReader = 0x0046
	spiGetHighContrast = 0x0042
	th32csSnapProcess  = 0x00000002
	hcfHighContrastOn  = 0x00000001
)

var (
	user32               = syscall.NewLazyDLL("user32.dll")
	procSystemParamsInfo = user32.NewProc("SystemParametersInfoW")
	kernel32             = syscall.NewLazyDLL("kernel32.dll")
	procCreateSnap       = kernel32.NewProc("CreateToolhelp32Snapshot")
	procProcessFirst     = kernel32.NewProc("Process32FirstW")
	procProcessNext      = kernel32.NewProc("Process32NextW")
)

type highContrastW struct {
	cbSize            uint32
	dwFlags           uint32
	lpszDefaultScheme uintptr
}

type processEntry32W struct {
	dwSize              uint32
	cntUsage            uint32
	th32ProcessID       uint32
	th32DefaultHeapID   uintptr
	th32ModuleID        uint32
	cntThreads          uint32
	th32ParentProcessID uint32
	pcPriClassBase      int32
	dwFlags             uint32
	szExeFile           [260]uint16
}

func detectPlatform(st *Status) {
	if st == nil {
		return
	}
	if !st.ScreenReaderActive {
		var srActive uint32
		r, _, _ := procSystemParamsInfo.Call(
			uintptr(spiGetScreenReader),
			0,
			uintptr(unsafe.Pointer(&srActive)),
			0,
		)
		if r != 0 && srActive != 0 {
			st.ScreenReaderActive = true
			st.Source = "SPI_GETSCREENREADER"
		}
	}

	if !st.ScreenReaderActive {
		if srName := detectScreenReaderProcess(); srName != "" {
			st.ScreenReaderActive = true
			st.Source = srName
		}
	}

	var hc highContrastW
	hc.cbSize = uint32(unsafe.Sizeof(hc))
	r, _, _ := procSystemParamsInfo.Call(
		uintptr(spiGetHighContrast),
		uintptr(hc.cbSize),
		uintptr(unsafe.Pointer(&hc)),
		0,
	)
	if r != 0 && (hc.dwFlags&hcfHighContrastOn) != 0 {
		st.HighContrast = true
	}
}

func detectScreenReaderProcess() string {
	snap, _, _ := procCreateSnap.Call(th32csSnapProcess, 0)
	if snap == uintptr(syscall.InvalidHandle) || snap == 0 {
		return ""
	}
	defer syscall.CloseHandle(syscall.Handle(snap))

	var pe processEntry32W
	pe.dwSize = uint32(unsafe.Sizeof(pe))
	r, _, _ := procProcessFirst.Call(snap, uintptr(unsafe.Pointer(&pe)))
	for r != 0 {
		name := syscall.UTF16ToString(pe.szExeFile[:])
		switch {
		case strings.EqualFold(name, "Narrator.exe"):
			return "Narrator.exe"
		case strings.EqualFold(name, "nvda.exe"):
			return "nvda.exe"
		case strings.EqualFold(name, "jfw.exe"):
			return "jfw.exe"
		}
		r, _, _ = procProcessNext.Call(snap, uintptr(unsafe.Pointer(&pe)))
	}
	return ""
}
