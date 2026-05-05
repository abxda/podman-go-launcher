package podman

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// CommandResult es el resultado serializable de cualquier comando.
type CommandResult struct {
	Command  string `json:"command"`
	Stdout   string `json:"stdout"`
	Stderr   string `json:"stderr"`
	ExitCode int    `json:"exitCode"`
	Success  bool   `json:"success"`
	Error    string `json:"error"`
	Duration string `json:"duration"`
}

// run ejecuta un comando y devuelve un CommandResult completo (no levanta panic
// ni devuelve error de Go: todo error queda en el campo Error/ExitCode).
func run(name string, args ...string) CommandResult {
	return runCtx(context.Background(), name, args...)
}

func runCtx(ctx context.Context, name string, args ...string) CommandResult {
	start := time.Now()
	cmd := exec.CommandContext(ctx, name, args...)
	hideWindow(cmd) // implementado en exec_windows.go / exec_other.go

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	res := CommandResult{
		Command: prettyCommand(name, args),
	}
	err := cmd.Run()
	res.Duration = time.Since(start).Truncate(time.Millisecond).String()
	res.Stdout = stdout.String()
	res.Stderr = stderr.String()

	if err != nil {
		res.Error = err.Error()
		if exitErr, ok := err.(*exec.ExitError); ok {
			res.ExitCode = exitErr.ExitCode()
		} else {
			res.ExitCode = -1
		}
		res.Success = false
		return res
	}

	res.ExitCode = 0
	res.Success = true
	return res
}

// runWithOutput es una variante que devuelve stdout y error de Go directamente,
// pensada para los parsers internos del paquete.
func runWithOutput(name string, args ...string) (string, error) {
	res := run(name, args...)
	if !res.Success {
		// Cuando el binario no existe, exec.LookPath ya rellena res.Error con un
		// mensaje claro; lo propagamos.
		msg := strings.TrimSpace(res.Stderr)
		if msg == "" {
			msg = res.Error
		}
		if msg == "" {
			msg = fmt.Sprintf("comando falló con código %d", res.ExitCode)
		}
		return res.Stdout, fmt.Errorf("%s: %s", res.Command, msg)
	}
	return res.Stdout, nil
}

func prettyCommand(name string, args []string) string {
	parts := append([]string{name}, args...)
	for i, p := range parts {
		if strings.ContainsAny(p, " \t\"") {
			parts[i] = fmt.Sprintf("%q", p)
		}
	}
	return strings.Join(parts, " ")
}
