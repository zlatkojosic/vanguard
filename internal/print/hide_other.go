//go:build !windows

package print

import "os/exec"

func hideWindow(*exec.Cmd) {}
