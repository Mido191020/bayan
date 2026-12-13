//go:build windows

package pty

import (
	"fmt"
	"syscall"
	"unsafe"
)

const (
	jobObjectExtendedLimitInformation = 9
	jobObjectLimitKillOnJobClose      = 0x00002000
	createSuspended                   = 0x00000004
)

var (
	procCreateJobObjectW         = k32.NewProc("CreateJobObjectW")
	procSetInformationJobObject  = k32.NewProc("SetInformationJobObject")
	procAssignProcessToJobObject = k32.NewProc("AssignProcessToJobObject")
)

func createKillOnCloseJob() (syscall.Handle, error) {
	h, _, err := procCreateJobObjectW.Call(0, 0)
	if h == 0 {
		return 0, fmt.Errorf("CreateJobObjectW: %w", err)
	}
	hJob := syscall.Handle(h)

	var info winJobExtLimits
	info.BasicLimitInformation.LimitFlags = jobObjectLimitKillOnJobClose

	ok, _, setErr := procSetInformationJobObject.Call(
		uintptr(hJob),
		jobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&info)),
		unsafe.Sizeof(info),
	)
	if ok == 0 {
		_ = syscall.CloseHandle(hJob)
		return 0, fmt.Errorf("SetInformationJobObject: %w", setErr)
	}
	return hJob, nil
}

func assignProcessToJob(hJob, hProc syscall.Handle) error {
	ok, _, err := procAssignProcessToJobObject.Call(uintptr(hJob), uintptr(hProc))
	if ok == 0 {
		return fmt.Errorf("AssignProcessToJobObject: %w", err)
	}
	return nil
}

func closeJobObject(hJob syscall.Handle) error {
	if hJob == 0 || hJob == syscall.InvalidHandle {
		return nil
	}
	return syscall.CloseHandle(hJob)
}
