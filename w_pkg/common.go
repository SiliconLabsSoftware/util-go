/*
Copyright © 2023 Silicon Labs
*/

package w_pkg

import (
	"fmt"
	"runtime"
)

// This is the feature level of the packaging library. The way this is expected to work:
//
//	When fetching a `site.json` or `distro.json` the feature level in that file is compared with the feature level that is burnt into the library right here.
//	   a.) If the feature level in `site.json` or `distro.json` is same or less than the one here, then proceed without any warnings.
//
//	   b.) If the feature level in `site.json` or `distro.json` is MORE than the one here then:
//	          - the sdm (or slt) installer is considered "out-of-date".
//	          - a loud message will be printed to that effect, prompting user to upgrade to a newer sdm.
//	          - user will still be allowed to proceed, with with ample warnings that they are running an old version and results will be unpredictable.
const PackageLibraryFeatureLevel = 3

const globalDistroRoot = "https://artifactory.silabs.net/artifactory/studio-generic-development/"

const SltUpdateSiteBaseUrl = globalDistroRoot + "v6/update-sites/"

type SltUpdateSite string

// Utilities to interact with the SLT.
const (
	SltSiteDaily    SltUpdateSite = "daily"
	SltSiteUnstable SltUpdateSite = "unstable"
)

func CreateSltUpdateSite(branch string) SltUpdateSite {
	return SltUpdateSite(branch)
}

func (s SltUpdateSite) SltUrl() string {
	return fmt.Sprintf("%s%s/tools/slt/%s", SltUpdateSiteBaseUrl, string(s), getSltZipNameForLocalPlatform())
}

func getSltZipNameForLocalPlatform() string {
	return "slt-cli_" + runtime.GOOS + "_" + runtime.GOARCH + ".zip"
}

// Artifactory default distro. Each client can change this via SetRootDistroUrl().
var globalDistroUrl = globalDistroRoot + "slt/distro.json"

// This is the old Wing-only distro.json. We switched to the above, the overall tools one, at some point. If it gives you
// trouble, go back to this one.
var wingDistroUrl = "https://artifactory.silabs.net/artifactory/twireless-generic-frontend-artifacts/sdm/main/latest/distro.json"

// SW Arch team url.
var archDistroUrl = "https://artifactory.silabs.net/artifactory/sw-arch-generic-tools/distro.json"

// This is the actual default.
var rootDistroUrl = wingDistroUrl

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

func GetGlobalDistroDailyRoot() string {
	return globalDistroRoot
}

func GetRootDistroUrl() string {
	return rootDistroUrl
}

func SetGlobalDistroUrl() {
	rootDistroUrl = globalDistroUrl
}

func SetWingDistroUrl() {
	rootDistroUrl = wingDistroUrl
}

func SetArchDistroUrl() {
	rootDistroUrl = archDistroUrl
}

func SetRootDistroUrl(url string) {
	rootDistroUrl = url
}
