/*
Copyright © 2023 Silicon Labs
Author: timotej.ecimovic@silabs.com
*/

package w_dev

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/SiliconLabsSoftware/util-go/w_go"
	"github.com/SiliconLabsSoftware/util-go/w_pkg"
)

// This is where this logic will install slt, relative to your home directory.
const sltInstallationLocation = ".silabs/.slt/"
const sltInfoFileName = "slt-info.json"

type SltContext struct {
	sltBinaryLocation string
}

// SltInstallInfo records how the local SLT binary was installed (see slt-info.json).
type SltInstallInfo struct {
	SourceURL  string `json:"sourceUrl"`
	UpdateSite string `json:"updateSite"`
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
	var stdoutBuf, stderrBuf bytes.Buffer
	cmd.Stdout = io.MultiWriter(os.Stdout, &stdoutBuf)
	cmd.Stderr = io.MultiWriter(os.Stderr, &stderrBuf)
	if err := cmd.Run(); err != nil {
		combined := strings.TrimSpace(stdoutBuf.String() + "\n" + stderrBuf.String())
		if combined != "" {
			return "", fmt.Errorf("slt %s: %w\n%s", strings.Join(args, " "), err, combined)
		}
		return "", fmt.Errorf("slt %s: %w", strings.Join(args, " "), err)
	}
	return stdoutBuf.String(), nil
}

func (ctx *SltContext) RunAndPrintVersion() (string, error) {
	return ctx.Run("--version")
}

func (ctx *SltContext) sltInfoFilePath() string {
	return filepath.Join(filepath.Dir(ctx.sltBinaryLocation), sltInfoFileName)
}

// ReadInstallInfo reads slt-info.json from the directory containing the SLT binary.
func (ctx *SltContext) ReadInstallInfo() (SltInstallInfo, error) {
	var info SltInstallInfo
	data, err := os.ReadFile(ctx.sltInfoFilePath())
	if err != nil {
		return info, err
	}
	if err := json.Unmarshal(data, &info); err != nil {
		return info, err
	}
	return info, nil
}

func writeSltInstallInfo(installDir string, info SltInstallInfo) error {
	infoJSON, err := json.MarshalIndent(info, "", "  ")
	if err != nil {
		return err
	}
	infoPath := path.Join(installDir, sltInfoFileName)
	return os.WriteFile(infoPath, append(infoJSON, '\n'), 0644)
}

func sltInstallDir() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(homeDir, sltInstallationLocation), nil
}

// Locates SLT binary. Returns ni for context if not found.
func SltLocate() (*SltContext, error) {
	destinationDirectory, err := sltInstallDir()
	if err != nil {
		return nil, err
	}
	binary := filepath.Join(destinationDirectory, "slt")
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}
	if _, err := os.Stat(binary); os.IsNotExist(err) {
		return nil, nil
	}
	return &SltContext{sltBinaryLocation: binary}, nil
}

// SltConfigure writes slt_default.ini next to the SLT binary for the given update site,
// so subsequent SLT operations (e.g. install) use that site.
func (ctx *SltContext) SltConfigure(updateSite w_pkg.SltUpdateSite) error {
	sltIniFilePath := path.Join(filepath.Dir(ctx.sltBinaryLocation), "slt_default.ini")
	err := os.WriteFile(sltIniFilePath, []byte(updateSite.SltDefaultIniContent()), 0644)
	if err != nil {
		return err
	}
	fmt.Printf("%s was programmatically rewritten and may be out of sync with the ini file downloaded from the update site. Incompatibilities are possible.\n",
		sltIniFilePath)
	return nil
}

func SltGet(updateSite w_pkg.SltUpdateSite) (*SltContext, error) {
	// Installs SLT into the target directory. Returns SLT context you can use, or error.

	destinationDirectory, err := sltInstallDir()
	if err != nil {
		return nil, err
	}
	if _, err := os.Stat(destinationDirectory); os.IsNotExist(err) {
		if err := os.MkdirAll(destinationDirectory, 0755); err != nil {
			return nil, err
		}
	}

	sourceURL := updateSite.SltUrl()
	downloadedZipFile := path.Join(destinationDirectory, "slt-cli.zip")
	err = w_go.DownloadFileFromUrl(sourceURL, downloadedZipFile, nil, "")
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

	if err := writeSltInstallInfo(zipDir, SltInstallInfo{
		SourceURL:  sourceURL,
		UpdateSite: updateSite.Path,
	}); err != nil {
		return nil, err
	}

	return &SltContext{sltBinaryLocation: binary}, nil
}

// SltRemove deletes the SLT installation directory used by SltGet.
// If the directory is already absent, this is a no-op.
func SltRemove() error {
	destinationDirectory, err := sltInstallDir()
	if err != nil {
		return err
	}
	return os.RemoveAll(destinationDirectory)
}
