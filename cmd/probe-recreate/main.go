// Probe end-to-end de la lógica RecreateMachine sin UI.
//
// Invoca podman.RecreateMachine(name, memoryMB, cpus, emit) sobre la máquina
// "launcher-test" recreándola con 2560 MB y 2 CPUs. Imprime cada paso por
// stdout para verificar que la secuencia stop → rm → init → start funciona
// igual en Linux que en Windows.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/taller-iacoding/podman-launcher/podman"
)

func main() {
	name := flag.String("name", "launcher-test", "nombre de la máquina")
	memoryMB := flag.Int("memory", 2560, "memoria en MB")
	cpus := flag.Int("cpus", 2, "número de CPUs")
	flag.Parse()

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

	fmt.Printf("=== RecreateMachine name=%s memory=%d MB cpus=%d ===\n",
		*name, *memoryMB, *cpus)
	res := podman.RecreateMachine(*name, *memoryMB, *cpus, emit)
	if !res.Success {
		fmt.Println("\n✗ Recreate FAILED")
		os.Exit(1)
	}
	fmt.Println("\n✓ Recreate OK")
}

func trim(s string) string {
	const max = 200
	if len(s) > max {
		return s[:max] + "…"
	}
	return s
}
