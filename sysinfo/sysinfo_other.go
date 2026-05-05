//go:build !windows

package sysinfo

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Memory lee /proc/meminfo (Linux). En sistemas sin /proc devuelve error.
func Memory() (HostMemory, error) {
	f, err := os.Open("/proc/meminfo")
	if err != nil {
		return HostMemory{}, err
	}
	defer f.Close()

	var totalKB, availKB uint64
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		switch {
		case strings.HasPrefix(line, "MemTotal:"):
			totalKB = parseMeminfoKB(line)
		case strings.HasPrefix(line, "MemAvailable:"):
			availKB = parseMeminfoKB(line)
		}
	}
	if err := scanner.Err(); err != nil {
		return HostMemory{}, err
	}
	if totalKB == 0 {
		return HostMemory{}, fmt.Errorf("no se pudo leer MemTotal de /proc/meminfo")
	}
	return HostMemory{
		TotalMB:     totalKB / 1024,
		AvailableMB: availKB / 1024,
	}, nil
}

func parseMeminfoKB(line string) uint64 {
	// Formato: "MemTotal:       16395020 kB"
	parts := strings.Fields(line)
	if len(parts) < 2 {
		return 0
	}
	v, _ := strconv.ParseUint(parts[1], 10, 64)
	return v
}
