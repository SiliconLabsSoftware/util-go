//go:build windows

// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

// Detached child process attributes on Windows (ported from Node child_process spawn detached).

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
