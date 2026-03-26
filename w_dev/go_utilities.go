/*
Copyright © 2023 Silicon Labs
Author: timotej.ecimovic@silabs.com
*/
package w_dev

import (
	"archive/zip"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path"
	"github.com/SiliconLabsSoftware/util-go/w_go"
)

// These are various utilities useful for the development-time,
// and CI logic.

func GetLocalPath(relativePath string) (string, error) {
	wd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	return path.Join(wd, relativePath), nil
}

func BuildAndRunGoProgramFromSourceDirectory(program string, srcDir string, version string, distDir string, args ...string) error {
	exeFile, err := BuildGoProgramInSourceDirectory(program, srcDir, version, distDir, "", "")
	if err != nil {
		return err
	}
	cmd := exec.Command(exeFile, args...)
	wd, err := os.Getwd()
	if err != nil {
		return err
	}
	cmd.Dir = path.Join(wd, "..")
	fmt.Printf("Running %s, in directory %s with args: %v\n", exeFile, cmd.Dir, args)
	return runCommand(cmd)
}

func RunGoProgramFromSourceDirectory(srcDir string, args ...string) error {
	var cmd *exec.Cmd
	allArgs := []string{"run", "."}
	if len(args) > 0 {
		allArgs = append(allArgs, args...)
		cmd = exec.Command("go", allArgs...)
	} else {
		cmd = exec.Command("go", allArgs...)
	}

	d, err := GetLocalPath(srcDir)
	if err != nil {
		return err
	}
	cmd.Dir = d
	return runCommand(cmd)
}

// Returns path to created executable, and an error if one occured.
func BuildGoProgramInSourceDirectory(program string, srcDir string, version string, distDir string, goos string, goarch string) (string, error) {
	// Establish dist directory
	dd, err := GetLocalPath(distDir)
	err = w_go.EnsureDirectory(dd)
	if err != nil {
		return "", err
	}

	localOnly := len(goos) == 0 || len(goarch) == 0
	isWindows := goos == "windows"

	postfix := ""
	if isWindows {
		postfix = ".exe"
	}

	d, err := GetLocalPath(srcDir)
	if err != nil {
		return "", err
	}
	cmdDir := path.Join(d, srcDir)

	var destFile string

	if localOnly {
		destFile = path.Join(dd, fmt.Sprintf("%s-%s%s", program, version, postfix))
	} else {
		destFile = path.Join(dd, fmt.Sprintf("%s-%s-%s-%s%s", program, goos, goarch, version, postfix))
	}

	if localOnly {
		fmt.Printf("%v  Building '%v' in %v for local platform => %s\n", w_go.EmojiTool.Emoji(false), program, srcDir, destFile)
	} else {
		fmt.Printf("%v  Building '%v' in %v for os=%s arch=%s => %s\n", w_go.EmojiTool.Emoji(false), program, srcDir, goos, goarch, destFile)
	}

	// Deal with directory
	cmd := exec.Command("go", "build")
	cmd.Dir = cmdDir

	// Deal with environment
	cmd.Env = os.Environ()
	if !localOnly {
		cmd.Env = append(cmd.Env, fmt.Sprintf("%v=%v", "GOOS", goos))
		cmd.Env = append(cmd.Env, fmt.Sprintf("%v=%v", "GOARCH", goarch))
	}
	err = runCommand(cmd)
	if err != nil {
		return "", err
	}

	// Now we copy into the dist directory.
	err = w_go.CopyFile(path.Join(cmd.Dir, program), destFile)
	return destFile, err
}

type Executable struct {
	Os         string
	Arch       string
	BinaryFile string
}

// CreateZipFileOutOfExecutable writes name-version-os-arch.zip next to the built binary.
// The archive contains a single entry: name, or name.exe when Os is windows.
func CreateZipFileOutOfExecutable(executable Executable, name string, version string) (string, error) {
	dir := path.Dir(executable.BinaryFile)
	zipPath := path.Join(dir, fmt.Sprintf("%s-%s-%s-%s.zip", name, version, executable.Os, executable.Arch))

	internalName := name
	if executable.Os == "windows" {
		internalName = name + ".exe"
	}

	src, err := os.Open(executable.BinaryFile)
	if err != nil {
		return "", err
	}
	defer src.Close()

	info, err := src.Stat()
	if err != nil {
		return "", err
	}

	dst, err := os.Create(zipPath)
	if err != nil {
		return "", err
	}
	zw := zip.NewWriter(dst)

	hdr := &zip.FileHeader{
		Name:     internalName,
		Method:   zip.Store,
		Modified: info.ModTime(),
	}
	hdr.SetMode(info.Mode())
	w, err := zw.CreateHeader(hdr)
	if err != nil {
		zw.Close()
		dst.Close()
		return "", err
	}
	if _, err := io.Copy(w, src); err != nil {
		zw.Close()
		dst.Close()
		return "", err
	}
	if err := zw.Close(); err != nil {
		dst.Close()
		return "", err
	}
	if err := dst.Close(); err != nil {
		return "", err
	}
	return zipPath, nil
}

// Returns a list of paths to created executables, and an error if one occured.
func BuildGoProgramInSourceDirectoryForAllPlatforms(program string, srcDir string, version string, distDir string) ([]Executable, error) {
	exeFiles := []Executable{}
	for _, os := range []string{"linux", "darwin", "windows"} {
		for _, arch := range []string{"amd64", "arm64"} {
			exeFile, err := BuildGoProgramInSourceDirectory(program, srcDir, version, distDir, os, arch)
			executable := Executable{
				Os:         os,
				Arch:       arch,
				BinaryFile: exeFile,
			}
			exeFiles = append(exeFiles, executable)
			if err != nil {
				return exeFiles, err
			}
		}
	}
	return exeFiles, nil
}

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

func RunShellScript(path string) error {
	fmt.Printf("%v  Running shell script: %s\n", w_go.EmojiRocket.Emoji(false), path)
	return runCommand(exec.Command("bash", path))
}

func runCommand(cmd *exec.Cmd) error {
	// Run the program and along the way print the output to the console.
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return err
	}

	err = cmd.Start()
	if err != nil {
		return err
	}

	go func() {
		io.Copy(os.Stdout, stdout)
	}()
	go func() {
		io.Copy(os.Stderr, stderr)
	}()
	err = cmd.Wait()
	if err != nil {
		return err
	}
	return nil
}
