package sysinfo

// DiskUsage describe el espacio libre en un volumen.
type DiskUsage struct {
	Path       string `json:"path"`
	FreeBytes  uint64 `json:"freeBytes"`
	FreeMB     uint64 `json:"freeMB"`
	TotalBytes uint64 `json:"totalBytes"`
	TotalMB    uint64 `json:"totalMB"`
}
