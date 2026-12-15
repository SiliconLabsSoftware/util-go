// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_dev

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"

	"github.com/SiliconLabsSoftware/util-go/w_go"
)

// NpmInstall installs the provided npm package in the current working directory.
func NpmInstall(npmPackageName string) error {
	// Ensure local node_modules directory exists because some npm operations expect it.
	if err := os.MkdirAll("node_modules", 0o755); err != nil {
		return err
	}

	cmd := exec.Command("npm", "install", npmPackageName)
	out, err := cmd.CombinedOutput()
	fmt.Printf("npm install %s:\n-----\n%s\n-----\n", npmPackageName, string(out))
	if err != nil {
		return err
	}
	return nil
}

// NpxRun runs the provided command with npx and the given arguments.
func NpxRun(command string, args ...string) error {
	cmd := exec.Command("npx", append([]string{command}, args...)...)
	out, err := cmd.CombinedOutput()
	fmt.Printf("npx %s %v:\n-----\n%s\n-----\n", command, args, string(out))
	if err != nil {
		return err
	}
	return nil
}

// CurlAndPipeToShell downloads a script from url and runs it with Bash.
// Use only with trusted URLs (for example, known install scripts in CI or local tooling).
func CurlAndPipeToShell(url string) error {
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	installScript := string(body)

	file, err := os.CreateTemp("", "downloaded_script")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	defer file.Close()

	_, err = file.WriteString(installScript)
	if err != nil {
		return err
	}

	err = RunShellScript(file.Name())
	if err != nil {
		return err
	}
	return nil
}

// RunShellScript executes the shell script located at the provided path.
func RunShellScript(path string) error {
	fmt.Printf("%v  Running shell script: %s\n", w_go.EmojiRocket.Emoji(false), path)
	return runCommand(exec.Command("bash", path))
}
