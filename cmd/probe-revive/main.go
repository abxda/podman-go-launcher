// Probe end-to-end del orquestador Revive sin UI.
//
// Replica lo que hace el botón "Revivir entorno completo" pero por consola,
// para que el agente Linux (o cualquiera sin GUI) pueda ejercer el flujo.
//
// Uso:
//
//	# Solo provider + machine + start:
//	go run ./cmd/probe-revive
//
//	# Provider + machine + start + load image:
//	go run ./cmd/probe-revive -tar=C:\Taller\imagenes\taller.tar
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/taller-iacoding/podman-launcher/revive"
)

func main() {
	tar := flag.String("tar", "", "ruta absoluta al .tar de la imagen del taller (opcional)")
	memoryMB := flag.Int("memory", 4096, "memoria en MB para máquina nueva")
	cpus := flag.Int("cpus", 4, "número de CPUs")
	name := flag.String("name", "", "nombre de la máquina (vacío = default del sistema)")
	flag.Parse()

	emit := func(s revive.Step) {
		marker := map[revive.Status]string{
			revive.StatusPending: "○",
			revive.StatusRunning: "⟳",
			revive.StatusOK:      "✓",
			revive.StatusFailed:  "✗",
			revive.StatusSkipped: "⊘",
		}[s.Status]
		dur := ""
		if s.Duration != "" {
			dur = " (" + s.Duration + ")"
		}
		fmt.Printf("[%s %s]%s %s\n", marker, s.Step, dur, s.Title)
		if s.Message != "" {
			fmt.Printf("    %s\n", s.Message)
		}
		if s.Detail != "" {
			fmt.Printf("    --- detalle ---\n")
			for _, line := range splitLines(s.Detail) {
				fmt.Printf("    %s\n", line)
			}
		}
	}

	fmt.Println("=== Revive ===")
	fmt.Printf("memory=%d MB · cpus=%d · tar=%q · name=%q\n\n",
		*memoryMB, *cpus, *tar, *name)

	res := revive.Run(revive.Options{
		MachineName: *name,
		MemoryMB:    *memoryMB,
		CPUs:        *cpus,
		ImageTar:    *tar,
	}, emit)

	fmt.Println()
	if res.Success {
		fmt.Printf("✓ %s\n", res.Summary)
		os.Exit(0)
	}
	fmt.Printf("✗ %s\n", res.Summary)
	os.Exit(1)
}

func splitLines(s string) []string {
	var out []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			out = append(out, s[start:i])
			start = i + 1
		}
	}
	if start < len(s) {
		out = append(out, s[start:])
	}
	return out
}
