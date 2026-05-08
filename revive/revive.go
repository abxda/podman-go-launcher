// Package revive orquesta la recuperación end-to-end de un entorno Podman
// roto típico de un alumno del taller:
//
//  1. Provider stuck en Hyper-V (requiere admin) → forzar a WSL
//  2. Sin máquina creada → init con memoria/CPUs sanas
//  3. Máquina creada pero parada → start
//  4. Imagen del taller perdida → load desde un .tar local
//
// Cada paso emite un Step con su Status y un Detail multi-línea para que el
// frontend pinte un log informativo y el alumno pueda copiarlo y enviarlo
// al instructor si algo falla.
package revive

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/taller-iacoding/podman-launcher/podman"
)

// Status del paso, pensado para mapear directo a un icono/color en la UI.
type Status string

const (
	StatusPending Status = "pending"
	StatusRunning Status = "running"
	StatusOK      Status = "ok"
	StatusFailed  Status = "failed"
	StatusSkipped Status = "skipped"
)

// Step es lo que emitimos al frontend por cada cambio.
type Step struct {
	Step     string               `json:"step"`             // "provider" | "init" | "start" | "load_image"
	Title    string               `json:"title"`            // título humano
	Status   Status               `json:"status"`           // estado del paso
	Message  string               `json:"message"`          // resumen de UNA línea
	Detail   string               `json:"detail"`           // multi-línea (cmd ejecutado + stdout + stderr)
	Duration string               `json:"duration"`         // "1.2s", "12.4s", "1m 30s"
	Result   podman.CommandResult `json:"result,omitempty"` // crudo del comando (para auditoría)
}

// Options agrupa lo que el usuario configura desde la UI antes de pulsar
// "Revivir entorno completo".
type Options struct {
	MachineName string `json:"machineName"` // vacío = la default del sistema
	MemoryMB    int    `json:"memoryMB"`    // ≥1024
	CPUs        int    `json:"cpus"`        // ≥1
	ImageTar    string `json:"imageTar"`    // ruta absoluta al .tar; vacío = saltar paso 4
}

// Result es el retorno final de Run.
type Result struct {
	Success bool   `json:"success"`
	Steps   []Step `json:"steps"`
	Summary string `json:"summary"`
}

// Run ejecuta los 4 pasos en orden, emitiendo eventos. Si un paso crítico
// falla, los siguientes se marcan pending pero NO se ejecutan. El último
// emit indica si todo el flujo fue exitoso.
func Run(opts Options, emit func(Step)) Result {
	if opts.MemoryMB <= 0 {
		opts.MemoryMB = 4096
	}
	if opts.CPUs <= 0 {
		opts.CPUs = 4
	}

	// Cada step se acumula localmente para entregarlo de regreso a quien
	// invoca, además de via emit en streaming.
	var collected []Step
	emitAndStore := func(s Step) {
		collected = append(collected, s)
		if emit != nil {
			emit(s)
		}
	}

	// ---------- 1. Forzar provider WSL ----------
	step1Start := time.Now()
	emitAndStore(Step{
		Step: "provider", Title: "Forzar provider WSL en containers.conf",
		Status: StatusRunning, Message: "Escribiendo configuración…",
	})

	cfg, err := podman.ForceWSLProvider()
	step1 := Step{
		Step: "provider", Title: "Forzar provider WSL en containers.conf",
		Duration: fmtDur(time.Since(step1Start)),
	}
	if err != nil {
		step1.Status = StatusFailed
		step1.Message = "No se pudo escribir containers.conf"
		step1.Detail = "Path destino: " + cfg.ConfigPath + "\n\nError: " + err.Error()
		emitAndStore(step1)
		return finish(collected, false, "Falló forzar provider")
	}
	step1.Status = StatusOK
	step1.Message = "Podman ahora usa el provider WSL"
	step1.Detail = "Archivo: " + cfg.ConfigPath + "\n" +
		"Contenido garantizado: [machine] / provider = \"wsl\""
	emitAndStore(step1)

	// ---------- 2. Crear máquina si no existe ----------
	step2Start := time.Now()
	emitAndStore(Step{
		Step: "init", Title: "Crear máquina Podman si no existe",
		Status:  StatusRunning,
		Message: fmt.Sprintf("Verificando máquinas existentes…"),
	})

	machines, listErr := podman.ListMachines()
	step2 := Step{
		Step: "init", Title: "Crear máquina Podman si no existe",
	}
	if listErr != nil {
		// No fallamos aún: si no podemos listar pero el provider acaba de
		// cambiar, intentamos init de todas formas (idempotente fallará si
		// ya existe pero el error nos dirá la verdad).
		step2.Detail = "podman machine list falló (puede ser benigno tras cambio de provider): " + listErr.Error() + "\n"
	}
	machineName := opts.MachineName
	machineExists := false
	machineRunning := false
	for _, m := range machines {
		if (machineName == "" && m.Default) || (machineName != "" && m.Name == machineName) {
			machineExists = true
			machineRunning = m.Running
			if machineName == "" {
				machineName = m.Name
			}
			break
		}
	}

	if machineExists {
		step2.Status = StatusSkipped
		step2.Message = fmt.Sprintf("Máquina %q ya existe (saltando init)", displayName(machineName))
		step2.Detail += fmt.Sprintf("Listada por podman: %d máquina(s) total.\n",
			len(machines))
		step2.Duration = fmtDur(time.Since(step2Start))
		emitAndStore(step2)
	} else {
		emitAndStore(Step{
			Step: "init", Title: "Crear máquina Podman si no existe",
			Status:  StatusRunning,
			Message: fmt.Sprintf("Creando máquina con %d MB y %d CPUs…", opts.MemoryMB, opts.CPUs),
		})
		res := podman.InitMachine(machineName, opts.MemoryMB, opts.CPUs)
		step2.Status = okOrFailed(res.Success)
		step2.Message = formatCmdLine(res, "Máquina creada", "Init falló")
		step2.Detail = formatResultDetail(res)
		step2.Duration = fmtDur(time.Since(step2Start))
		step2.Result = res
		emitAndStore(step2)
		if !res.Success {
			return finish(collected, false, "Falló creación de máquina")
		}
	}

	// ---------- 3. Arrancar la máquina ----------
	step3Start := time.Now()
	step3 := Step{
		Step: "start", Title: "Arrancar máquina",
	}
	if machineRunning {
		step3.Status = StatusSkipped
		step3.Message = "La máquina ya estaba corriendo (saltando start)"
		step3.Duration = fmtDur(time.Since(step3Start))
		emitAndStore(step3)
	} else {
		emitAndStore(Step{
			Step: "start", Title: "Arrancar máquina",
			Status:  StatusRunning,
			Message: "podman machine start (puede tardar 1-3 min)…",
		})
		res := podman.StartMachine(machineName)
		step3.Status = okOrFailed(res.Success)
		step3.Message = formatCmdLine(res, "Máquina arrancada", "Start falló")
		step3.Detail = formatResultDetail(res)
		step3.Duration = fmtDur(time.Since(step3Start))
		step3.Result = res
		emitAndStore(step3)
		if !res.Success {
			return finish(collected, false, "Falló arrancar máquina")
		}
	}

	// ---------- 4. Cargar imagen del taller ----------
	step4Start := time.Now()
	step4 := Step{
		Step: "load_image", Title: "Cargar imagen del taller",
	}
	if opts.ImageTar == "" {
		step4.Status = StatusSkipped
		step4.Message = "No se especificó archivo .tar (saltando load)"
		step4.Detail = "Si quieres cargar la imagen del taller, vuelve a abrir esta pestaña\n" +
			"y selecciona el .tar con el botón Examinar."
		step4.Duration = fmtDur(time.Since(step4Start))
		emitAndStore(step4)
		return finish(collected, true, "Listo (sin imagen)")
	}

	if _, statErr := os.Stat(opts.ImageTar); statErr != nil {
		step4.Status = StatusFailed
		step4.Message = "No se encontró el archivo .tar"
		step4.Detail = "Path: " + opts.ImageTar + "\n\n" + statErr.Error()
		step4.Duration = fmtDur(time.Since(step4Start))
		emitAndStore(step4)
		return finish(collected, false, "Falló load: tar no encontrado")
	}

	emitAndStore(Step{
		Step: "load_image", Title: "Cargar imagen del taller",
		Status:  StatusRunning,
		Message: "podman load (puede tardar 2-3 min en imágenes grandes)…",
		Detail:  "Origen: " + opts.ImageTar,
	})
	res := podman.LoadImages(opts.ImageTar)
	step4.Status = okOrFailed(res.Success)
	step4.Message = formatCmdLine(res, "Imagen cargada", "Load falló")
	step4.Detail = "Origen: " + opts.ImageTar + "\n\n" + formatResultDetail(res)
	step4.Duration = fmtDur(time.Since(step4Start))
	step4.Result = res
	emitAndStore(step4)
	if !res.Success {
		return finish(collected, false, "Falló load de imagen")
	}

	return finish(collected, true, "Entorno revivido correctamente")
}

func finish(steps []Step, success bool, summary string) Result {
	return Result{Success: success, Steps: steps, Summary: summary}
}

func okOrFailed(success bool) Status {
	if success {
		return StatusOK
	}
	return StatusFailed
}

func formatCmdLine(res podman.CommandResult, okMsg, failMsg string) string {
	if res.Success {
		if res.Duration != "" {
			return okMsg + " (" + res.Duration + ")"
		}
		return okMsg
	}
	return failMsg
}

// formatResultDetail compone un bloque multi-línea con el comando ejecutado,
// código de salida, stdout y stderr — listo para mostrar en el log de UI.
func formatResultDetail(res podman.CommandResult) string {
	var b strings.Builder
	if res.Command != "" {
		b.WriteString("➤ " + res.Command + "\n")
	}
	if res.Duration != "" {
		b.WriteString("Tomó: " + res.Duration + "\n")
	}
	if res.ExitCode != 0 {
		fmt.Fprintf(&b, "Exit code: %d\n", res.ExitCode)
	}
	if s := strings.TrimSpace(res.Stdout); s != "" {
		b.WriteString("\n[stdout]\n" + s + "\n")
	}
	if s := strings.TrimSpace(res.Stderr); s != "" {
		b.WriteString("\n[stderr]\n" + s + "\n")
	}
	if res.Error != "" && !res.Success {
		b.WriteString("\n[error]\n" + res.Error + "\n")
	}
	return strings.TrimSpace(b.String())
}

func fmtDur(d time.Duration) string {
	d = d.Truncate(time.Millisecond * 100)
	if d < time.Second {
		return d.String()
	}
	if d < time.Minute {
		return fmt.Sprintf("%.1fs", d.Seconds())
	}
	mins := int(d.Minutes())
	secs := int(d.Seconds()) - mins*60
	return fmt.Sprintf("%dm %ds", mins, secs)
}

func displayName(name string) string {
	if name == "" {
		return "podman-machine-default"
	}
	return name
}
