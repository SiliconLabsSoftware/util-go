/*
Copyright © 2023 Silicon Labs
*/

package w_pkg

import (
	_ "embed"
	"fmt"
	"runtime"
)

// Root artifactory URL.
const artifactoryUrl = "https://artifactory.silabs.net/artifactory/"

// SLT overall tools distro. Switch to this via SetGlobalDistroUrl().
var globalDistroUrl = UpdateSiteRoot + "slt/distro.json"

// Default Wing package distro. Override with SetRootDistroUrl() or reset via SetWingDistroUrl().
var wingDistroUrl = artifactoryUrl + "twireless-generic-frontend-artifacts/winst/main/latest/distro.json"

// SW Arch team distro. Switch to this via SetArchDistroUrl().
var archDistroUrl = artifactoryUrl + "sw-arch-generic-tools/distro.json"

type SltUpdateSite string

// Utilities to interact with the SLT.
const (
	SltSiteAi       SltUpdateSite = "internal/ai-tools-beta1"
	SltSiteDaily    SltUpdateSite = "daily"
	SltSiteUnstable SltUpdateSite = "unstable"
)

const UpdateSiteRoot = artifactoryUrl + "studio-generic-development/"

const SltUpdateSiteBaseUrl = UpdateSiteRoot + "v6/update-sites/"

// Embed slt_default_daily.ini and slt_default_unstable.ini as Go embedded files.
//
//go:embed slt_default_daily.ini
var sltDefaultDailyIniContent string

//go:embed slt_default_unstable.ini
var sltDefaultUnstableIniContent string

//go:embed slt_default_ai.ini
var sltDefaulAiIniContent string

func CreateSltUpdateSite(branch string) SltUpdateSite {
	return SltUpdateSite(branch)
}

func (s SltUpdateSite) SltUrl() string {
	return fmt.Sprintf("%s%s/tools/slt/%s", SltUpdateSiteBaseUrl, string(s), getSltZipNameForLocalPlatform())
}

func (s SltUpdateSite) SltDefaultIniContent() string {
	switch s {
	case SltSiteDaily:
		return sltDefaultDailyIniContent
	case SltSiteUnstable:
		return sltDefaultUnstableIniContent
	case SltSiteAi:
		return sltDefaulAiIniContent
	default:
		// Best guess.
		return sltDefaultUnstableIniContent
	}
}

func getSltZipNameForLocalPlatform() string {
	return "slt-cli_" + runtime.GOOS + "_" + runtime.GOARCH + ".zip"
}
