/*
Copyright © 2026 Silicon Labs
*/

package w_pkg

import (
	_ "embed"
	"fmt"
	"runtime"
)

type SltUpdateSite string

// Utilities to interact with the SLT.
const (
	SltSiteAi       SltUpdateSite = "internal/ai-tools-beta1"
	SltSiteDaily    SltUpdateSite = "daily"
	SltSiteUnstable SltUpdateSite = "unstable"
)

const UpdateSiteRoot = "https://artifactory.silabs.net/artifactory/studio-generic-development/"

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
	if s == SltSiteDaily {
		return sltDefaultDailyIniContent
	} else if s == SltSiteUnstable {
		return sltDefaultUnstableIniContent
	} else if s == SltSiteAi {
		return sltDefaulAiIniContent
	} else {
		// Best guess.
		return sltDefaultUnstableIniContent
	}
}

func getSltZipNameForLocalPlatform() string {
	return "slt-cli_" + runtime.GOOS + "_" + runtime.GOARCH + ".zip"
}
