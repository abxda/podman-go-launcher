// Probe end-to-end de la lógica RecreateMachine sin UI.
//
// Invoca podman.RecreateMachine() sobre la máquina indicada. Imprime cada
// paso por stdout para verificar que la secuencia funciona idéntico en
// Linux y Windows.
//
// Uso típico:
//
//	# Recrear sin preservar nada (comportamiento legacy):
//	go run ./cmd/probe-recreate
//
//	# Recrear preservando imágenes específicas:
//	go run ./cmd/probe-recreate -preserve docker.io/library/busybox:latest,localhost/foo:v1
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/taller-iacoding/podman-launcher/podman"
)

func main() {
	name := flag.String("name", "launcher-test", "nombre de la máquina")
	memoryMB := flag.Int("memory", 2560, "memoria en MB")
	cpus := flag.Int("cpus", 2, "número de CPUs")
	preserveCSV := flag.String("preserve", "",
		"lista CSV de imágenes a preservar (e.g. 'localhost/foo:v1,localhost/bar:v2')")
	flag.Parse()

	preserveImages := splitCSV(*preserveCSV)

	emit := func(s podman.RecreateStep) {
		marker := "→"
		if s.Result.Command != "" {
			if s.Result.Success {
				marker = "✓"
			} else {
				marker = "✗"
			}
		}
		fmt.Printf("[%s %s] %s\n", marker, s.Step, s.Message)
		if s.Result.Command != "" {
			fmt.Printf("    cmd:    %s\n", s.Result.Command)
			if s.Result.Error != "" {
				fmt.Printf("    error:  %s\n", s.Result.Error)
			}
			if s.Result.Stdout != "" {
				fmt.Printf("    stdout: %s\n", trim(s.Result.Stdout))
			}
			if s.Result.Stderr != "" {
				fmt.Printf("    stderr: %s\n", trim(s.Result.Stderr))
			}
		}
	}

	fmt.Printf("=== RecreateMachine name=%s memory=%d MB cpus=%d preserve=%v ===\n",
		*name, *memoryMB, *cpus, preserveImages)
	res := podman.RecreateMachine(*name, *memoryMB, *cpus, preserveImages, emit)
	if !res.Success {
		fmt.Println("\n✗ Recreate FAILED")
		os.Exit(1)
	}
	fmt.Println("\n✓ Recreate OK")
}

func splitCSV(s string) []string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func trim(s string) string {
	const max = 200
	if len(s) > max {
		return s[:max] + "…"
	}
	return s
}
