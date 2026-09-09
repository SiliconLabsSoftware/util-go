/*
Copyright © 2023 Silicon Labs
*/

package w_pkg

import (
	"fmt"
	"runtime"
)

// Root artifactory URL.
const artifactoryUrl = "https://artifactory.silabs.net/artifactory/"
const artifactoryLocalUrl = "https://artifactory-local.silabs.net/artifactory/"

// Root of studio stuff in artifactory
const studioSiteRoot = artifactoryLocalUrl + "studio-generic-development/"

// Root URL for all update sites
const sltUpdateSiteBaseUrl = studioSiteRoot + "v6/update-sites/"

// SLT overall tools distro. Switch to this via SetGlobalDistroUrl().
var globalDistroUrl = studioSiteRoot + "slt/distro.json"

// Default Wing package distro. Override with SetRootDistroUrl() or reset via SetWingDistroUrl().
var wingDistroUrl = artifactoryUrl + "twireless-generic-frontend-artifacts/winst/main/latest/distro.json"

// SW Arch team distro. Switch to this via SetArchDistroUrl().
var archDistroUrl = artifactoryUrl + "sw-arch-generic-tools/distro.json"

type SltUpdateSite struct {
	Alias string
	Path  string
}

// Utilities to interact with the SLT.
var (
	SltSiteDaily = SltUpdateSite{
		Alias: "daily",
		Path:  "daily",
	}
	SltSiteUnstable = SltUpdateSite{
		Alias: "unstable",
		Path:  "unstable",
	}
)

var knownSltUpdateSites = []SltUpdateSite{
	SltSiteDaily,
	SltSiteUnstable,
}

// GetUpdateSite returns the known update site with the given alias.
// If no known site matches, a new site is created using alias for both Alias and Path.
func GetUpdateSite(alias string) SltUpdateSite {
	for _, site := range knownSltUpdateSites {
		if site.Alias == alias {
			return site
		}
	}
	return CreateSltUpdateSite(alias)
}

// KnownUpdateSites returns a copy of the built-in SLT update site aliases.
func KnownUpdateSites() []SltUpdateSite {
	out := make([]SltUpdateSite, len(knownSltUpdateSites))
	copy(out, knownSltUpdateSites)
	return out
}

// CreateSltIniContent builds the default SLT INI file content for the given update site.
func CreateSltIniContent(updateSite SltUpdateSite) string {
	updateSiteBase := sltUpdateSiteBaseUrl + updateSite.Path + "/update_site"
	assetsBase := studioSiteRoot + "v5/assets/test_not_live/assets"
	return fmt.Sprintf(`[settings]
simplicityInstallerUpdates = %s/archives/slt-app
assetsManifest = %s/manifest.zip
assetsGui = %s/gui.zip
assetsSettings = %s/slt/settings.zip
assetsPkgTypes = %s/slt/packages_types.json
assetServerUri = %s
distroUri = 
checkUpdates = false
`, updateSiteBase, updateSiteBase, updateSiteBase, assetsBase, assetsBase, assetsBase)
}

func CreateSltUpdateSite(branch string) SltUpdateSite {
	return SltUpdateSite{
		Alias: branch,
		Path:  branch,
	}
}

func (s SltUpdateSite) SltUrl() string {
	return fmt.Sprintf("%s%s/tools/slt/%s", sltUpdateSiteBaseUrl, s.Path, getSltZipNameForLocalPlatform())
}

func (s SltUpdateSite) GuiZipUrl() string {
	updateSiteBase := sltUpdateSiteBaseUrl + s.Path + "/update_site"
	return fmt.Sprintf("%s/gui.zip", updateSiteBase)
}

// This method returns the proposed default.ini content. Note that
// we probably don't need it, because it's been already installed with slt.
func (s SltUpdateSite) SltDefaultIniContent() string {
	return CreateSltIniContent(s)
}

func getSltZipNameForLocalPlatform() string {
	return "slt-cli_" + runtime.GOOS + "_" + runtime.GOARCH + ".zip"
}
