// Probe rápido para verificar ListImages() y la heurística de preservación
// contra el podman real del host.
package main

import (
	"fmt"

	"github.com/taller-iacoding/podman-launcher/podman"
)

func main() {
	imgs, err := podman.ListImages()
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("Encontradas %d entradas:\n\n", len(imgs))
	for _, img := range imgs {
		mark := " "
		if podman.ShouldPreserveByDefault(img.FullName) {
			mark = "★"
		}
		fmt.Printf("  %s  %-55s  %5d MB\n", mark, img.FullName, img.SizeMB)
	}
	fmt.Println("\n★ = se preservaría por default si recrearas la máquina.")
}
