/*
Copyright © 2023 Silicon Labs
Author: timotej.ecimovic@silabs.com
*/
package w_dev

import (
	"fmt"
	"os"
	"os/exec"
)

// UploadDirectory runs `jf rt upload '*' targetDirectory` with working directory sourceDirectory,
// so '*' matches every file in that folder. targetDirectory is the Artifactory path (e.g. repo/path/).
func UploadDirectory(sourceDirectory, targetDirectory string) error {
	if sourceDirectory == "" {
		return fmt.Errorf("source directory is empty")
	}
	if targetDirectory == "" {
		return fmt.Errorf("target directory is empty")
	}
	src, err := GetLocalPath(sourceDirectory)
	if err != nil {
		return err
	}
	info, err := os.Stat(src)
	if err != nil {
		return fmt.Errorf("source directory %q: %w", src, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("source path is not a directory: %s", src)
	}
	cmd := exec.Command("jf", "rt", "upload", "*", targetDirectory)
	cmd.Dir = src
	return runCommand(cmd)
}
