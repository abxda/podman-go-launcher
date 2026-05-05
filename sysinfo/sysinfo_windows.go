//go:build windows

package sysinfo

import (
	"fmt"
	"syscall"
	"unsafe"
)

// memoryStatusEx replica la estructura MEMORYSTATUSEX de WinAPI.
// https://learn.microsoft.com/windows/win32/api/sysinfoapi/ns-sysinfoapi-memorystatusex
type memoryStatusEx struct {
	Length               uint32
	MemoryLoad           uint32
	TotalPhys            uint64
	AvailPhys            uint64
	TotalPageFile        uint64
	AvailPageFile        uint64
	TotalVirtual         uint64
	AvailVirtual         uint64
	AvailExtendedVirtual uint64
}

var (
	kernel32                 = syscall.NewLazyDLL("kernel32.dll")
	procGlobalMemoryStatusEx = kernel32.NewProc("GlobalMemoryStatusEx")
)

// Memory invoca GlobalMemoryStatusEx vía syscall directo. No requiere
// dependencias externas más allá del runtime de Go.
func Memory() (HostMemory, error) {
	var ms memoryStatusEx
	ms.Length = uint32(unsafe.Sizeof(ms))
	ret, _, callErr := procGlobalMemoryStatusEx.Call(uintptr(unsafe.Pointer(&ms)))
	if ret == 0 {
		return HostMemory{}, fmt.Errorf("GlobalMemoryStatusEx falló: %v", callErr)
	}
	return HostMemory{
		TotalMB:     ms.TotalPhys / (1024 * 1024),
		AvailableMB: ms.AvailPhys / (1024 * 1024),
	}, nil
}
