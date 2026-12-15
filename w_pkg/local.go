// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_pkg

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/SiliconLabsSoftware/util-go/w_go"

	"github.com/Masterminds/semver/v3"
	"go.uber.org/multierr"
	"golang.org/x/exp/slices"
)

func LocalJsonFile() string {
	return filepath.Join(DownloadCacheDirectory(), "local.json")
}

func recordDistroIntoLocalInfo(localInfo *WingLocalInfo) {
	if len(localInfo.Distro) == 0 {
		// Distro is not recorded yet, so let's record the first one.
		localInfo.Distro = []string{rootDistroUrl}
	} else {
		// There already is a distro, so let's make sure it's the same as the one we have.
		var isPresent = slices.Contains(localInfo.Distro, rootDistroUrl)
		if !isPresent {
			localInfo.Distro = append(localInfo.Distro, rootDistroUrl)
		}
	}
}

func ReadLocalInfo() (*WingLocalInfo, error) {
	var localInfo WingLocalInfo
	localJson := LocalJsonFile()
	localInfo.MetaFile = localJson

	// Read and parse JSON file
	if w_go.PathExists(localJson) {
		data, err := os.ReadFile(localJson)
		if err != nil {
			return nil, fmt.Errorf("failed to read %s: %w", localJson, err)
		}

		if err := json.Unmarshal(data, &localInfo); err != nil {
			return nil, fmt.Errorf("failed to parse local.json: %w", err)
		}
	}

	// Validate feature level
	if err := validateFeatureLevel(localInfo.FeatureLevel, LocalJsonFile()); err != nil {
		return nil, err
	}
	localInfo.FeatureLevel = PackageLibraryFeatureLevel

	// Clean up packages efficiently
	updateRequired := false
	seen := make(map[string]bool)
	validPackages := make([]*WingLocalPackage, 0, len(localInfo.Packages))

	for _, pkg := range localInfo.Packages {
		// Check if path exists
		if !w_go.PathExists(pkg.InstallPath) {
			updateRequired = true
			continue
		}

		// Check for duplicates
		key := fmt.Sprintf("%s-%s-%s", pkg.Id, pkg.Version, pkg.InstallPath)
		if seen[key] {
			updateRequired = true
			continue
		}

		seen[key] = true
		validPackages = append(validPackages, pkg)
	}

	localInfo.Packages = validPackages

	// Update file if changes were made
	if updateRequired {
		if err := WriteLocalInfo(&localInfo); err != nil {
			return nil, fmt.Errorf("error updating local info for archives: %w", err)
		}
	}

	return &localInfo, nil
}

func WriteLocalInfo(info *WingLocalInfo) error {
	data, err := json.MarshalIndent(info, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(LocalJsonFile(), data, 0666)
}

// returns the version of the package in semver format. If the version string is not convertible, it returns
// an empty version object of 0.0.0. This is only intended as a fail-safe for algorithms that may need to order.
// In other cases, you will want the error condition of failing to parse the version, and this function should not be used
func versionOrNothing(pkg *WingLocalPackage) semver.Version {
	semVersion, err := semver.NewVersion(pkg.Version)
	if err != nil {
		return *semver.New(0, 0, 0, "", "")
	} else {
		return *semVersion
	}
}

// If 'version' is an empty string, version checking defaults to finding the latest package.
func findLocalPackageInInfo(id string, version string, localInfo *WingLocalInfo, tags []string) *WingLocalPackage {
	// first, we consider all the pieces of finding as 'filters' and find all matching packages.
	// to avoid a comparison function later doing semver conversions too frequently, we convert them all now.
	// wing packages should have semver already set -- if any local packages have incorrectly formatted versions,
	// they will be treated as if they have the lowest possible version (in other words, the zero state of the version).
	type candidate struct {
		w_pkg *WingLocalPackage
		ver   semver.Version
	}
	found := []candidate{}
	for _, pkg := range localInfo.Packages {
		if pkg.Id == id && (version == "" || pkg.Version == version) {
			if len(tags) == 0 {
				found = append(found, candidate{pkg, versionOrNothing(pkg)})
			} else {
				for _, t := range tags {
					if slices.Contains(pkg.Tags, t) {
						found = append(found, candidate{pkg, versionOrNothing(pkg)})
					}
				}
			}
		}
	}

	// now, we sort based on version to return the latest one. If we have nothing to sort, then no packages
	// matched the search parameters and therefore we return nothing.
	if len(found) > 0 {
		slices.SortStableFunc(found, func(pkgA, pkgB candidate) int {
			return pkgB.ver.Compare(&pkgA.ver)
		})
		return found[0].w_pkg
	} else {
		return nil
	}
}

// Finds a local package installed, or nil if not found
func FindLocalPackage(id string) *WingLocalPackage {
	localInfo, err := ReadLocalInfo()
	if err != nil {
		return nil
	}
	return findLocalPackageInInfo(id, "", localInfo, nil)
}

// if tags are nil, then ALL matching IDs are removed. If version is nil, removes the latest version. Then
// returns the package that was removed. Otherwise, returns an error indicating removal was not possible
func removePackageWithLocalInfo(id string, version string, localInfo *WingLocalInfo, tags []string) (*WingLocalPackage, error) {
	localPackage := findLocalPackageInInfo(id, version, localInfo, tags)
	if localPackage == nil {
		return nil, fmt.Errorf("package %v could not be found", id)
	}

	areThereSiblingPackages := false
	for _, p := range localInfo.Packages {
		if p.Id == id {
			continue
		}
		if p.InstallPath == localPackage.InstallPath {
			areThereSiblingPackages = true
		}
	}

	var err1 error
	if w_go.PathExists(localPackage.DownloadFile) {
		err1 = os.Remove(localPackage.DownloadFile)
	}
	var err2 error
	if areThereSiblingPackages {
		if len(localPackage.Content) > 0 {
			content := filepath.Join(localPackage.InstallPath, localPackage.Content)
			err2 = os.RemoveAll(content)
		}
	} else {
		archiveFolder := filepath.Clean(downloadCacheDirectory)
		topLevelFolder := filepath.Clean(localPackage.InstallPath)
		if strings.Contains(topLevelFolder, archiveFolder) {
			for {
				if filepath.Dir(topLevelFolder) == archiveFolder {
					break
				}
				topLevelFolder = filepath.Dir(topLevelFolder)
			}
		}
		if _, err := os.Stat(topLevelFolder); err != nil {
			topLevelFolder = localPackage.InstallPath
		}
		if w_go.PathExists(topLevelFolder) {
			err2 = os.RemoveAll(topLevelFolder)
		}
	}

	// Removal using this method is always targetted -- so be explicit with the version we removed. Taking it
	// from the local package ensures we always have a version, even if a version was omitted and thus we had to search
	// for a latest package earlier.
	localInfo.RemoveVersionedPackage(id, localPackage.Version)
	err3 := WriteLocalInfo(localInfo)

	if err1 != nil || err2 != nil || err3 != nil {
		return nil, multierr.Combine(err1, err2, err3)
	} else {
		return localPackage, nil
	}
}

// Removes the first version of a given package id matching the provided tags. If tags is nil or 0 length slice,
// tag matching is not a factour
func RemovePackage(id string, tags []string) (*WingLocalPackage, error) {
	localInfo, err := ReadLocalInfo()
	if err != nil {
		return nil, fmt.Errorf("cannot remove package %s: %v", id, err)
	}
	return removePackageWithLocalInfo(id, "", localInfo, tags)
}

// Removes a specific version of a given package id matching the provided tags, and returns the package
// that it removed.
func RemoveVersionedPackage(id string, version string, tags []string) (*WingLocalPackage, error) {
	localInfo, err := ReadLocalInfo()
	if err != nil {
		return nil, fmt.Errorf("cannot remove package %s %s: %v", id, version, err)
	}
	return removePackageWithLocalInfo(id, version, localInfo, tags)
}

// Removes all versions of a given package id matching the provided tags, and returns the packages that it removed. If tags is nil or 0 length slice,
func RemoveAllPackages() (int, error) {
	localInfo, err := ReadLocalInfo()
	if err != nil {
		return 0, err
	}
	e := ""
	cnt := 0
	for _, pkg := range localInfo.Packages {
		_, err := removePackageWithLocalInfo(pkg.Id, "", localInfo, nil)
		if err != nil {
			e = e + fmt.Sprintf("%v: %v\n", pkg.Id, err.Error())
		} else {
			cnt++
		}
	}
	if len(e) > 0 {
		return cnt, errors.New(e)
	} else {
		return cnt, nil
	}
}

// This function returns an array of paths to be added to the PATH environment variable, based on the local packages that are installed. It reads the local info, and for each package that has a non-empty Path field, it constructs the actual path by joining the InstallPath and Path fields. It ensures that there are no duplicate paths in the returned array. If there is an error reading the local info, it returns the error.
func PathAdditionArray() ([]string, error) {

	li, err := ReadLocalInfo()
	pathList := []string{}
	if err != nil {
		return nil, err
	}
	for _, pkg := range li.Packages {
		if pkg.Path != "" {
			actualPath := filepath.Join(pkg.InstallPath, pkg.Path)
			if !slices.Contains(pathList, actualPath) {
				pathList = append(pathList, actualPath)
			}
		}
	}
	return pathList, nil
}

// This function returns a string of paths to be added to the PATH environment variable, based on the local packages that are installed. It calls PathAdditionArray to get the array of paths, and then joins them with a newline character. If there is an error getting the array of paths, it returns the error.
func PathAdditionLines() (string, error) {
	pathList, err := PathAdditionArray()
	if err != nil {
		return "", err
	}
	return strings.Join(pathList, "\n") + "\n", nil
}

// This function returns a string of paths to be added to the PATH environment variable, based on the local packages that are installed. It calls PathAdditionArray to get the array of paths, and then joins them with the appropriate separator for the operating system (":" for Unix-like systems and ";" for Windows). If there is an error getting the array of paths, it returns the error.
func PathAddition() (string, error) {
	pathList, err := PathAdditionArray()
	if err != nil {
		return "", err
	}
	sep := ":"
	if w_go.IsLocalWindows() {
		sep = ";"
	}
	return strings.Join(pathList, sep), nil
}

// This function checks if the GITHUB_PATH environment variable is set, and if so, it reads the existing paths from the file specified by GITHUB_PATH, combines them with the new paths generated by PathAdditionLines, removes duplicates while preserving order, and writes the combined list of paths back to the file. If GITHUB_PATH is not set, it prints a warning and does nothing. If there is an error reading or writing the file, it returns the error.
// The purpose is, that you can simply execute this function inside the CI environment on Github, and it will update the path correctly.
//
// Note that if GITHUB_PATH is not set, this function will not do anything, and it will not return an error. This is because GITHUB_PATH is only set in the Github Actions environment, and we don't want to cause errors in other environments where this function might be called.
func AddPathsToGithubPath() error {
	path := os.Getenv("GITHUB_PATH")
	if path == "" {
		return nil
	}

	var existing []byte
	data, err := os.ReadFile(path)
	if err != nil {
		if !os.IsNotExist(err) {
			return err
		}
	} else {
		existing = data
	}

	lines, err := PathAdditionArray()
	if err != nil {
		return err
	}

	combined := append(splitPathFileLines(string(existing)), lines...)
	out := dedupeLinesPreserveOrder(combined)

	var b strings.Builder
	for i, line := range out {
		if i > 0 {
			b.WriteByte('\n')
		}
		b.WriteString(line)
	}
	b.WriteByte('\n')

	if err := os.WriteFile(path, []byte(b.String()), 0o644); err != nil {
		return err
	}
	return nil
}

func splitPathFileLines(s string) []string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.TrimSuffix(s, "\n")
	if s == "" {
		return nil
	}
	raw := strings.Split(s, "\n")
	out := make([]string, 0, len(raw))
	for _, line := range raw {
		line = strings.TrimSpace(line)
		if line != "" {
			out = append(out, line)
		}
	}
	return out
}

func dedupeLinesPreserveOrder(lines []string) []string {
	seen := make(map[string]struct{}, len(lines))
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		if _, ok := seen[line]; ok {
			continue
		}
		seen[line] = struct{}{}
		out = append(out, line)
	}
	return out
}
