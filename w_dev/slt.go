/*
Copyright © 2023 Silicon Labs
Author: timotej.ecimovic@silabs.com
*/
package w_dev

import (
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"

	"github.com/SiliconLabsSoftware/util-go/w_go"
	"github.com/SiliconLabsSoftware/util-go/w_pkg"
)

// Utilities to interact with the SLT.

// This is where slt installs are.
const artifactorySubPath = "v6/update-sites/daily/tools/slt/"

// This is where this logic will install slt, relative to your home directory.
const sltInstallationLocation = ".silabs/.slt/"

type SltContext struct {
	sltBinaryLocation string
}

func (ctx *SltContext) BinaryLocation() string {
	return ctx.sltBinaryLocation
}

func (ctx *SltContext) InstallPackages(pkg ...string) (string, error) {
	args := []string{"install"}
	args = append(args, pkg...)
	return ctx.Run(args...)
}

func (ctx *SltContext) InstallRecipe(recipeFile string) (string, error) {
	return ctx.Run("install", "-f", recipeFile)
}

func (ctx *SltContext) Run(args ...string) (string, error) {
	cmd := exec.Command(ctx.BinaryLocation(), args...)
	cmd.Env = append(os.Environ(), "SLT_CI=true")
	output, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return string(output), nil
}

func (ctx *SltContext) RunAndPrintVersion() (string, error) {
	return ctx.Run("--version")
}

func getSltArtifactoryUrlForLocalPlatform() string {
	filename := "slt-cli_" + runtime.GOOS + "_" + runtime.GOARCH + ".zip"
	fullUrl := w_pkg.GetGlobalDistroRoot() + artifactorySubPath + filename
	return fullUrl
}

// Locates SLT binary. Returns ni for context if not found.
func SltLocate() (*SltContext, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	binary := filepath.Join(homeDir, sltInstallationLocation, "slt")
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}
	if _, err := os.Stat(binary); os.IsNotExist(err) {
		return nil, nil
	}
	return &SltContext{sltBinaryLocation: binary}, nil
}

// Installs SLT into the target directory. Returns SLT context you can use, or error.
func SltGet() (*SltContext, error) {

	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	destinationDirectory := filepath.Join(homeDir, sltInstallationLocation)
	if _, err := os.Stat(destinationDirectory); os.IsNotExist(err) {
		if err := os.MkdirAll(destinationDirectory, 0755); err != nil {
			return nil, err
		}
	}

	downloadedZipFile := path.Join(destinationDirectory, "slt-cli.zip")
	err = w_go.DownloadFileFromUrl(getSltArtifactoryUrlForLocalPlatform(), downloadedZipFile, nil, "")
	if err != nil {
		return nil, err
	}
	zipDir := path.Dir(downloadedZipFile)
	err = w_go.Unzip(downloadedZipFile, zipDir)
	if err != nil {
		return nil, err
	}

	binary := path.Join(zipDir, "slt")
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}
	return &SltContext{sltBinaryLocation: binary}, nil
}
