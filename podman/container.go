package podman

import (
	"bufio"
	"context"
	"io"
	"os/exec"
	"strconv"
)

// ListContainers ejecuta `podman ps --format json`.
func ListContainers() ([]Container, error) {
	out, err := runWithOutput("podman", "ps", "--format=json")
	if err != nil {
		return nil, err
	}
	return parseContainers(out)
}

// StopContainer detiene un container por id o nombre.
func StopContainer(idOrName string) CommandResult {
	return run("podman", "stop", idOrName)
}

// RestartContainer reinicia un container por id o nombre.
func RestartContainer(idOrName string) CommandResult {
	return run("podman", "restart", idOrName)
}

// RemoveContainer elimina un container (con -f por si está corriendo).
func RemoveContainer(idOrName string) CommandResult {
	return run("podman", "rm", "-f", idOrName)
}

// FollowContainerLogs sigue los logs en streaming. Cada línea de stdout o
// stderr se entrega a `emitLine`. Cuando el contexto se cancela o el comando
// termina, se llama a `emitDone` con la razón.
//
// Es bloqueante: el llamador debería ejecutarla en una goroutine.
func FollowContainerLogs(ctx context.Context, idOrName string, tail int, emitLine func(string), emitDone func(reason string)) {
	if tail <= 0 {
		tail = 200
	}

	cmd := exec.CommandContext(ctx, "podman", "logs", "--tail="+strconv.Itoa(tail), "-f", idOrName)
	hideWindow(cmd)

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		emitDone("error abriendo stdout: " + err.Error())
		return
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		emitDone("error abriendo stderr: " + err.Error())
		return
	}

	if err := cmd.Start(); err != nil {
		emitDone("no se pudo iniciar `podman logs`: " + err.Error())
		return
	}

	done := make(chan struct{}, 2)
	go pumpLines(stdout, emitLine, done)
	go pumpLines(stderr, emitLine, done)

	// Esperamos a que ambas tuberías cierren o el contexto se cancele.
	for i := 0; i < 2; i++ {
		select {
		case <-ctx.Done():
			_ = cmd.Process.Kill()
			emitDone("cancelado por el usuario")
			_ = cmd.Wait()
			return
		case <-done:
		}
	}

	if err := cmd.Wait(); err != nil {
		emitDone("podman logs terminó con error: " + err.Error())
		return
	}
	emitDone("podman logs terminó")
}

func pumpLines(r io.Reader, emit func(string), done chan<- struct{}) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		emit(scanner.Text())
	}
	done <- struct{}{}
}
