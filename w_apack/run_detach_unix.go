/*
Copyright © 2026 Silicon Labs

Detached child process attributes on Unix (ported from Node child_process spawn detached).
*/
//go:build !windows

package w_apack

import (
	"os/exec"
	"syscall"
)

func prepareDetachedCmd(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
}
