//go:build windows

package sysinfo

import (
	"fmt"
	"syscall"
	"unsafe"
)

var (
	procGetDiskFreeSpaceExW = kernel32.NewProc("GetDiskFreeSpaceExW")
)

// DiskFree consulta GetDiskFreeSpaceExW del volumen que contiene el path.
// El path puede ser un directorio existente o un archivo; Windows busca el
// volumen raíz a partir de ahí.
func DiskFree(path string) (DiskUsage, error) {
	pathW, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return DiskUsage{}, fmt.Errorf("path inválido: %w", err)
	}
	var freeAvailable, total, totalFree uint64
	ret, _, callErr := procGetDiskFreeSpaceExW.Call(
		uintptr(unsafe.Pointer(pathW)),
		uintptr(unsafe.Pointer(&freeAvailable)),
		uintptr(unsafe.Pointer(&total)),
		uintptr(unsafe.Pointer(&totalFree)),
	)
	if ret == 0 {
		return DiskUsage{}, fmt.Errorf("GetDiskFreeSpaceExW falló: %v", callErr)
	}
	return DiskUsage{
		Path:       path,
		FreeBytes:  freeAvailable,
		FreeMB:     freeAvailable / (1024 * 1024),
		TotalBytes: total,
		TotalMB:    total / (1024 * 1024),
	}, nil
}
