// Package diagnose ejecuta una serie de chequeos de salud sobre la instalación
// de Podman + WSL y, opcionalmente, intenta arreglar lo arreglable.
package diagnose

import (
	"fmt"
	"runtime"
	"strings"

	"github.com/taller-iacoding/podman-launcher/podman"
)

// Severity = nivel del resultado.
type Severity string

const (
	SeverityOK   Severity = "ok"
	SeverityWarn Severity = "warn"
	SeverityFail Severity = "fail"
)

// Result es un check ejecutado, listo para mostrarse en la UI.
type Result struct {
	ID           string   `json:"id"`
	Title        string   `json:"title"`
	Severity     Severity `json:"severity"`
	Message      string   `json:"message"`
	Details      string   `json:"details"` // multilinea, opcional
	FixAvailable bool     `json:"fixAvailable"`
	FixHint      string   `json:"fixHint"`
}

// Memoria mínima recomendada para el taller.
const minMemoryMB = 4096

// Run ejecuta todos los chequeos en orden.
func Run() []Result {
	checks := []func() Result{checkPodmanInPath}
	if runtime.GOOS == "windows" {
		checks = append(checks, checkWSL)
	}
	checks = append(checks,
		checkAtLeastOneMachine,
		checkDefaultMachineMemory,
		checkDefaultMachineRunning,
		checkPodmanInfo,
		checkWorkshopImage,
	)
	results := make([]Result, 0, len(checks))
	for _, fn := range checks {
		results = append(results, fn())
	}
	return results
}

// Fix aplica el arreglo automático asociado a un check, si lo tiene.
func Fix(id string) podman.CommandResult {
	switch id {
	case "machine.running":
		return podman.StartMachine("")
	case "machine.exists":
		return podman.InitMachine("", minMemoryMB, 4)
	case "machine.memory":
		// Fix automático: recrea la default con la memoria mínima del taller.
		// preserveImages=nil porque el usuario que quiera preservación va por
		// el modal de la pestaña Estado, donde la UI ofrece el toggle. Aquí
		// preferimos un fix determinista y rápido.
		return podman.RecreateMachine("", minMemoryMB, 4, nil, func(podman.RecreateStep) {})
	}
	return podman.CommandResult{
		Command: "diagnose.fix:" + id,
		Error:   "este chequeo no tiene arreglo automático",
	}
}

func checkPodmanInPath() Result {
	v, err := podman.Version()
	if err != nil {
		return Result{
			ID:       "podman.path",
			Title:    "Podman está en el PATH del sistema",
			Severity: SeverityFail,
			Message:  "No se encontró el comando `podman`.",
			Details:  err.Error(),
			FixHint:  "Instala Podman Desktop o Podman CLI desde podman.io y reinicia esta aplicación.",
		}
	}
	return Result{
		ID:       "podman.path",
		Title:    "Podman está en el PATH del sistema",
		Severity: SeverityOK,
		Message:  v,
	}
}

func checkWSL() Result {
	if runtime.GOOS != "windows" {
		return Result{
			ID:       "wsl.version",
			Title:    "WSL 2 está disponible",
			Severity: SeverityOK,
			Message:  "No aplica fuera de Windows.",
		}
	}
	out, err := podman.WSLVersion()
	if err != nil {
		return Result{
			ID:       "wsl.version",
			Title:    "WSL 2 está disponible",
			Severity: SeverityFail,
			Message:  "No se pudo ejecutar `wsl --version`.",
			Details:  err.Error(),
			FixHint:  "En PowerShell como administrador: wsl --install --no-distribution",
		}
	}
	if !strings.Contains(strings.ToLower(out), "wsl") {
		return Result{
			ID:       "wsl.version",
			Title:    "WSL 2 está disponible",
			Severity: SeverityWarn,
			Message:  "WSL responde pero la salida no es la esperada.",
			Details:  out,
		}
	}
	return Result{
		ID:       "wsl.version",
		Title:    "WSL 2 está disponible",
		Severity: SeverityOK,
		Message:  firstLine(out),
	}
}

func checkAtLeastOneMachine() Result {
	machines, err := podman.ListMachines()
	if err != nil {
		return Result{
			ID:       "machine.exists",
			Title:    "Existe al menos una máquina Podman",
			Severity: SeverityFail,
			Message:  "No se pudo listar las máquinas.",
			Details:  err.Error(),
		}
	}
	if len(machines) == 0 {
		return Result{
			ID:           "machine.exists",
			Title:        "Existe al menos una máquina Podman",
			Severity:     SeverityFail,
			Message:      "No hay ninguna máquina Podman creada.",
			FixAvailable: true,
			FixHint:      fmt.Sprintf("Crear una con %d MB y 4 CPUs.", minMemoryMB),
		}
	}
	return Result{
		ID:       "machine.exists",
		Title:    "Existe al menos una máquina Podman",
		Severity: SeverityOK,
		Message:  fmt.Sprintf("%d máquina(s) configurada(s).", len(machines)),
	}
}

func checkDefaultMachineMemory() Result {
	machines, err := podman.ListMachines()
	if err != nil || len(machines) == 0 {
		return Result{
			ID:       "machine.memory",
			Title:    fmt.Sprintf("La máquina por default tiene ≥%d MB de memoria", minMemoryMB),
			Severity: SeverityWarn,
			Message:  "No se pudo evaluar (no hay máquinas).",
		}
	}
	def := defaultMachine(machines)
	if def.MemoryMB == 0 {
		return Result{
			ID:       "machine.memory",
			Title:    fmt.Sprintf("La máquina por default tiene ≥%d MB de memoria", minMemoryMB),
			Severity: SeverityWarn,
			Message:  "No se pudo determinar la memoria configurada.",
			Details:  "Tu versión de Podman puede estar reportando el dato en un formato no reconocido.",
		}
	}
	if def.MemoryMB < minMemoryMB {
		return Result{
			ID:           "machine.memory",
			Title:        fmt.Sprintf("La máquina por default tiene ≥%d MB de memoria", minMemoryMB),
			Severity:     SeverityFail,
			Message:      fmt.Sprintf("Tu máquina %q tiene %d MB. Es insuficiente para el taller.", def.Name, def.MemoryMB),
			FixAvailable: true,
			FixHint:      fmt.Sprintf("Recrear la máquina por default con %d MB y 4 CPUs (los containers existentes se perderán).", minMemoryMB),
		}
	}
	return Result{
		ID:       "machine.memory",
		Title:    fmt.Sprintf("La máquina por default tiene ≥%d MB de memoria", minMemoryMB),
		Severity: SeverityOK,
		Message:  fmt.Sprintf("Máquina %q con %d MB.", def.Name, def.MemoryMB),
	}
}

func checkDefaultMachineRunning() Result {
	machines, err := podman.ListMachines()
	if err != nil || len(machines) == 0 {
		return Result{
			ID:       "machine.running",
			Title:    "La máquina por default está corriendo",
			Severity: SeverityWarn,
			Message:  "No se pudo evaluar (no hay máquinas).",
		}
	}
	def := defaultMachine(machines)
	if !def.Running {
		return Result{
			ID:           "machine.running",
			Title:        "La máquina por default está corriendo",
			Severity:     SeverityFail,
			Message:      fmt.Sprintf("La máquina %q está detenida.", def.Name),
			FixAvailable: true,
			FixHint:      "Arrancarla con `podman machine start`.",
		}
	}
	return Result{
		ID:       "machine.running",
		Title:    "La máquina por default está corriendo",
		Severity: SeverityOK,
		Message:  fmt.Sprintf("Máquina %q activa.", def.Name),
	}
}

func checkPodmanInfo() Result {
	out, err := podman.Info()
	if err != nil {
		return Result{
			ID:       "podman.info",
			Title:    "`podman info` responde",
			Severity: SeverityFail,
			Message:  "La conexión con la máquina Podman no funciona.",
			Details:  err.Error(),
			FixHint:  "Suele resolverse arrancando o recreando la máquina.",
		}
	}
	return Result{
		ID:       "podman.info",
		Title:    "`podman info` responde",
		Severity: SeverityOK,
		Message:  fmt.Sprintf("Conexión sana (%d bytes de info).", len(out)),
	}
}

func checkWorkshopImage() Result {
	const ref = "localhost/taller-vibe-coding:v1"
	if podman.ImageExists(ref) {
		return Result{
			ID:       "image.taller",
			Title:    fmt.Sprintf("Imagen %s disponible", ref),
			Severity: SeverityOK,
			Message:  "Imagen presente localmente.",
		}
	}
	return Result{
		ID:       "image.taller",
		Title:    fmt.Sprintf("Imagen %s disponible", ref),
		Severity: SeverityWarn,
		Message:  "La imagen del taller no está construida en esta máquina.",
		FixHint:  "Construirla desde el devcontainer (VS Code lo hace al abrir el proyecto).",
	}
}

func defaultMachine(machines []podman.Machine) podman.Machine {
	for _, m := range machines {
		if m.Default {
			return m
		}
	}
	return machines[0]
}

func firstLine(s string) string {
	if i := strings.IndexAny(s, "\r\n"); i >= 0 {
		return s[:i]
	}
	return s
}
