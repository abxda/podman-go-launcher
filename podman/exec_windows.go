//go:build windows

package podman

import (
	"os/exec"
	"syscall"
)

// hideWindow evita que se abra una consola al lanzar binarios CLI desde una
// app GUI. CREATE_NO_WINDOW = 0x08000000.
func hideWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: 0x08000000,
	}
}
