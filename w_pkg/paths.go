/*
Copyright © 2023 Silicon Labs
*/

package w_pkg

import (
	"encoding/json"
	"fmt"
	"runtime"
	"sort"
	"sync"
	"time"

	"github.com/SiliconLabsSoftware/util-go/w_go"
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

var (
	additionalSltUpdateSitesMu sync.RWMutex
	additionalSltUpdateSites   = map[string]string{}
)

// LoadAdditionalUpdateSiteAliases downloads JSON from url (object of string alias → path)
// and stores it as additional update-site aliases used by GetUpdateSite and AdditionalUpdateSites.
// The download is aborted if it exceeds timeout. On failure the previously loaded additional
// aliases are cleared and the error is returned.
func LoadAdditionalUpdateSiteAliases(url string, timeout time.Duration) error {
	body, err := w_go.HttpGetWithTimeout(url, timeout)
	if err != nil {
		clearAdditionalUpdateSiteAliases()
		return err
	}
	var aliases map[string]string
	if err := json.Unmarshal(body, &aliases); err != nil {
		clearAdditionalUpdateSiteAliases()
		return err
	}
	additionalSltUpdateSitesMu.Lock()
	defer additionalSltUpdateSitesMu.Unlock()
	additionalSltUpdateSites = aliases
	return nil
}

func clearAdditionalUpdateSiteAliases() {
	additionalSltUpdateSitesMu.Lock()
	defer additionalSltUpdateSitesMu.Unlock()
	additionalSltUpdateSites = map[string]string{}
}

// LookupUpdateSite returns the known update site with the given alias and true if found.
// Lookup order: built-in aliases, then additional aliases from LoadAdditionalUpdateSiteAliases.
func LookupUpdateSite(alias string) (SltUpdateSite, bool) {
	for _, site := range knownSltUpdateSites {
		if site.Alias == alias {
			return site, true
		}
	}
	additionalSltUpdateSitesMu.RLock()
	path, ok := additionalSltUpdateSites[alias]
	additionalSltUpdateSitesMu.RUnlock()
	if ok {
		return SltUpdateSite{Alias: alias, Path: path}, true
	}
	return SltUpdateSite{}, false
}

// GetUpdateSite returns the known update site with the given alias.
// Lookup order: built-in aliases, then additional aliases from LoadAdditionalUpdateSiteAliases.
// If no known site matches, a new site is created using alias for both Alias and Path.
func GetUpdateSite(alias string) SltUpdateSite {
	if site, ok := LookupUpdateSite(alias); ok {
		return site
	}
	return CreateSltUpdateSite(alias)
}

// KnownUpdateSites returns a copy of the built-in SLT update site aliases.
func KnownUpdateSites() []SltUpdateSite {
	out := make([]SltUpdateSite, len(knownSltUpdateSites))
	copy(out, knownSltUpdateSites)
	return out
}

// AdditionalUpdateSites returns additional aliases loaded via LoadAdditionalUpdateSiteAliases,
// sorted by alias. Aliases that already exist as built-in KnownUpdateSites entries are omitted.
func AdditionalUpdateSites() []SltUpdateSite {
	builtIn := make(map[string]struct{}, len(knownSltUpdateSites))
	for _, site := range knownSltUpdateSites {
		builtIn[site.Alias] = struct{}{}
	}

	additionalSltUpdateSitesMu.RLock()
	defer additionalSltUpdateSitesMu.RUnlock()

	out := make([]SltUpdateSite, 0, len(additionalSltUpdateSites))
	for alias, path := range additionalSltUpdateSites {
		if _, exists := builtIn[alias]; exists {
			continue
		}
		out = append(out, SltUpdateSite{Alias: alias, Path: path})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Alias < out[j].Alias })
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
