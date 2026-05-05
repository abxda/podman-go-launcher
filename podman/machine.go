package podman

import (
	"fmt"
	"strconv"
	"time"
)

// ListMachines llama a `podman machine list --format json` y parsea.
func ListMachines() ([]Machine, error) {
	out, err := runWithOutput("podman", "machine", "list", "--format=json")
	if err != nil {
		return nil, err
	}
	return parseMachines(out)
}

// StartMachine arranca una máquina (vacío = la default).
func StartMachine(name string) CommandResult {
	args := []string{"machine", "start"}
	if name != "" {
		args = append(args, name)
	}
	return run("podman", args...)
}

// StopMachine detiene una máquina (vacío = la default).
func StopMachine(name string) CommandResult {
	args := []string{"machine", "stop"}
	if name != "" {
		args = append(args, name)
	}
	return run("podman", args...)
}

// RemoveMachine borra una máquina con -f.
func RemoveMachine(name string) CommandResult {
	args := []string{"machine", "rm", "-f"}
	if name != "" {
		args = append(args, name)
	}
	return run("podman", args...)
}

// InitMachine crea una nueva máquina con memoria/CPUs específicas.
func InitMachine(name string, memoryMB int, cpus int) CommandResult {
	args := []string{
		"machine", "init",
		"--memory=" + strconv.Itoa(memoryMB),
		"--cpus=" + strconv.Itoa(cpus),
	}
	if name != "" {
		args = append(args, name)
	}
	return run("podman", args...)
}

// RecreateStep es el evento que se emite por cada paso del recreate.
type RecreateStep struct {
	Step    string        `json:"step"`    // "stop", "rm", "init", "start"
	Message string        `json:"message"` // descripción humana del paso
	Result  CommandResult `json:"result"`
	Final   bool          `json:"final"` // último evento de la secuencia
}

// RecreateMachine ejecuta stop → rm -f → init → start, emitiendo cada paso.
// Devuelve el resultado del último paso ejecutado (o del primero que falle).
//
// `name` puede ser cadena vacía (significa la máquina default).
// `emit` es la callback para reportar progreso al frontend.
func RecreateMachine(name string, memoryMB, cpus int, emit func(RecreateStep)) CommandResult {
	if memoryMB <= 0 || cpus <= 0 {
		res := CommandResult{
			Command: "podman machine recreate",
			Error:   "memoria y CPUs deben ser positivos",
		}
		emit(RecreateStep{Step: "validate", Message: res.Error, Result: res, Final: true})
		return res
	}

	steps := []struct {
		key     string
		message string
		fn      func() CommandResult
	}{
		{"stop", fmt.Sprintf("Deteniendo máquina %q…", displayName(name)), func() CommandResult {
			return StopMachine(name)
		}},
		{"rm", fmt.Sprintf("Eliminando máquina %q…", displayName(name)), func() CommandResult {
			return RemoveMachine(name)
		}},
		{"init", fmt.Sprintf("Creando máquina %q con %d MB y %d CPUs…", displayName(name), memoryMB, cpus), func() CommandResult {
			return InitMachine(name, memoryMB, cpus)
		}},
		{"start", fmt.Sprintf("Arrancando máquina %q…", displayName(name)), func() CommandResult {
			return StartMachine(name)
		}},
	}

	var last CommandResult
	for i, s := range steps {
		emit(RecreateStep{Step: s.key, Message: s.message})
		// pequeña pausa para que el frontend pinte el mensaje antes del resultado
		time.Sleep(50 * time.Millisecond)

		res := s.fn()
		last = res

		// stop y rm pueden fallar legítimamente si la máquina no existe; sólo
		// cortamos la secuencia si falla init o start.
		isCritical := s.key == "init" || s.key == "start"
		emit(RecreateStep{
			Step:    s.key,
			Message: s.message,
			Result:  res,
			Final:   i == len(steps)-1 || (!res.Success && isCritical),
		})

		if !res.Success && isCritical {
			return res
		}
	}
	return last
}

func displayName(name string) string {
	if name == "" {
		return "(default)"
	}
	return name
}
