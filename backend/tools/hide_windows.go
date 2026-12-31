//go:build windows

package tools

import (
	"os/exec"
	"syscall"
)

// hideWindow keeps a child program from opening a console window of its
// own on Windows.
func hideWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
}
