//go:build !windows

package tools

import "os/exec"

// hideWindow does nothing where programs have no console window to hide.
func hideWindow(cmd *exec.Cmd) {}
