//go:build windows

package pty

import (
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
)

// PE machine constants for architecture validation.
const (
	peMachineI386  uint16 = 0x014c
	peMachineAMD64 uint16 = 0x8664
	peMachineARM64 uint16 = 0xaa64
)

// SideBySideConPTYPaths returns the candidate paths for side-by-side conpty.dll
// and OpenConsole.exe next to the running executable.
func SideBySideConPTYPaths() (conptyDLL, openConsole string, err error) {
	exe, err := os.Executable()
	if err != nil {
		return "", "", err
	}
	dir := filepath.Dir(exe)
	return filepath.Join(dir, "conpty.dll"), filepath.Join(dir, "OpenConsole.exe"), nil
}

// ValidatePEArch checks that a Windows PE binary (DLL/EXE) matches the expected
// Go architecture ("amd64", "arm64", "386").
func ValidatePEArch(path string, expectedArch string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	var dosHeader [64]byte
	if _, err := f.ReadAt(dosHeader[:], 0); err != nil {
		return err
	}
	if dosHeader[0] != 'M' || dosHeader[1] != 'Z' {
		return errors.New("not a valid PE file (missing MZ)")
	}
	peOffset := int64(binary.LittleEndian.Uint32(dosHeader[60:64]))
	var peHeader [6]byte
	if _, err := f.ReadAt(peHeader[:], peOffset); err != nil {
		return err
	}
	if string(peHeader[:4]) != "PE\x00\x00" {
		return errors.New("not a valid PE file (missing PE signature)")
	}
	machine := binary.LittleEndian.Uint16(peHeader[4:6])
	var want uint16
	switch expectedArch {
	case "amd64":
		want = peMachineAMD64
	case "arm64":
		want = peMachineARM64
	case "386":
		want = peMachineI386
	default:
		return errors.New("unsupported architecture: " + expectedArch)
	}
	if machine != want {
		return errors.New("PE architecture mismatch")
	}
	return nil
}

// LoadSideBySideConPTY attempts to load a side-by-side conpty.dll if present
// and matching runtime.GOARCH. Returns nil, nil if not present.
func LoadSideBySideConPTY() (*syscall.LazyDLL, error) {
	dllPath, _, err := SideBySideConPTYPaths()
	if err != nil {
		return nil, err
	}
	if _, err := os.Stat(dllPath); os.IsNotExist(err) {
		return nil, nil
	}
	if err := ValidatePEArch(dllPath, runtime.GOARCH); err != nil {
		return nil, err
	}
	return syscall.NewLazyDLL(dllPath), nil
}
