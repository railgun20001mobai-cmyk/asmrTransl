//go:build windows

package translate

import (
	"os/exec"
	"syscall"
)

// hideWindow keeps the model server from opening a console window.
func hideWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
}
