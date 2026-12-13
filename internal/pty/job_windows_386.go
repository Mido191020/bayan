//go:build windows && 386

package pty

import "unsafe"

type winJobBasicLimits struct {
	PerProcessUserTimeLimit int64
	PerJobUserTimeLimit     int64
	LimitFlags              uint32
	MinimumWorkingSetSize   uintptr
	MaximumWorkingSetSize   uintptr
	ActiveProcessLimit      uint32
	Affinity                uintptr
	PriorityClass           uint32
	SchedulingClass         uint32
	pad386                  uint32 // Align IO_COUNTERS (ULONGLONG) to 8-byte boundary per MSVC/winnt.h
}

type winJobExtLimits struct {
	BasicLimitInformation winJobBasicLimits
	IoInfo                [6]uint64
	ProcessMemoryLimit    uintptr
	JobMemoryLimit        uintptr
	PeakProcessMemoryUsed uintptr
	PeakJobMemoryUsed     uintptr
}

var _ [112]byte = [unsafe.Sizeof(winJobExtLimits{})]byte{}
