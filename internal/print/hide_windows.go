//go:build windows

package print

import (
	"os/exec"
	"syscall"
)

// hideWindow stops a console window flashing up when the GUI app shells out.
func hideWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000} // CREATE_NO_WINDOW
}
