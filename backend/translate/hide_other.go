//go:build !windows

package translate

import "os/exec"

// hideWindow does nothing where programs have no console window to hide.
func hideWindow(cmd *exec.Cmd) {}
