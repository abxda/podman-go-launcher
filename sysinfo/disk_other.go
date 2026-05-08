//go:build !windows

package sysinfo

import (
	"fmt"
	"syscall"
)

// DiskFree consulta statfs(2) sobre el path indicado y devuelve espacio
// disponible para procesos sin privilegios (Bavail, no Bfree).
func DiskFree(path string) (DiskUsage, error) {
	var st syscall.Statfs_t
	if err := syscall.Statfs(path, &st); err != nil {
		return DiskUsage{}, fmt.Errorf("statfs %q: %w", path, err)
	}
	bsize := uint64(st.Bsize)
	free := uint64(st.Bavail) * bsize
	total := uint64(st.Blocks) * bsize
	return DiskUsage{
		Path:       path,
		FreeBytes:  free,
		FreeMB:     free / (1024 * 1024),
		TotalBytes: total,
		TotalMB:    total / (1024 * 1024),
	}, nil
}
