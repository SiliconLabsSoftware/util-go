// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_pkg

import (
	"fmt"
)

// PackageLibraryFeatureLevel is the packaging library feature level. Expected behavior:
//
//	When fetching a `site.json` or `distro.json`, compare its feature level with this constant.
//	   a.) If the file's feature level is the same or lower, proceed without warnings.
//
//	   b.) If the file's feature level is higher:
//	          - the sdm (or slt) installer is considered out of date;
//	          - a clear upgrade notice is printed;
//	          - the user may still proceed, with warnings that results may be unpredictable.
const PackageLibraryFeatureLevel = 3

// rootDistroUrl is selected by InitPaths (the Wing distro) and by the Set*DistroUrl functions.
var rootDistroUrl string

var downloadCacheDirectory string = ""

type PackageByPlatform [](*WingPackage)

func (a PackageByPlatform) Len() int { return len(a) }
func (a PackageByPlatform) Swap(i, j int) {
	a[i], a[j] = a[j], a[i]
}
func (a PackageByPlatform) Less(i, j int) bool {
	if a[i].Os != a[j].Os {
		return a[i].Os < a[j].Os
	}
	if a[i].Arch != a[j].Arch {
		return a[i].Arch < a[j].Arch
	}
	if a[i].Id != a[j].Id {
		return a[i].Id < a[j].Id
	}
	if a[i].Version != a[j].Version {
		return a[i].Version < a[j].Version
	}
	if a[i].Build != a[j].Build {
		return a[i].Build < a[j].Build
	}
	return false

}

func SetDownloadCacheDirectory(path string) {
	downloadCacheDirectory = path
}

func DownloadCacheDirectory() string {
	if downloadCacheDirectory == "" {
		downloadCacheDirectory = silabsDownloadCacheDirectory()
	}
	return downloadCacheDirectory
}

func validateFeatureLevel(fl int, thing string) error {
	if fl > PackageLibraryFeatureLevel {
		return fmt.Errorf("%v has feature level %v but your client feature level is %v. Please upgrade your client!", thing, fl, PackageLibraryFeatureLevel)
	} else {
		return nil
	}
}

func GetRootDistroUrl() string {
	return rootDistroUrl
}

func SetGlobalDistroUrl() {
	rootDistroUrl = pathValues["globalDistroUrl"]
}

func SetWingDistroUrl() {
	rootDistroUrl = pathValues["wingDistroUrl"]
}

func SetArchDistroUrl() {
	rootDistroUrl = pathValues["archDistroUrl"]
}

func SetRootDistroUrl(url string) {
	rootDistroUrl = url
}
