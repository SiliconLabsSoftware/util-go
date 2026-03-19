/*
Copyright © 2024 Silicon Labs
*/
package w_pkg

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"silabs/wing/w_api"
	"silabs/wing/w_go"
)

const apackLink = `{"version":"2","link":[{"type":"search"}]}`

var (
	readRemoteInfoFn      = ReadRemoteInfo
	downloadFileFromUrlFn = w_go.GrabDownloadFileFromUrl
)

func installContentPath(p *w_api.WingLocalPackage) string {
	if p.Content == "" {
		return p.InstallPath
	}
	return filepath.Join(p.InstallPath, p.Content)
}

// InstallPackage - the new implementation for package installation
// implemented according to SLT Archive Pkgs distribution requirements: https://confluence.silabs.com/display/SS/SLT+Archive+Packages+Distribution
func InstallPackage(pkgId string, version string, forceClean bool, requiredTags []string, sec *w_go.DownloadOptions,
	siteArray []*w_api.WingSite, localInfo *w_api.WingLocalInfo, installPkg *w_api.WingPackage) (*w_api.WingLocalPackage, error) {
	var err error
	if localInfo == nil {
		if localInfo, err = ReadLocalInfo(); err != nil {
			return nil, err
		}
	}
	if installPkg == nil {
		if siteArray == nil {
			siteArray, _, err = readRemoteInfoFn()
			if err != nil {
				return nil, err
			}
		}
		installPkg, err = SearchClosestPackage(pkgId, version, requiredTags, siteArray, false)
		if err != nil {
			return nil, err
		}
	}

	if w_go.GetCancelToken() {
		return nil, nil
	}

	//first - some basic checks
	installPkgSemVer, err := ParseVersion(installPkg.Version)
	if err != nil {
		return nil, fmt.Errorf("archive Package %s, version %s: must be semantic version, parsing error: %s",
			installPkg.Id, installPkg.Version, err.Error())
	}
	archiveExtension := getExtension(installPkg.Url)
	if archiveExtension == "" {
		return nil, fmt.Errorf("archive Package %s, version %s, url: %s - unsupported archive",
			installPkg.Id, installPkg.Version, installPkg.Url)
	}

	//now let's determine how to install this package:
	//if pkg.ForceClean == true - that package shall overwrite previous one:
	//	search for the latest version of already installed pkg and overwrite it
	if installPkg.ForceClean {
		return installPkgSingleVersion(localInfo, installPkg, forceClean, installPkgSemVer, archiveExtension, sec)
	}
	return installPkgMultiVersion(localInfo, installPkg, forceClean, archiveExtension, sec)
}

// single version pkg - only one version can be installed:
// next version cleans previous installation
func installPkgSingleVersion(
	localInfo *w_api.WingLocalInfo,
	installPkg *w_api.WingPackage,
	forceClean bool,
	installPkgSemVer *WingVersion,
	archiveExtension string,
	sec *w_go.DownloadOptions) (*w_api.WingLocalPackage, error) {
	var targetPkg *w_api.WingLocalPackage
	var err error
	targetPkgSemVer, _ := ParseVersion("0.0.0")

	for i, localPkg := range localInfo.Packages {
		if localPkg.Id == installPkg.Id {
			localPkgSemVer, err := ParseVersion(localPkg.Version)
			if err != nil {
				return nil, fmt.Errorf("archive Local Package %s, version %s: must be semantic version, parsing error: %s",
					localPkg.Id, localPkg.Version, err.Error())
			}
			if localPkg.Id == installPkg.Id && targetPkgSemVer.Compare(localPkgSemVer) < 0 {
				targetPkgSemVer = localPkgSemVer
				targetPkg = localInfo.Packages[i]
			}
		}
	} //for
	//we found packge to overwrite
	if targetPkg != nil {
		//check if installed version is older than new one; if forceClean is set - skip this check
		if !forceClean {
			compareRes := installPkgSemVer.Compare(targetPkgSemVer)
			if compareRes <= 0 {
				if _, err = os.Stat(installContentPath(targetPkg)); err == nil {
					if compareRes == 0 {
						w_go.DoPrint(fmt.Sprintf("Package %s, version already installed: %s; %s\n", targetPkg.Id, targetPkg.Version, installContentPath(targetPkg)))
						return targetPkg, nil
					}
					w_go.DoPrint(fmt.Sprintf("Package %s, newer version already installed: %s; %s\n", targetPkg.Id, targetPkg.Version, installContentPath(targetPkg)))
					return targetPkg, nil
				}
			}
		}
	} else {
		targetPkg = &w_api.WingLocalPackage{
			Id:                 installPkg.Id,
			Name:               installPkg.Name,
			Os:                 installPkg.Os,
			Arch:               installPkg.Arch,
			Version:            installPkg.Version,
			Build:              installPkg.Build,
			Content:            installPkg.Content,
			ReadmeUrl:          installPkg.ReadmeUrl,
			Tags:               installPkg.Tags,
			ForceClean:         installPkg.ForceClean,
			IndependentPackage: installPkg.IndependentPackage,
			CompatibleVersion:  installPkg.CompatibleVersion,
		}
	}
	//download zip
	//	1. remove previously downloaded archive - if any
	if _, err = os.Stat(targetPkg.DownloadFile); err == nil {
		if err = os.Remove(targetPkg.DownloadFile); err != nil {
			return nil, err
		}
	}
	//	2. download archive
	archiveFile, err := downloadArchive(installPkg, sec, "")
	if err != nil {
		return nil, err
	}

	if w_go.GetCancelToken() {
		return nil, nil
	}

	//unpack
	// 1. create new folder
	// 	if site.json specifies folder name - use it
	destinationDir := DownloadCacheDirectory()
	installDir := ""
	if archiveExtension == "*" {
		destinationDir = filepath.Join(DownloadCacheDirectory(), installPkg.Id)
		installDir = destinationDir
		if _, err := os.Stat(destinationDir); err != nil {
			if err = os.MkdirAll(destinationDir, os.ModePerm); err != nil {
				return nil, err
			}
		}
	} else if installPkg.Dir != "" && installPkg.Dir != "." {
		//site.json defined folder for us
		installDir = filepath.Join(DownloadCacheDirectory(), installPkg.Dir)
	} else if installPkg.Dir == "." {
		//this is zip bomb
		destinationDir = filepath.Join(DownloadCacheDirectory(), installPkg.Id)
		installDir = destinationDir
	} else {
		var subFolder string
		if archiveExtension == "zip" {
			subFolder, err = w_go.GetFolderFromZip(archiveFile)
			if err != nil {
				return nil, fmt.Errorf("%s error reading .zip %s: %s", installPkg.Id, archiveFile, err.Error())
			}
			if subFolder == "" {
				subFolder = installPkg.Id
			}
		} else {
			subFolder = installPkg.Id
		}
		if strings.EqualFold(installPkg.Id, subFolder) {
			installDir = filepath.Join(DownloadCacheDirectory(), installPkg.Id)
			destinationDir = DownloadCacheDirectory()
		} else {
			installDir = filepath.Join(DownloadCacheDirectory(), installPkg.Id, subFolder)
			destinationDir = filepath.Join(DownloadCacheDirectory(), installPkg.Id)
		}
	}
	//2. unpack
	if archiveExtension == "emz" {
		filename := filepath.Base(archiveFile)
		destinationFile := filepath.Join(destinationDir, filename)
		if _, err := os.Stat(destinationDir); err != nil {
			if err = os.MkdirAll(destinationDir, 0755); err != nil {
				return nil, err
			}
		}
		err = os.Rename(archiveFile, destinationFile)
		if err != nil {
			return nil, err
		}
		targetPkg.DownloadFile = destinationFile
		targetPkg.InstallPath = destinationFile
	} else if err = doUnpack(archiveFile, destinationDir); err != nil {
		return nil, err
	}

	if w_go.GetCancelToken() {
		return nil, nil
	}

	//update local info
	targetPkg.Version = installPkg.Version
	targetPkg.InstallPath = installDir
	targetPkg.ForceClean = installPkg.ForceClean
	targetPkg.DownloadFile = archiveFile
	targetPkg.CompatibleVersion = installPkg.CompatibleVersion
	targetPkg.IndependentPackage = installPkg.IndependentPackage

	found := false
	for idx := range localInfo.Packages {
		if targetPkg.Id == localInfo.Packages[idx].Id {
			localInfo.Packages[idx].InstallPath = targetPkg.InstallPath
			localInfo.Packages[idx].DownloadFile = targetPkg.DownloadFile
			localInfo.Packages[idx].ForceClean = targetPkg.ForceClean
			localInfo.Packages[idx].CompatibleVersion = targetPkg.CompatibleVersion
			localInfo.Packages[idx].IndependentPackage = targetPkg.IndependentPackage
			found = true
		}
	}
	if !found {
		localInfo.Packages = append(localInfo.Packages, targetPkg)
	}
	if err = WriteLocalInfo(localInfo); err != nil {
		return nil, err
	}
	return targetPkg, nil
}

func installPkgMultiVersion(
	localInfo *w_api.WingLocalInfo,
	installPkg *w_api.WingPackage,
	forceClean bool,
	archiveExtension string,
	sec *w_go.DownloadOptions) (*w_api.WingLocalPackage, error) {
	var targetPkg *w_api.WingLocalPackage
	var err error

	//if multiple versions are supported:
	//	check if the required version already installed
	if !forceClean {
		for _, localPkg := range localInfo.Packages {
			if localPkg.Id == installPkg.Id && localPkg.Version == installPkg.Version {
				if _, err = os.Stat(installContentPath(localPkg)); err == nil {
					w_go.DoPrint(fmt.Sprintf("Package %s, version already installed: %s; %s\n", localPkg.Id, localPkg.Version, installContentPath(localPkg)))
					return localPkg, nil
				}
			}
		} //for
	}
	// define unqiue file download name
	skipDownload := false
	archiveFile := ""
	if archiveExtension == "*" {
		skipDownload = true
	} else {
		archiveFile = filepath.Join(DownloadCacheDirectory(), fmt.Sprintf("%s-v%s.%s", installPkg.Id, installPkg.Version, archiveExtension))
		if _, err = os.Stat(archiveFile); err == nil {
			if forceClean {
				os.Remove(archiveFile)
			} else {
				if archiveExtension == "zip" {
					r, err := zip.OpenReader(archiveFile)
					if r != nil {
						r.Close()
					}
					if err != nil {
						os.Remove(archiveFile)
					} else {
						w_go.DoPrint(fmt.Sprintf("File %s already exists, skipping downloading\n", archiveFile))
						skipDownload = true
					}
				} else {
					skipDownload = true
				}
			}
		}
	}
	targetPkg = &w_api.WingLocalPackage{
		Id:                 installPkg.Id,
		Name:               installPkg.Name,
		Os:                 installPkg.Os,
		Arch:               installPkg.Arch,
		Version:            installPkg.Version,
		Build:              installPkg.Build,
		Content:            installPkg.Content,
		ReadmeUrl:          installPkg.ReadmeUrl,
		Tags:               installPkg.Tags,
		DownloadFile:       archiveFile,
		IndependentPackage: installPkg.IndependentPackage,
		CompatibleVersion:  installPkg.CompatibleVersion,
	}
	if !skipDownload {
		if _, err := downloadArchive(installPkg, sec, archiveFile); err != nil {
			return nil, err
		}
	}

	if w_go.GetCancelToken() {
		return nil, nil
	}

	//get unique folder name
	var folderName string
	var destinationDir string
	var installDir string

	if archiveExtension == "*" {
		destinationDir = filepath.Join(DownloadCacheDirectory(), fmt.Sprintf("%s-v%s", installPkg.Id, installPkg.Version))
		installDir = destinationDir
		if _, err := os.Stat(destinationDir); err != nil {
			if err = os.MkdirAll(destinationDir, os.ModePerm); err != nil {
				return nil, err
			}
		}
	} else if installPkg.Dir != "" && installPkg.Dir != "." {
		folderName = installPkg.Dir
		destinationDir = DownloadCacheDirectory()
		installDir = filepath.Join(DownloadCacheDirectory(), folderName)
	} else if installPkg.Dir == "." {
		folderName = fmt.Sprintf("%s-v%s", installPkg.Id, installPkg.Version)
		destinationDir = filepath.Join(DownloadCacheDirectory(), folderName)
		installDir = destinationDir
	} else {
		//we shall define folder and subfolder
		folderName = fmt.Sprintf("%s-v%s", installPkg.Id, installPkg.Version)
		var subFolder string
		if archiveExtension == "zip" {
			subFolder, err = w_go.GetFolderFromZip(archiveFile)
			if err != nil {
				return nil, fmt.Errorf("%s error reading .zip %s: %s", installPkg.Id, archiveFile, err.Error())
			}
			if subFolder == "" {
				subFolder = installPkg.Id
			}
		} else {
			subFolder = installPkg.Id
		}
		installDir = filepath.Join(DownloadCacheDirectory(), folderName, subFolder)
		destinationDir = filepath.Join(DownloadCacheDirectory(), folderName)
	}
	targetPkg.InstallPath = installDir

	skipUnzipping := false
	if archiveExtension == "*" {
		skipUnzipping = true
	} else if _, err := os.Stat(installContentPath(targetPkg)); err == nil {
		// remove previous folder if forceClean, skip unzip otherwise
		if forceClean {
			os.RemoveAll(installContentPath(targetPkg))
		} else {
			w_go.DoPrint(fmt.Sprintf("Folder %s already exists, skipping unzipping\n", installContentPath(targetPkg)))
			skipUnzipping = true
		}
	}
	if archiveExtension == "emz" {
		skipUnzipping = true
		filename := filepath.Base(archiveFile)
		destinationFile := filepath.Join(destinationDir, filename)
		if _, err := os.Stat(destinationDir); err != nil {
			if err = os.MkdirAll(destinationDir, 0755); err != nil {
				return nil, err
			}
		}
		err = os.Rename(archiveFile, destinationFile)
		if err != nil {
			return nil, err
		}
		targetPkg.DownloadFile = destinationFile
		targetPkg.InstallPath = destinationFile
	}
	if !skipUnzipping {
		//3. unzip
		if err = doUnpack(archiveFile, destinationDir); err != nil {
			return nil, err
		}
	}

	if w_go.GetCancelToken() {
		return nil, nil
	}

	// in case it is SLT defined folder - add apack-link.json file to it if not exists
	if installPkg.Dir == "" && archiveExtension != "*" {
		apackLinkFilename := filepath.Join(destinationDir, "apack-link.json")
		if _, err := os.Stat(apackLinkFilename); errors.Is(err, os.ErrNotExist) {
			if err = os.WriteFile(apackLinkFilename, []byte(apackLink), os.ModePerm); err != nil {
				return nil, fmt.Errorf("%s filewrite error :%s", apackLink, err.Error())
			}
		}
	}

	//update local info
	found := false
	for idx := range localInfo.Packages {
		if targetPkg.Id == localInfo.Packages[idx].Id && targetPkg.Version == localInfo.Packages[idx].Version {
			localInfo.Packages[idx].InstallPath = targetPkg.InstallPath
			localInfo.Packages[idx].DownloadFile = targetPkg.DownloadFile
			localInfo.Packages[idx].Version = targetPkg.Version
			localInfo.Packages[idx].IndependentPackage = targetPkg.IndependentPackage
			localInfo.Packages[idx].CompatibleVersion = targetPkg.CompatibleVersion
			found = true
			break
		}
	}
	if !found {
		localInfo.Packages = append(localInfo.Packages, targetPkg)
	}
	if err = WriteLocalInfo(localInfo); err != nil {
		return nil, err
	}
	return targetPkg, nil
}

func downloadArchive(downloadPkg *w_api.WingPackage, sec *w_go.DownloadOptions, filename string) (string, error) {
	if downloadPkg.Url == "*" {
		return "", nil
	}
	if filename == "" {
		url, err := url.Parse(downloadPkg.Url)
		if err != nil {
			return "", fmt.Errorf("package %s; parsing URL %s error: %s", downloadPkg.Id, downloadPkg.Url, err.Error())
		}
		filename = filepath.Join(DownloadCacheDirectory(), filepath.Base(url.Path))
	}
	if sec == nil {
		sec = w_go.DefaultSecurityOptions()
	}
	startTime := time.Now()
	if err := downloadFileFromUrlFn(downloadPkg.Url, filename, sec, downloadPkg.Hash); err != nil {
		return "", errors.Join(err, os.Remove(filename))
	}
	elapsed := time.Since(startTime)
	w_go.DoPrint(fmt.Sprintf("Package %s downloaded in %.3f seconds\n", downloadPkg.Id, elapsed.Seconds()))
	return filename, nil
}

// Unpack .tar.bz, .tar.gz or .tar.xz files
// This part knowingly depends on the external `tar` command. If you don't have it installed,
// tough luck. Lesson: don't package .tar.gz files for Windows. I don't know about Macs, but
// generally Linuxes will be ok.
func doUnpackTar(tar string, destDir string, compressionChar string) error {
	w_go.DoPrint(fmt.Sprintf("doUnpackTar tar %s to destDir %s compressionChar: %s\n", tar, destDir, compressionChar))
	arg := fmt.Sprintf("-x%vf", compressionChar)
	cmd := exec.Command("tar", arg, tar)
	cmd.Dir = destDir
	// Capture stderr to get actual error messages
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		// Include stderr in error message
		stderrMsg := strings.TrimSpace(stderr.String())
		if stderrMsg != "" {
			return fmt.Errorf("tar extraction failed: %w; stderr: %s", err, stderrMsg)
		}
		return fmt.Errorf("tar extraction failed: %w", err)
	}
	return nil
}

func doUnpack(archiveFile string, destinationDir string) error {
	if archiveFile == "" {
		return nil
	}

	w_go.DoPrint(fmt.Sprintf("Unpacking %s to %s\n", archiveFile, destinationDir))

	if _, err := os.Stat(destinationDir); err != nil {
		if err = os.MkdirAll(destinationDir, 0755); err != nil {
			return err
		}
	}

	var err error
	if strings.HasSuffix(archiveFile, ".zip") {
		err = w_go.Unzip(archiveFile, destinationDir)
	} else if strings.HasSuffix(archiveFile, ".tar.bz") || strings.HasSuffix(archiveFile, ".tbz") {
		err = doUnpackTar(archiveFile, destinationDir, "j")
	} else if strings.HasSuffix(archiveFile, ".tar.xz") || strings.HasSuffix(archiveFile, ".txz") {
		err = doUnpackTar(archiveFile, destinationDir, "J")
	} else if strings.HasSuffix(archiveFile, ".tar.gz") || strings.HasSuffix(archiveFile, ".tgz") {
		err = doUnpackTar(archiveFile, destinationDir, "z")
	} else {
		return fmt.Errorf("%s - unsupported archive", archiveFile)
	}
	if err != nil {
		// Current: errors.Join(err, os.Remove(archiveFile))
		// Better: Preserve the original error context
		removeErr := os.Remove(archiveFile)
		if removeErr != nil {
			return fmt.Errorf("extraction failed: %w; also failed to remove archive: %v", err, removeErr)
		}
		return fmt.Errorf("extraction failed: %w", err)
	}

	if w_go.GetCancelToken() {
		os.RemoveAll(destinationDir)
	}
	return nil
}

func getExtension(url string) string {
	if url == "*" {
		return "*"
	}
	if strings.HasSuffix(url, ".zip") {
		return "zip"
	}
	if strings.HasSuffix(url, ".tar.bz") {
		return "tar.bz"
	}
	if strings.HasSuffix(url, ".tbz") {
		return "tbz"
	}
	if strings.HasSuffix(url, ".tar.xz") {
		return "tar.xz"
	}
	if strings.HasSuffix(url, ".txz") {
		return "txz"
	}
	if strings.HasSuffix(url, ".tar.gz") {
		return "tar.gz"
	}
	if strings.HasSuffix(url, ".tgz") {
		return "tgz"
	}
	if strings.HasSuffix(url, ".emz") {
		return "emz"
	}
	return ""
}
