//go:build !windows

package podman

import "os/exec"

// hideWindow es no-op fuera de Windows.
func hideWindow(_ *exec.Cmd) {}
