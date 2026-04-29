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

// Note: there is also a perfectly functioning artifactory
// go library: https://github.com/jfrog/jfrog-client-go
// For all more involved use cases, you should use that
// library directly, instead of calling these jf functions.
//
// This is a "poor mans" artifactory integration, intended
// for the simple use cases of just upload or downloading few files.

func runJf(args ...string) error {
	return runJfInDirectory("", args...)
}

func runJfInDirectory(directory string, args ...string) error {
	cmd := exec.Command("jf", append([]string{"rt"}, args...)...)
	if directory != "" {
		cmd.Dir = directory
	}
	return runCommand(cmd)
}

func CleanDirectory(targetDirectory string) error {
	// construct the command arg. If target directory ends with /, then just append *, otherwise append /*, to delete all files in that directory.
	if targetDirectory[len(targetDirectory)-1] == '/' {
		targetDirectory += "*"
	} else {
		targetDirectory += "/*"
	}
	return runJfInDirectory("", "del", "--quiet", targetDirectory)
}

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
	return runJfInDirectory(src, "upload", "*", targetDirectory)
}

// DownloadFile runs `jf rt download artifactorySourceFile localPath` to download a file from Artifactory to the local filesystem.
func DownloadFile(artifactorySourceFile string, localPath string) error {
	return runJf("download", artifactorySourceFile, localPath)
}

// UploadFile runs `jf rt upload localPath artifactoryTargetFile` to upload a file from the local filesystem to Artifactory.
func UploadFile(localPath string, artifactoryTargetFile string) error {
	return runJf("upload", localPath, artifactoryTargetFile)
}
