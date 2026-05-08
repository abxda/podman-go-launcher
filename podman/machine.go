package podman

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/taller-iacoding/podman-launcher/sysinfo"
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

// SaveImages ejecuta `podman save -o <path> <img...>`. Si la lista está vacía,
// devuelve resultado de éxito sin hacer nada.
func SaveImages(images []string, outputPath string) CommandResult {
	if len(images) == 0 {
		return CommandResult{Success: true, Command: "podman save (skipped, no images)"}
	}
	args := append([]string{"save", "-o", outputPath}, images...)
	return run("podman", args...)
}

// LoadImages ejecuta `podman load -i <path>`.
func LoadImages(inputPath string) CommandResult {
	return run("podman", "load", "-i", inputPath)
}

// RecreateStep es el evento que se emite por cada paso del recreate.
type RecreateStep struct {
	Step    string        `json:"step"`    // "preflight", "backup_images", "stop", "rm", "init", "start", "restore_images"
	Message string        `json:"message"` // descripción humana del paso
	Result  CommandResult `json:"result"`
	Final   bool          `json:"final"` // último evento de la secuencia
}

// RecreateMachine ejecuta backup → stop → rm → init → start → restore,
// emitiendo cada paso para que el frontend pinte el progreso.
//
//   - name: vacío = máquina default.
//   - preserveImages: lista de referencias `repo:tag` a respaldar antes del rm
//     y restaurar después del start. Si está vacía, no se hace backup.
//   - emit: callback de progreso. El struct viaja como JSON al frontend.
//
// Si init o start fallan después de un backup exitoso, el tar se preserva en
// disco y el `CommandResult.Error` devuelto contiene el path absoluto y el
// comando manual de restore para que el usuario no pierda sus imágenes.
func RecreateMachine(name string, memoryMB, cpus int, preserveImages []string, emit func(RecreateStep)) CommandResult {
	if memoryMB <= 0 || cpus <= 0 {
		res := CommandResult{
			Command: "podman machine recreate",
			Error:   "memoria y CPUs deben ser positivos",
		}
		emit(RecreateStep{Step: "validate", Message: res.Error, Result: res, Final: true})
		return res
	}

	// Backup path con timestamp para evitar colisión con backups previos
	// huérfanos de fallos anteriores.
	backupPath := ""
	if len(preserveImages) > 0 {
		backupPath = filepath.Join(
			os.TempDir(),
			fmt.Sprintf("podman-launcher-backup-%d.tar", time.Now().Unix()),
		)
	}

	// ---------- Paso 0a: pre-flight de disco ----------
	if backupPath != "" {
		if err := preflightDiskSpace(preserveImages, os.TempDir()); err != nil {
			res := CommandResult{
				Command: "preflight disk space",
				Error:   err.Error(),
			}
			emit(RecreateStep{Step: "preflight", Message: "Verificando espacio en disco…", Result: res, Final: true})
			return res
		}
	}

	// ---------- Paso 0b: backup de imágenes ----------
	if backupPath != "" {
		msg := fmt.Sprintf("Respaldando %d imagen(es) en %s…", len(preserveImages), backupPath)
		emit(RecreateStep{Step: "backup_images", Message: msg})
		time.Sleep(50 * time.Millisecond)

		res := SaveImages(preserveImages, backupPath)
		emit(RecreateStep{Step: "backup_images", Message: msg, Result: res})

		if !res.Success {
			// El tar quedó incompleto/vacío; lo limpiamos.
			_ = os.Remove(backupPath)
			res.Error = "Falló el respaldo. La máquina no se ha tocado.\n" + res.Error
			emit(RecreateStep{Step: "backup_images", Message: msg, Result: res, Final: true})
			return res
		}
	}

	// ---------- Pasos 1-4: stop → rm → init → start ----------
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
	for _, s := range steps {
		emit(RecreateStep{Step: s.key, Message: s.message})
		time.Sleep(50 * time.Millisecond)

		res := s.fn()
		last = res

		isCritical := s.key == "init" || s.key == "start"
		emit(RecreateStep{
			Step:    s.key,
			Message: s.message,
			Result:  res,
			Final:   false,
		})

		if !res.Success && isCritical {
			// Falló init o start. Si tenemos un backup, anexamos las
			// instrucciones de restauración manual al error.
			if backupPath != "" {
				res.Error = fmt.Sprintf(
					"%s\n\nTus imágenes están respaldadas en:\n  %s\n\n"+
						"Para restaurarlas a una máquina funcional:\n  podman load -i %q",
					res.Error, backupPath, backupPath,
				)
			}
			emit(RecreateStep{Step: s.key, Message: s.message, Result: res, Final: true})
			return res
		}
	}

	// ---------- Paso 5: restore de imágenes ----------
	if backupPath != "" {
		msg := fmt.Sprintf("Restaurando imágenes en la nueva máquina (desde %s)…", backupPath)
		emit(RecreateStep{Step: "restore_images", Message: msg})
		time.Sleep(50 * time.Millisecond)

		res := LoadImages(backupPath)
		last = res

		if !res.Success {
			res.Error = fmt.Sprintf(
				"%s\n\nLa nueva máquina arrancó pero no se pudieron restaurar las imágenes.\n"+
					"El backup sigue en:\n  %s\n\nIntenta manualmente:\n  podman load -i %q",
				res.Error, backupPath, backupPath,
			)
			emit(RecreateStep{Step: "restore_images", Message: msg, Result: res, Final: true})
			return res
		}

		// Restore exitoso: limpiamos el tar.
		_ = os.Remove(backupPath)
		emit(RecreateStep{Step: "restore_images", Message: msg, Result: res, Final: true})
		return res
	}

	// Sin backup: el último step (start) ya emitió Final=false; reemitimos
	// el último resultado como Final=true.
	emit(RecreateStep{Step: "start", Message: steps[len(steps)-1].message, Result: last, Final: true})
	return last
}

// preflightDiskSpace estima el tamaño que ocupará el tar de respaldo y
// verifica que el volumen del directorio temporal tenga al menos 2× ese
// tamaño libre (margen para metadata + headroom).
//
// Si no se puede estimar el tamaño (lista de imágenes incompleta), exige
// al menos 4 GB libres como heurística.
func preflightDiskSpace(preserveImages []string, tempDir string) error {
	const headroomFactor = 2
	const minFallbackBytes = 4 * 1024 * 1024 * 1024 // 4 GB

	estimatedBytes := estimateBackupSize(preserveImages)
	if estimatedBytes == 0 {
		estimatedBytes = minFallbackBytes
	}
	required := estimatedBytes * headroomFactor

	usage, err := sysinfo.DiskFree(tempDir)
	if err != nil {
		// Si no podemos consultar el FS, no es buena idea seguir; abortamos.
		return fmt.Errorf("no se pudo verificar espacio en disco: %v", err)
	}
	if usage.FreeBytes < uint64(required) {
		return fmt.Errorf(
			"espacio insuficiente en %s: necesitas ~%d MB libres y solo hay %d MB",
			tempDir, required/(1024*1024), usage.FreeMB,
		)
	}
	return nil
}

// estimateBackupSize suma los tamaños de las imágenes pedidas, consultando
// `podman images` una sola vez. Devuelve 0 si no se puede estimar.
func estimateBackupSize(preserveImages []string) int64 {
	if len(preserveImages) == 0 {
		return 0
	}
	all, err := ListImages()
	if err != nil {
		return 0
	}
	want := make(map[string]bool, len(preserveImages))
	for _, name := range preserveImages {
		want[name] = true
	}
	// Usamos un set de IDs para no contar dos veces el mismo blob (cuando
	// hay múltiples tags apuntando al mismo ID).
	seen := make(map[string]bool, len(all))
	var total int64
	for _, img := range all {
		if !want[img.FullName] {
			continue
		}
		if seen[img.ID] {
			continue
		}
		seen[img.ID] = true
		total += img.SizeBytes
	}
	return total
}

func displayName(name string) string {
	if name == "" {
		return "(default)"
	}
	return name
}
