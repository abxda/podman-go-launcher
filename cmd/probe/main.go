// Mini programa de auto-test: corre wsl.exe, decodifica con el helper del
// paquete podman, e imprime el resultado para verificar que el encoding
// UTF-16 LE → UTF-8 funciona.
//
// Uso:  go run ./cmd/probe
package main

import (
	"fmt"
	"strings"

	"github.com/taller-iacoding/podman-launcher/podman"
	"github.com/taller-iacoding/podman-launcher/sysinfo"
)

func main() {
	fmt.Println("=== sysinfo.Memory ===")
	if mem, err := sysinfo.Memory(); err == nil {
		fmt.Printf("Total: %d MB (%.1f GB)\n", mem.TotalMB, float64(mem.TotalMB)/1024.0)
		fmt.Printf("Disponible: %d MB (%.1f GB)\n", mem.AvailableMB, float64(mem.AvailableMB)/1024.0)
	} else {
		fmt.Println("error:", err)
	}

	fmt.Println("\n=== podman.GatherWSLInfo ===")
	info := podman.GatherWSLInfo()
	fmt.Printf("Available: %v\n", info.Available)
	fmt.Printf("Version: %q\n", info.Version)
	fmt.Printf("Default distro: %q\n", info.DefaultDistro)
	fmt.Printf("Default version: %q\n", info.DefaultVersion)
	fmt.Printf("Distros (%d):\n", len(info.Distros))
	for _, d := range info.Distros {
		marker := " "
		if d.Default {
			marker = "*"
		}
		fmt.Printf("  %s %-30s %-12s v%s\n", marker, d.Name, d.State, d.Version)
	}
	if info.Error != "" {
		fmt.Println("error:", info.Error)
	}
	fmt.Println("\n--- raw status output ---")
	fmt.Println(strings.TrimSpace(info.StatusOutput))
}
