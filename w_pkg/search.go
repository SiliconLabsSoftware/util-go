//Package w_pkg - search implementation
/*
Copyright © 2024 Silicon Labs
*/
package w_pkg

import (
	"fmt"
	"regexp"
	"runtime"
	"silabs/wing/w_api"
	"strings"

	"github.com/Masterminds/semver/v3"
)

var regexSemVerWithTilda = regexp.MustCompile(`^([~])?(\d+)[.]?(\d*)[.]?(\d*)$`)
var regexSemVerWithoutQualifier = regexp.MustCompile(`^(\d+).(\d+).(\d+)`)

// Checks for OS and ARCH match against local platform.
func isOsArchMatch(os string, arch string) bool {
	if os == "" && arch == "" {
		return true
	}
	return runtime.GOOS == os && runtime.GOARCH == arch
}

// Checks for OS and ARCH match with ability to use override values for comparison, instead of local platform.
func isOsArchMatchWithOverride(os string, arch string, overrideOs string, overrideArch string) bool {
	if os == "" && arch == "" {
		return true
	}

	var osMatches bool
	if overrideOs != "" {
		osMatches = (overrideOs == os)
	} else {
		osMatches = (runtime.GOOS == os)
	}

	var archMatches bool
	if overrideArch != "" {
		archMatches = (overrideArch == arch)
	} else {
		archMatches = (runtime.GOARCH == arch)
	}

	return osMatches && archMatches
}

func SearchClosestPackage(id string, version string, requiredTags []string, siteArray []*w_api.WingSite, searchClosest bool) (*w_api.WingPackage, error) {
	return SearchClosestPackageWithOverride(id, version, requiredTags, siteArray, searchClosest, "", "")
}

// SearchClosestPackage - search for the package by id and version
// if version is empty - searches for the latest id
// if version starts with ~ - returns biggest version which are compatible
// otherwise return closest pkg which version is less or equal the requested version or error
// version - by default it is expected to be a semver but if not: MAJOR.MINOR.PATCH will be used for comparison
// overrideOs and overrideArch can be passed to allow, for example, installing windows package on Linux.
func SearchClosestPackageWithOverride(id string,
	version string,
	requiredTags []string,
	siteArray []*w_api.WingSite,
	searchClosest bool,
	overrideOs string,
	overrideArch string) (*w_api.WingPackage, error) {

	var err error
	if siteArray == nil {
		siteArray, _, err = ReadRemoteInfo()
		if err != nil {
			return nil, err
		}
	}
	searchParams, err := prepareSearch(id, version)
	if err != nil {
		return nil, err
	}

	latestVersion, _ := semver.NewVersion("0.0.0")
	var latestPkg *w_api.WingPackage

	for _, site := range siteArray {
		for _, pkg := range site.Packages {
			if pkg.Id == id && isOsArchMatchWithOverride(pkg.Os, pkg.Arch, overrideOs, overrideArch) && pkg.TagsMatch(requiredTags) {
				if pkg.Version == version {
					//exact version match - return it
					return pkg, nil
				} else if searchParams.useTilda {
					//serch via compatibility format https://confluence.silabs.com/display/SS/SLT+Lock+and+Recipe+Files#SLTLockandRecipeFiles-versionCompatibilityVersionCompatibilityFormat
					if pkg.Version == "" && latestPkg == nil {
						//pick the latest as most comptible for now
						latestPkg = pkg
					} else {
						pkgVersion, err := pkgSemVer(pkg.Version)
						if err != nil {
							return nil, fmt.Errorf("Package: %s version %s, conversion error: %s", pkg.Id, pkg.Version, err.Error())
						}
						if searchParams.checkVer.Compare(pkgVersion) <= 0 {
							//if there are few compatible version - pick the latest
							if latestVersion.Compare(pkgVersion) <= 0 {
								latestVersion = pkgVersion
								latestPkg = pkg
							}
						}
					}
				} else if searchParams.searchLatest {
					//search for the latest
					pkgVersion, err := pkgSemVer(pkg.Version)
					if err != nil {
						return nil, fmt.Errorf("Package: %s version: %s, conversion error: %s", pkg.Id, pkg.Version, err.Error())
					}
					if latestVersion.Compare(pkgVersion) <= 0 {
						latestVersion = pkgVersion
						latestPkg = pkg
					}
				} else if searchClosest {
					//check for the closest version
					if pkg.Version == "" && latestPkg.Id == "" {
						//latest could be closest unless better candidates
						latestPkg = pkg
					}
					pkgVersion, err := pkgSemVer(pkg.Version)
					if err != nil {
						return nil, fmt.Errorf("Package: %s version %s, conversion error: %s", pkg.Id, pkg.Version, err.Error())
					}
					if searchParams.checkVer.Compare(pkgVersion) <= 0 {
						//if there are few compatible version - pick the latest
						if latestVersion.Compare(pkgVersion) <= 0 {
							latestVersion = pkgVersion
							latestPkg = pkg
						}
					}
				}
			} //if pkg.Id == id {
		}
	}
	if latestPkg == nil {
		return nil, fmt.Errorf("Package: %s; version: %s not found", id, version)
	}
	return latestPkg, nil
}

func pkgSemVer(v string) (*semver.Version, error) {
	if v == "" {
		return semver.NewVersion("0.0.0")
	}
	ret, err := semver.NewVersion(v)
	if err != nil {
		return semVerWithoutQualifier(v)
	}
	return ret, nil
}

func semVerWithoutQualifier(v string) (*semver.Version, error) {
	if regexSemVerWithoutQualifier == nil {
		return nil, fmt.Errorf("reSemVerWithoutQualifier error")
	}
	matches := regexSemVerWithoutQualifier.FindStringSubmatch(v)
	if len(matches) != 4 {
		return nil, fmt.Errorf("Version %s, has wrong format", v)
	}
	return semver.NewVersion(fmt.Sprintf("%s.%s.%s", matches[1], matches[2], matches[3]))
}

// SearchClosestCompositePackage - search for the composite pkgs (have groups or dependencies)
// if version is empty - searches for the latest id
// if version starts with ~ - returns biggest version which are compatible
// otherwise return closest pkg which version is less or equal the requested version or error
// version - by default it is expected to be a semver but if not: MAJOR.MINOR.PATCH will be used for comparison
func SearchClosestCompositePackage(id string, version string, siteArray []*w_api.WingSite, searchClosest bool) (*w_api.WingGroup, error) {
	var err error
	if siteArray == nil {
		siteArray, _, err = ReadRemoteInfo()
		if err != nil {
			return nil, err
		}
	}
	searchParams, err := prepareSearch(id, version)
	if err != nil {
		return nil, err
	}

	latestVersion, _ := semver.NewVersion("0.0.0")
	var latestGroup *w_api.WingGroup

	for _, site := range siteArray {
		for _, group := range site.Groups {
			if group.Id == id {
				if group.Version == version {
					//exact version match - return it
					return group, nil
				} else if searchParams.useTilda {
					//serch via compatibility format https://confluence.silabs.com/display/SS/SLT+Lock+and+Recipe+Files#SLTLockandRecipeFiles-versionCompatibilityVersionCompatibilityFormat
					if group.Version == "" && latestGroup.Id == "" {
						//pick the latest as most comptible for now
						latestGroup = group
					} else {
						pkgVersion, err := pkgSemVer(group.Version)
						if err != nil {
							return latestGroup, fmt.Errorf("Package: %s version %s, conversion error: %s", group.Id, group.Version, err.Error())
						}
						if searchParams.checkVer.Compare(pkgVersion) <= 0 {
							//if there are few compatible version - pick the latest
							if latestVersion.Compare(pkgVersion) <= 0 {
								latestVersion = pkgVersion
								latestGroup = group
							}
						}
					}
				} else if searchParams.searchLatest {
					//search for the latest
					pkgVersion, err := pkgSemVer(group.Version)
					if err != nil {
						return latestGroup, fmt.Errorf("Package: %s version: %s, conversion error: %s", group.Id, group.Version, err.Error())
					}
					if latestVersion.Compare(pkgVersion) <= 0 {
						latestVersion = pkgVersion
						latestGroup = group
					}
				} else if searchClosest {
					//check for the closest version
					if group.Version == "" && latestGroup.Id == "" {
						//latest could be closest unless better candidates
						latestGroup = group
					}
					pkgVersion, err := pkgSemVer(group.Version)
					if err != nil {
						return latestGroup, fmt.Errorf("Package: %s version %s, conversion error: %s", group.Id, group.Version, err.Error())
					}
					if searchParams.checkVer.Compare(pkgVersion) <= 0 {
						//if there are few compatible version - pick the latest
						if latestVersion.Compare(pkgVersion) <= 0 {
							latestVersion = pkgVersion
							latestGroup = group
						}
					}
				}
			} //if pkg.Id == id {
		}
	}
	if latestGroup == nil {
		return nil, fmt.Errorf("Package group: %s; version: %s not found", id, version)
	}
	return latestGroup, nil
}

type searchParams struct {
	searchLatest bool
	useTilda     bool
	checkVer     *semver.Version
}

func prepareSearch(id string, version string) (*searchParams, error) {
	var params searchParams
	var err error
	if regexSemVerWithTilda == nil {
		return nil, fmt.Errorf("reSemVerWithTilda error")
	}
	if version == "" || version == "~" {
		//search for the latest
		params.searchLatest = true
	} else if strings.HasPrefix(version, "~") {
		params.useTilda = true
		matches := regexSemVerWithTilda.FindStringSubmatch(version)
		if len(matches) != 5 {
			return nil, fmt.Errorf("Package %s; version: %s - version compatibility format error", id, version)
		}

		var sb strings.Builder
		sb.WriteString(matches[2])
		if matches[3] != "" {
			sb.WriteString(".")
			sb.WriteString(matches[3])
			if matches[4] != "" {
				sb.WriteString(".")
				sb.WriteString(matches[4])
			} else {
				sb.WriteString(".0")
			}
		} else {
			sb.WriteString(".0.0")
		}
		params.checkVer, err = semver.NewVersion(sb.String())
		if err != nil {
			return nil, fmt.Errorf("Package %s, version: %s - version compatibility format error", id, version)
		}
	} else {
		params.checkVer, err = pkgSemVer(version)
		if err != nil {
			return nil, fmt.Errorf("Package %s; version: %s - version conversion error", id, version)
		}
	}
	return &params, nil
}
