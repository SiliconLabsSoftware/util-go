// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_pkg

import (
	"fmt"
	"github.com/SiliconLabsSoftware/util-go/w_go"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type PackageSpecifier struct {
	PackageId    string
	Version      string
	RequiredTags []string
}

// preparePackageDownload checks the download cache for a resolved package and
// determines whether an actual download is needed. Returns the destination file
// path and a boolean indicating whether the file still needs to be downloaded.
func preparePackageDownload(pkg *WingPackage, sec *w_go.DownloadOptions, forceClean bool) (string, bool, error) {
	u, err := url.Parse(pkg.Url)
	if err != nil {
		return "", false, fmt.Errorf("package %s; parsing URL %s error: %s", pkg.Id, pkg.Url, err.Error())
	}
	destinationFileName := filepath.Join(DownloadCacheDirectory(), filepath.Base(u.Path))

	if _, err = os.Stat(destinationFileName); err == nil {
		if sec.NoRedownload() {
			fmt.Printf("Package file %v has already been downloaded. Skipping download because of --no-redownload argument.\n", destinationFileName)
			return destinationFileName, false, nil
		}

		var hashMatches bool = false
		if len(pkg.Hash) > 0 {
			hashMatches, err = w_go.HashFileMatches(destinationFileName, pkg.Hash)
			if err != nil {
				hashMatches = false
			}
		}

		if hashMatches && !forceClean {
			fmt.Printf("Package file %v has already been downloaded. Skipping download.\n", destinationFileName)
			return destinationFileName, false, nil
		}
		if err = os.Remove(destinationFileName); err != nil {
			return "", false, err
		}
	}

	return destinationFileName, true, nil
}

// This method returns the package object, the destination file name and an error.
func DownloadSpecifiedPackage(spec PackageSpecifier, sec *w_go.DownloadOptions,
	siteArray []*WingSite, forceClean bool) (*WingPackage, string, error) {
	fmt.Println("Retrieving a list of available packages...")
	var err error
	if siteArray == nil {
		siteArray, _, err = ReadRemoteInfo()
		if err != nil {
			return nil, "", err
		}
	}
	pkg, err := SearchClosestPackageWithOverride(spec.PackageId, spec.Version, spec.RequiredTags, siteArray, false, sec.GetOverrideOs(), sec.GetOverrideArch())
	if err != nil {
		return nil, "", err
	}

	destinationFileName, needsDownload, err := preparePackageDownload(pkg, sec, forceClean)
	if err != nil {
		return nil, "", err
	}
	if !needsDownload {
		return pkg, destinationFileName, nil
	}

	if sec == nil {
		sec = w_go.DefaultSecurityOptions()
	}
	err = w_go.DownloadFileFromUrl(pkg.Url, destinationFileName, sec, pkg.Hash)
	if err != nil {
		return pkg, "", err
	}
	return pkg, destinationFileName, nil
}

func DownloadIndividualPackage(packageId string, version string, requiredTags []string, sec *w_go.DownloadOptions,
	siteArray []*WingSite, forceClean bool) (*WingPackage, string, error) {
	return DownloadSpecifiedPackage(PackageSpecifier{
		PackageId:    packageId,
		Version:      version,
		RequiredTags: requiredTags,
	}, sec, siteArray, forceClean)
}

func unpackZip(pkg *WingPackage, zipFile string, forceClean bool) (string, error) {
	var destDir string
	var installDir string

	if pkg.Dir == "." {
		// Archive has no containing directory (dir "."); install under a dedicated package directory.
		destDir = filepath.Join(filepath.Dir(zipFile), pkg.Id)
		installDir = destDir
	} else {
		destDir = filepath.Join(filepath.Dir(zipFile))
		if pkg.Dir == "" {
			installDir = filepath.Join(destDir, pkg.Id)
		} else {
			installDir = filepath.Join(destDir, pkg.Dir)
		}
	}

	// Now check if content is specified and if it exists.
	if len(pkg.Content) > 0 {
		targetFile := filepath.Join(installDir, pkg.Content)
		if w_go.PathExists(targetFile) {
			if !forceClean {
				fmt.Printf("Package file %v has already been unpacked. Skipping unpack.\n", targetFile)
				return installDir, nil
			}
			if err := os.RemoveAll(targetFile); err != nil {
				return "", err
			}
		}
	} else {
		if w_go.PathExists(installDir) {
			if !forceClean {
				fmt.Printf("Directory %v has already been unpacked. Skipping unpack.\n", installDir)
				return installDir, nil
			}
			fmt.Printf("Removing previous installation %s\n", installDir)
			if err := os.RemoveAll(installDir); err != nil {
				return "", err
			}
		}
		if pkg.Dir == "." || pkg.Dir == "" {
			if !w_go.PathExists(installDir) {
				err := os.Mkdir(installDir, os.ModePerm)
				if err != nil {
					return "", err
				}
			}
		}
	}

	fmt.Printf("Unzipping %s to %s\n", zipFile, destDir)
	err := w_go.Unzip(zipFile, destDir)
	if err != nil {
		return "", err
	}
	return installDir, nil
}

// Unpack .tar.bz, .tar.gz or .tar.xz files.
// Depends on the external `tar` command. Prefer zip archives for Windows packages;
// Linux environments typically provide tar.
func unpackTar(pkg *WingPackage, file string, forceClean bool, compressionChar string) (string, error) {
	var destDir string
	var installDir string
	if pkg.Dir == "." {
		// Archive has no containing directory (dir "."); install under a dedicated package directory.
		destDir = filepath.Join(filepath.Dir(file), pkg.Id)
		installDir = destDir
	} else {
		destDir = filepath.Join(filepath.Dir(file))
		installDir = filepath.Join(destDir, pkg.Dir)
	}

	// Now check if content is specified and if it exists.
	if len(pkg.Content) > 0 {
		targetFile := filepath.Join(installDir, pkg.Content)
		if w_go.PathExists(targetFile) {
			if !forceClean {
				fmt.Printf("Package file %v has already been unpacked. Skipping unpack.\n", targetFile)
				return installDir, nil
			}
			if err := os.RemoveAll(targetFile); err != nil {
				return "", err
			}
		}
	} else {
		if w_go.PathExists(installDir) {
			if !forceClean {
				fmt.Printf("Directory %v has already been unpacked. Skipping unpack.\n", installDir)
				return installDir, nil
			}
			if err := os.RemoveAll(installDir); err != nil {
				return "", err
			}
		}
		if pkg.Dir == "." {
			if !w_go.PathExists(installDir) {
				err := os.Mkdir(installDir, os.ModePerm)
				if err != nil {
					return "", err
				}
			}
		}
	}

	arg := fmt.Sprintf("-x%vf", compressionChar)
	cmd := exec.Command("tar", arg, file)
	cmd.Dir = filepath.Dir(file)
	err := cmd.Run()
	if err != nil {
		return "", err
	}

	return installDir, nil
}

// This is called if we downloaded a random file that is not of a known archive type.
// We will put it into the `misc` directory.
func sidelineMisc(pkg *WingPackage, file string, forceClean bool) (string, error) {
	misc := filepath.Join(DownloadCacheDirectory(), "misc")
	err := w_go.EnsureDirectory(misc)
	if err != nil {
		return "", err
	}

	newFileName := filepath.Join(misc, filepath.Base(file))
	err = os.Rename(file, newFileName)
	if err != nil {
		return "", err
	}

	return newFileName, nil
}

func DownloadAndInstallGroup(groupId string, version string, forceClean bool, requiredTags []string,
	sec *w_go.DownloadOptions) error {
	fmt.Println("Retrieving a list of available groups...")
	siteArray, _, err := ReadRemoteInfo()
	if err != nil {
		return err
	}
	//composite package can be two types:
	//group pkgs: a virtual package which combines some packages
	//package with dependencies: actual pkg which needs to be installed as well as its subpackages
	compositePkg, err := SearchClosestCompositePackage(groupId, version, siteArray, false)
	if err != nil {
		return err
	}

	type resolvedPkg struct {
		pkg      *WingPackage
		destFile string
	}

	var resolved []resolvedPkg
	var instructions []w_go.DownloadInstruction

	for _, gPkg := range compositePkg.GroupPackages {
		pkg, err := SearchClosestPackageWithOverride(gPkg.Id, gPkg.Version, requiredTags, siteArray, false, sec.GetOverrideOs(), sec.GetOverrideArch())
		if err != nil {
			// Not a package — allow nesting another group (e.g. sdm → hw-db-service).
			if _, gerr := SearchClosestCompositePackage(gPkg.Id, gPkg.Version, siteArray, false); gerr == nil {
				if err := DownloadAndInstallGroup(gPkg.Id, gPkg.Version, forceClean, requiredTags, sec); err != nil {
					return err
				}
				continue
			}
			return err
		}
		destFile, needsDownload, err := preparePackageDownload(pkg, sec, forceClean)
		if err != nil {
			return err
		}
		resolved = append(resolved, resolvedPkg{pkg: pkg, destFile: destFile})
		if needsDownload {
			instructions = append(instructions, w_go.DownloadInstruction{
				UrlAsString:     pkg.Url,
				DestinationPath: destFile,
				Hash:            pkg.Hash,
			})
		}
	}

	// Also resolve the composite package itself if it exists as a real package
	if _, err := SearchClosestPackage(groupId, version, requiredTags, siteArray, false); err == nil {
		compositeSelf, err := SearchClosestPackageWithOverride(groupId, version, requiredTags, siteArray, false, sec.GetOverrideOs(), sec.GetOverrideArch())
		if err != nil {
			return err
		}
		destFile, needsDownload, err := preparePackageDownload(compositeSelf, sec, forceClean)
		if err != nil {
			return err
		}
		resolved = append(resolved, resolvedPkg{pkg: compositeSelf, destFile: destFile})
		if needsDownload {
			instructions = append(instructions, w_go.DownloadInstruction{
				UrlAsString:     compositeSelf.Url,
				DestinationPath: destFile,
				Hash:            compositeSelf.Hash,
			})
		}
	}

	// Download all needed files in parallel
	if len(instructions) > 0 {
		if err := w_go.DownloadMultipleFiles(instructions, sec); err != nil {
			return err
		}
	}

	// Install all packages sequentially
	for _, r := range resolved {
		if _, err := InstallDownloadedPackage(r.pkg, r.destFile, forceClean, nil); err != nil {
			return err
		}
	}

	return nil
}

// This function is a toplevel function starting from "scratch". It will read the complete site json and all.
func DownloadPackage(pkgId string, version string, forceClean bool, requiredTags []string, sec *w_go.DownloadOptions,
	siteArray []*WingSite) (*WingPackage, string, error) {
	var err error
	if siteArray == nil {
		if sec.GetAllowSiteErrors() {
			siteArray, _, err = ReadRemoteInfoWithAllowedSiteErrors()
		} else {
			siteArray, _, err = ReadRemoteInfo()
		}
		if err != nil {
			return nil, "", err
		}
	}
	pkg, downloadFile, err := DownloadIndividualPackage(pkgId, version, requiredTags, sec, siteArray, forceClean)
	if err != nil {
		return nil, "", err
	}
	return pkg, downloadFile, nil
}

func InstallDownloadedPackage(pkg *WingPackage, downloadFile string, forceClean bool,
	localInfo *WingLocalInfo) (*WingLocalPackage, error) {
	var err error
	if localInfo == nil {
		if localInfo, err = ReadLocalInfo(); err != nil {
			return nil, err
		}
	}

	recordDistroIntoLocalInfo(localInfo)
	defer WriteLocalInfo(localInfo)

	var installPath string
	dl := strings.ToLower(downloadFile)
	if strings.HasSuffix(dl, ".zip") {
		installPath, err = unpackZip(pkg, downloadFile, forceClean)
	} else if strings.HasSuffix(dl, ".tar.bz") || strings.HasSuffix(dl, ".tbz") {
		installPath, err = unpackTar(pkg, downloadFile, forceClean, "j")
	} else if strings.HasSuffix(dl, ".tar.xz") || strings.HasSuffix(dl, ".txz") {
		installPath, err = unpackTar(pkg, downloadFile, forceClean, "J")
	} else if strings.HasSuffix(dl, ".tar.gz") || strings.HasSuffix(dl, ".tgz") {
		installPath, err = unpackTar(pkg, downloadFile, forceClean, "z")
	} else {
		installPath, err = sidelineMisc(pkg, downloadFile, forceClean)
	}
	if err != nil {
		return nil, err
	}
	localPkg := localInfo.AddDownload(pkg, downloadFile, installPath)

	return localPkg, nil
}

func DownloadAndInstallPackage(pkgId string, version string, forceClean bool, requiredTags []string, sec *w_go.DownloadOptions,
	siteArray []*WingSite, localInfo *WingLocalInfo) (*WingLocalPackage, error) {
	pkg, downloadFile, err := DownloadPackage(pkgId, version, forceClean, requiredTags, sec, siteArray)
	if err != nil {
		return nil, err
	}
	return InstallDownloadedPackage(pkg, downloadFile, forceClean, localInfo)
}
