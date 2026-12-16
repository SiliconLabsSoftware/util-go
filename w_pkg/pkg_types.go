// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_pkg

import (
	"fmt"
	"github.com/SiliconLabsSoftware/util-go/w_go"
	"os"
	"path/filepath"
	"slices"
)

const (
	silabsRootDirectory            = ".silabs"
	silabsRelativeInstallDirectory = "slt/installs/archive"
)

// JSON types for distro.json, site.json, and local install metadata (not SDM REST API).

type WingDistro struct {
	Id           string          `json:"id"`
	FeatureLevel int             `json:"featureLevel"`
	Description  string          `json:"description"`
	Sites        []*WingSiteInfo `json:"sites"`
}

type WingSiteInfo struct {
	Id           string `json:"id"`
	Description  string `json:"description"`
	FeatureLevel int    `json:"featureLevel"`
	Url          string `json:"url"`
	Availability string `json:"availability"`
}

type WingSite struct {
	Id           string         `json:"id,omitempty"`
	Description  string         `json:"description,omitempty"`
	FeatureLevel int            `json:"featureLevel,omitempty"`
	Packages     []*WingPackage `json:"packages,omitempty"`
	Groups       []*WingGroup   `json:"groups,omitempty"`
	Url          string         `json:"url,omitempty"`
	PackageType  string         `json:"packageType,omitempty"`
}

type WingPackage struct {
	Id                 string   `json:"id,omitempty"`
	Name               string   `json:"name,omitempty"`
	Os                 string   `json:"os,omitempty"`
	Arch               string   `json:"arch,omitempty"`
	Path               string   `json:"path,omitempty"`
	Dir                string   `json:"dir,omitempty"`
	Content            string   `json:"content,omitempty"`
	Version            string   `json:"version,omitempty"`
	Build              string   `json:"build,omitempty"`
	Url                string   `json:"url,omitempty"`
	Hash               string   `json:"hash,omitempty"`
	ReadmeUrl          string   `json:"readmeUrl,omitempty"`
	ReleaseNotesUrl    string   `json:"releaseNotesUrl,omitempty"`
	Tags               []string `json:"tags,omitempty"`
	ForceClean         bool     `json:"forceClean,omitempty"`
	CompatibleVersion  string   `json:"compatibleVersion,omitempty"`
	IndependentPackage bool     `json:"independentPackage,omitempty"`
	PackageType        string   `json:"packageType,omitempty"`
	Description        string   `json:"description,omitempty"`
}

type WingGroup struct {
	Id                string              `json:"id"`
	Name              string              `json:"name"`
	Version           string              `json:"version"`
	GroupPackages     []*WingGroupPackage `json:"groupPackages"`
	CompatibleVersion string              `json:"compatibleVersion"`
	ForceClean        bool                `json:"forceClean"`
}

type WingGroupPackage struct {
	Id                 string `json:"id"`
	Version            string `json:"version"`
	IndependentPackage bool   `json:"independentPackage"`
}

type WingLocalInfo struct {
	Distro       []string            `json:"distro"`
	FeatureLevel int                 `json:"featureLevel"`
	MetaFile     string              `json:"metaFile"`
	Packages     []*WingLocalPackage `json:"packages"`
}

type WingLocalPackage struct {
	Id                 string   `json:"id,omitempty"`
	Name               string   `json:"name,omitempty"`
	Os                 string   `json:"os,omitempty"`
	Arch               string   `json:"arch,omitempty"`
	DownloadFile       string   `json:"downloadFile,omitempty"`
	Path               string   `json:"path,omitempty"`
	InstallPath        string   `json:"installPath,omitempty"`
	Content            string   `json:"content,omitempty"`
	Version            string   `json:"version,omitempty"`
	Build              string   `json:"build,omitempty"`
	ReadmeUrl          string   `json:"readmeUrl,omitempty"`
	ReleaseNotesUrl    string   `json:"releaseNotesUrl,omitempty"`
	Tags               []string `json:"tags,omitempty"`
	ForceClean         bool     `json:"forceClean,omitempty"`
	CompatibleVersion  string   `json:"compatibleVersion,omitempty"`
	IndependentPackage bool     `json:"independentPackage,omitempty"`
}

func (p *WingPackage) Label() string {
	platform := ""
	if p.Os != "" || p.Arch != "" {
		platform = fmt.Sprintf(" (%v/%v)", p.Os, p.Arch)
	}
	return fmt.Sprintf("%v %v+%v%v: %v", p.Id, p.Version, p.Build, platform, p.Name)
}

func (pkg *WingPackage) TagsMatch(tags []string) bool {
	if len(tags) == 0 {
		return true
	}
	if pkg.Tags == nil {
		return false
	}
	for _, tag := range tags {
		if !slices.Contains(pkg.Tags, tag) {
			return false
		}
	}
	return true
}

func (p *WingLocalPackage) Label() string {
	platform := ""
	if p.Os != "" || p.Arch != "" {
		platform = fmt.Sprintf(" (%v/%v)", p.Os, p.Arch)
	}
	return fmt.Sprintf("%v %v+%v%v: %v", p.Id, p.Version, p.Build, platform, p.Name)
}

func (local *WingLocalInfo) Count() int {
	return len(local.Packages)
}

func (local *WingLocalInfo) AddDownload(pkg *WingPackage, downloadFile string, installPath string) *WingLocalPackage {
	newPackage := WingLocalPackage{
		Id:           pkg.Id,
		Name:         pkg.Name,
		Os:           pkg.Os,
		Arch:         pkg.Arch,
		Version:      pkg.Version,
		Build:        pkg.Build,
		DownloadFile: downloadFile,
		InstallPath:  installPath,
		Content:      pkg.Content,
		ReadmeUrl:    pkg.ReadmeUrl,
		Tags:         pkg.Tags,
		Path:         pkg.Path,
	}
	local.Packages = append(local.Packages, &newPackage)
	return &newPackage
}

func (local *WingLocalInfo) RemoveVersionedPackage(id string, version string) {
	filtered := [](*WingLocalPackage){}
	for _, pkg := range local.Packages {
		if pkg.Id != id {
			filtered = append(filtered, pkg)
		} else {
			if version != "" && pkg.Version != version {
				filtered = append(filtered, pkg)
			}
		}
	}
	local.Packages = filtered
}

func (pkg WingSite) Len() int {
	return len(pkg.Packages)
}

func (pkg WingSite) Swap(i, j int) {
	pkg.Packages[i], pkg.Packages[j] = pkg.Packages[j], pkg.Packages[i]
}

func (pkg WingSite) Package(packageId string) *WingPackage {
	for _, p := range pkg.Packages {
		if p.Id == packageId {
			return p
		}
	}
	return nil
}

func (pkg WingSite) Less(i, j int) bool {
	p1 := pkg.Packages[i]
	p2 := pkg.Packages[j]
	if p1.Os != p2.Os {
		return p1.Os < p2.Os
	}
	if p1.Arch != p2.Arch {
		return p1.Arch < p2.Arch
	}
	if p1.Id != p2.Id {
		return p1.Id < p2.Id
	}
	if p1.Version != p2.Version {
		return p1.Version < p2.Version
	}
	if p1.Build != p2.Build {
		return p1.Build < p2.Build
	}
	return false
}

func (grp *WingGroup) TagsMatch(tags []string) bool {
	return true
}

func silabsDirectory() string {
	home, err := os.UserHomeDir()
	if err != nil {
		panic("Could not locate user home directory.")
	}
	dir := filepath.Join(home, silabsRootDirectory)
	err = w_go.EnsureDirectory(dir)
	if err != nil {
		panic("Could not create silabs root directory: " + err.Error())
	}
	return dir
}

// silabsDownloadCacheDirectory returns the default package download cache (~/.silabs/.../archive).
func silabsDownloadCacheDirectory() string {
	dlCache := filepath.Join(silabsDirectory(), silabsRelativeInstallDirectory)
	w_go.EnsureDirectory(dlCache)

	apackJson := filepath.Join(dlCache, "apack-link.json")
	apackJsonContent := `{"version":"2","link":[{"type":"search"}]}`
	if _, err := os.Stat(apackJson); os.IsNotExist(err) {
		os.WriteFile(apackJson, []byte(apackJsonContent), 0666)
	}
	return dlCache
}
