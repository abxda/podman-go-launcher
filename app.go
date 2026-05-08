package main

import (
	"context"
	"fmt"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/taller-iacoding/podman-launcher/diagnose"
	"github.com/taller-iacoding/podman-launcher/podman"
	"github.com/taller-iacoding/podman-launcher/projects"
	"github.com/taller-iacoding/podman-launcher/revive"
	"github.com/taller-iacoding/podman-launcher/sysinfo"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

const (
	pollInterval = 5 * time.Second
	statusEvent  = "status:update"
)

// App es la fachada que el frontend invoca vía bindings de Wails.
type App struct {
	ctx context.Context

	pollCancel context.CancelFunc
	pollWG     sync.WaitGroup

	// streamCancels asocia un identificador de stream (devuelto al frontend)
	// con la función que detiene la goroutine de logs.
	streamMu      sync.Mutex
	streamCancels map[string]context.CancelFunc
}

// NewApp crea la aplicación. La inicialización pesada ocurre en startup.
func NewApp() *App {
	return &App{
		streamCancels: make(map[string]context.CancelFunc),
	}
}

// SystemStatus es lo que el frontend recibe en cada poll.
type SystemStatus struct {
	Platform        string             `json:"platform"` // runtime.GOOS: windows, linux, darwin
	PodmanInstalled bool               `json:"podmanInstalled"`
	PodmanVersion   string             `json:"podmanVersion"`
	WSL             podman.WSLInfo     `json:"wsl"`
	Host            sysinfo.HostMemory `json:"host"`
	HostError       string             `json:"hostError"`
	Machines        []podman.Machine   `json:"machines"`
	Containers      []podman.Container `json:"containers"`
	Errors          []string           `json:"errors"`
	GeneratedAt     time.Time          `json:"generatedAt"`
}

// startup arranca el polling y guarda el ctx para uso de runtime.
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	pollCtx, cancel := context.WithCancel(ctx)
	a.pollCancel = cancel

	a.pollWG.Add(1)
	go a.pollLoop(pollCtx)
}

// shutdown detiene polling y cancela cualquier stream activo.
func (a *App) shutdown(_ context.Context) {
	if a.pollCancel != nil {
		a.pollCancel()
	}
	a.pollWG.Wait()

	a.streamMu.Lock()
	for _, cancel := range a.streamCancels {
		cancel()
	}
	a.streamCancels = map[string]context.CancelFunc{}
	a.streamMu.Unlock()
}

// pollLoop emite eventos de estado cada pollInterval. Cancelable por contexto.
func (a *App) pollLoop(ctx context.Context) {
	defer a.pollWG.Done()

	// Primera emisión inmediata para no esperar 5 s al abrir la app.
	a.emitStatus()

	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			a.emitStatus()
		}
	}
}

func (a *App) emitStatus() {
	status := a.buildStatus()
	wailsruntime.EventsEmit(a.ctx, statusEvent, status)
}

func (a *App) buildStatus() SystemStatus {
	status := SystemStatus{
		Platform:    runtime.GOOS,
		GeneratedAt: time.Now(),
	}

	if version, err := podman.Version(); err == nil {
		status.PodmanInstalled = true
		status.PodmanVersion = version
	} else {
		status.PodmanInstalled = false
		status.Errors = append(status.Errors, fmt.Sprintf("podman --version: %v", err))
	}

	// WSL solo aplica en Windows. En otras plataformas la card no se renderiza
	// y este campo viaja como un struct con Available=false (cero value).
	if runtime.GOOS == "windows" {
		status.WSL = podman.GatherWSLInfo()
	}

	if mem, err := sysinfo.Memory(); err == nil {
		status.Host = mem
	} else {
		status.HostError = err.Error()
	}

	if status.PodmanInstalled {
		machines, err := podman.ListMachines()
		if err != nil {
			status.Errors = append(status.Errors, fmt.Sprintf("podman machine list: %v", err))
		} else {
			status.Machines = machines
		}

		containers, err := podman.ListContainers()
		if err != nil {
			status.Errors = append(status.Errors, fmt.Sprintf("podman ps: %v", err))
		} else {
			status.Containers = containers
		}
	}

	return status
}

// ----------------------------------------------------------------------------
// Métodos expuestos al frontend (binding Wails). Los tipos de retorno deben
// ser serializables a JSON; los errores se devuelven como cadena para que el
// frontend pueda mostrarlos directamente.
// ----------------------------------------------------------------------------

// GetStatus devuelve el snapshot actual de manera síncrona (sin esperar al tick).
func (a *App) GetStatus() SystemStatus {
	return a.buildStatus()
}

// StartMachine arranca una máquina por nombre.
func (a *App) StartMachine(name string) podman.CommandResult {
	return podman.StartMachine(name)
}

// StopMachine detiene una máquina por nombre.
func (a *App) StopMachine(name string) podman.CommandResult {
	return podman.StopMachine(name)
}

// RestartMachine es un stop seguido de un start.
func (a *App) RestartMachine(name string) podman.CommandResult {
	if r := podman.StopMachine(name); !r.Success {
		return r
	}
	return podman.StartMachine(name)
}

// RemoveMachine elimina una máquina (con -f).
func (a *App) RemoveMachine(name string) podman.CommandResult {
	return podman.RemoveMachine(name)
}

// RecreateMachine ejecuta la secuencia (backup) → stop → rm → init → start
// → (restore), emitiendo un evento por cada paso para que el frontend pinte
// el log en vivo. El identificador del stream lo elige el frontend para
// distinguir paneles.
//
// `preserveImages` es la lista de referencias `repo:tag` a respaldar antes
// del rm y restaurar después del start. Si está vacía o nil, el flujo es
// idéntico al original (sin backup/restore).
func (a *App) RecreateMachine(name string, memoryMB int, cpus int, preserveImages []string, streamID string) podman.CommandResult {
	emit := func(step podman.RecreateStep) {
		wailsruntime.EventsEmit(a.ctx, "machine:recreate:"+streamID, step)
	}
	return podman.RecreateMachine(name, memoryMB, cpus, preserveImages, emit)
}

// ListImages expone `podman images --format=json` parseado al frontend.
// Lo usa el modal de "Recrear" para mostrar qué se va a preservar.
func (a *App) ListImages() ([]podman.ImageRef, error) {
	return podman.ListImages()
}

// ShouldPreserveByDefault expone la heurística al frontend para que la lógica
// de auto-selección viva en un solo lugar.
func (a *App) ShouldPreserveByDefault(fullName string) bool {
	return podman.ShouldPreserveByDefault(fullName)
}

// StopContainer detiene un container por id o nombre.
func (a *App) StopContainer(id string) podman.CommandResult {
	return podman.StopContainer(id)
}

// RestartContainer reinicia un container por id o nombre.
func (a *App) RestartContainer(id string) podman.CommandResult {
	return podman.RestartContainer(id)
}

// RemoveContainer borra un container por id o nombre.
func (a *App) RemoveContainer(id string) podman.CommandResult {
	return podman.RemoveContainer(id)
}

// StartContainerLogs arranca el seguimiento de logs y emite eventos
// "logs:<streamID>" con cada línea recibida.
// Devuelve error como cadena (vacío si todo OK).
func (a *App) StartContainerLogs(id string, streamID string) string {
	a.streamMu.Lock()
	if _, exists := a.streamCancels[streamID]; exists {
		a.streamMu.Unlock()
		return "ya existe un stream con ese identificador"
	}
	streamCtx, cancel := context.WithCancel(a.ctx)
	a.streamCancels[streamID] = cancel
	a.streamMu.Unlock()

	emit := func(line string) {
		wailsruntime.EventsEmit(a.ctx, "logs:"+streamID, line)
	}
	emitDone := func(reason string) {
		wailsruntime.EventsEmit(a.ctx, "logs:"+streamID+":done", reason)
		a.streamMu.Lock()
		delete(a.streamCancels, streamID)
		a.streamMu.Unlock()
	}

	go podman.FollowContainerLogs(streamCtx, id, 200, emit, emitDone)
	return ""
}

// StopContainerLogs cancela un stream activo.
func (a *App) StopContainerLogs(streamID string) {
	a.streamMu.Lock()
	if cancel, ok := a.streamCancels[streamID]; ok {
		cancel()
		delete(a.streamCancels, streamID)
	}
	a.streamMu.Unlock()
}

// RunDiagnostics ejecuta todos los chequeos y los devuelve.
func (a *App) RunDiagnostics() []diagnose.Result {
	return diagnose.Run()
}

// FixDiagnostic intenta el "arreglo automático" de un check por id.
func (a *App) FixDiagnostic(id string) podman.CommandResult {
	return diagnose.Fix(id)
}

// ProjectTypes devuelve la lista de plantillas disponibles (escaneando templates/).
func (a *App) ProjectTypes() []projects.Template {
	return projects.Available()
}

// PickFolder abre el diálogo nativo de selección de carpeta.
func (a *App) PickFolder() (string, error) {
	return wailsruntime.OpenDirectoryDialog(a.ctx, wailsruntime.OpenDialogOptions{
		Title: "Elige la carpeta donde se creará el proyecto",
	})
}

// CreateProject extrae la plantilla en destDir/<projectName> y abre VS Code.
func (a *App) CreateProject(templateID, destDir, projectName string) projects.CreateResult {
	return projects.Create(templateID, destDir, projectName)
}

// CopyToClipboard expone el portapapeles al frontend (no hay API directa en JS
// embebido sin permisos especiales en WebView2 antiguo, así que pasamos por Go).
func (a *App) CopyToClipboard(text string) {
	wailsruntime.ClipboardSetText(a.ctx, text)
}

// ----------------------------------------------------------------------------
// Pestaña Revivir: recovery automatizado para alumnos con entorno roto.
// ----------------------------------------------------------------------------

// DetectProviderConfig devuelve el provider actualmente configurado en
// containers.conf. La pestaña Revivir lo muestra antes y después de aplicar
// el fix.
func (a *App) DetectProviderConfig() podman.ProviderConfig {
	cfg, _ := podman.DetectProvider()
	return cfg
}

// PickFile abre el diálogo nativo de selección de archivo. Si `patterns` viene
// con extensiones (e.g. `[]string{"*.tar"}`), el dialog las usa como filtro.
func (a *App) PickFile(title string, patterns []string) (string, error) {
	if title == "" {
		title = "Selecciona un archivo"
	}
	var filters []wailsruntime.FileFilter
	if len(patterns) > 0 {
		filters = []wailsruntime.FileFilter{{
			DisplayName: "Archivos seleccionables",
			Pattern:     strings.Join(patterns, ";"),
		}}
	}
	return wailsruntime.OpenFileDialog(a.ctx, wailsruntime.OpenDialogOptions{
		Title:   title,
		Filters: filters,
	})
}

// Revive ejecuta la secuencia de recuperación con eventos en streaming.
// El streamID lo elige el frontend para distinguir paneles. Cada paso se
// emite en el evento "revive:<streamID>" y al final se emite
// "revive:<streamID>:done" con el Result completo.
func (a *App) Revive(opts revive.Options, streamID string) revive.Result {
	emit := func(s revive.Step) {
		wailsruntime.EventsEmit(a.ctx, "revive:"+streamID, s)
	}
	res := revive.Run(opts, emit)
	wailsruntime.EventsEmit(a.ctx, "revive:"+streamID+":done", res)
	return res
}
