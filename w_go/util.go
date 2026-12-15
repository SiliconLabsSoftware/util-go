// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_go

import (
	"fmt"
	"io"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"syscall"
	"time"
)

func Platform() string {
	return runtime.GOOS
}

// Checks the local match.
// TODO: At this point, this is only matching os.
func IsMatchingLocal(os string, arch string) bool {

	// Note: These are backwards compatibility things. They should go away.
	if arch == "linux" {
		// old style
		return IsLocalLinux()
	}
	if arch == "mac" {
		// old style
		return IsLocalMac()
	}
	if arch == "windows" {
		// old style
		return IsLocalWindows()
	}
	// EO Backwards compatibility.

	if IsLocalLinux() && IsOsLinux(os) {
		return true
	}
	if IsLocalWindows() && IsOsWindows(os) {
		return true
	}
	if IsLocalMac() && IsOsMac(os) {
		return true
	}
	return false
}

func IsLocalMac() bool {
	return runtime.GOOS == "darwin"
}

func IsLocalWindows() bool {
	return runtime.GOOS == "windows"
}

func IsLocalLinux() bool {
	return runtime.GOOS == "linux"
}

func IsOsMac(os string) bool {
	return os == "darwin" || os == "mac"
}

func IsOsWindows(os string) bool {
	return os == "windows"
}

func IsOsLinux(os string) bool {
	return os == "linux"
}

func EnsureDirectory(path string) error {
	_, err := os.Stat(path)
	if os.IsNotExist(err) {
		err = os.MkdirAll(path, os.ModePerm)
	}
	return err
}

func PathExists(path string) bool {
	_, err := os.Stat(path)
	if err == nil {
		return true
	} else if os.IsNotExist(err) {
		return false
	} else {
		return true
	}
}

// When this process is terminated, the file is removed.
func RemoveFileUponTermination(file string) {
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigs
		os.Remove(file)
		os.Exit(0)
	}()
}

// LineConsumer func - used to deliver progress to UI / stdout
type LineConsumer func(string)

// WGoLineConsumer pointer to LineConsumer func
var wGoLineConsumer LineConsumer

// SetLineConsumer func - used to set a pointer to LineConsumer
func SetLineConsumer(f LineConsumer) {
	wGoLineConsumer = f
}

// DoPrint func
func DoPrint(s string) {
	if wGoLineConsumer != nil {
		wGoLineConsumer(s)
	} else if s[len(s)-1] == byte('\n') || s[len(s)-1] == byte('\r') {
		fmt.Print(s)
	} else {
		fmt.Println(s)
	}
}

var logger *log.Logger

func logToFile(s string) {
	if logger == nil {
		f, err := os.OpenFile("grab.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			log.Fatalf("failed to open file: %v", err)
		}
		logger = log.New(f, "", log.Ldate|log.Ltime|log.Lshortfile)
	}

	if logger != nil {
		logger.Println(s)
	}
}

// Create backup files name by adding _YYYYMMDD_HHMMSS to the name of the file, preserving the extension.
// If n > 0, then it adds _n as well, but if n is 0, then it does not consider it.
func CreateBackupFileName(path string, n int) string {
	dir := filepath.Dir(path)
	name := filepath.Base(path)
	ext := filepath.Ext(name)
	var newName string
	if n > 0 {
		newName = fmt.Sprintf("%s_%s_%d%s", name[:len(name)-len(ext)], time.Now().Format("20060102_030405"), n, ext)
	} else {
		newName = fmt.Sprintf("%s_%s%s", name[:len(name)-len(ext)], time.Now().Format("20060102_030405"), ext)
	}
	return filepath.Join(dir, newName)
}

// Copies a file from source to destination, ensuring the permissions
// along the way, so this is a useful way to copy executables around
// during the build stage.
func CopyFile(src string, dst string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("failed to open source file: %w", err)
	}
	defer sourceFile.Close() // Ensure the source file is closed

	destinationFile, err := os.Create(dst)
	if err != nil {
		return fmt.Errorf("failed to create destination file: %w", err)
	}
	defer destinationFile.Close() // Ensure the destination file is closed

	_, err = io.Copy(destinationFile, sourceFile)
	if err != nil {
		return fmt.Errorf("failed to copy file: %w", err)
	}

	err = destinationFile.Sync()
	if err != nil {
		return fmt.Errorf("failed to sync destination file: %w", err)
	}

	info, err := os.Stat(src)
	if err != nil {
		return fmt.Errorf("failed to get source file info: %w", err)
	}

	err = os.Chmod(dst, info.Mode().Perm())
	if err != nil {
		return fmt.Errorf("failed to set file permissions: %w", err)
	}

	return nil
}

func IsInsideGithubActions() bool {
	return os.Getenv("GITHUB_ACTIONS") == "true"
}
