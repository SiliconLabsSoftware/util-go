/*
Copyright © 2026 Silicon Labs

Detached child process attributes on Windows (ported from Node child_process spawn detached).
*/
//go:build windows

package w_apack

import (
	"os/exec"
	"syscall"
)

func prepareDetachedCmd(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP,
	}
}
