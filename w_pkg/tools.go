// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_pkg

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	"github.com/SiliconLabsSoftware/util-go/w_go"
)

// ToolsPackage represents one package entry from ~/.silabs/tools.json.
// The package id is normally the map key in ToolsPackagesMap; Id may still be
// present in JSON via the omitempty tag.
type ToolsPackage struct {
	Id      string `json:"id,omitempty"`
	Version string `json:"version,omitempty"`
	Path    string `json:"path,omitempty"`
	Type    string `json:"type,omitempty"`
}

// ToolsPackagesMap is the top-level tools.json object: package id → entries.
type ToolsPackagesMap map[string][]ToolsPackage

// Count returns the total number of package entries across all ids.
func (t ToolsPackagesMap) Count() int {
	n := 0
	for _, pkgs := range t {
		n += len(pkgs)
	}
	return n
}

// Equal reports whether two ToolsPackage values match on all fields.
func (t ToolsPackage) Equal(other ToolsPackage) bool {
	return t.Id == other.Id && t.Version == other.Version && t.Path == other.Path && t.Type == other.Type
}

// DefaultToolsJsonFile returns the default shared tools.json path
// (~/.silabs/tools.json).
//
// It panics if the user home directory cannot be determined.
func DefaultToolsJsonFile() string {
	root, err := silabsRootPath()
	if err != nil {
		panic("Could not locate user home directory.")
	}
	return filepath.Join(root, "tools.json")
}

// silabsRootPath returns the shared Silicon Labs root directory (~/.silabs)
// without creating it. The home directory comes from os.UserHomeDir, so it
// honors $HOME (and %USERPROFILE% on Windows). Both DefaultToolsJsonFile and
// the legacy install-directory fallback derive their paths from here.
func silabsRootPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("could not determine user home directory: %w", err)
	}
	return filepath.Join(home, silabsRootDirectory), nil
}

// ToolsJsonExists reports whether path refers to an existing regular file.
// Directories and missing paths yield false.
func ToolsJsonExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

// DefaultToolsJsonExists reports whether the default tools.json
// (see DefaultToolsJsonFile) exists as a regular file.
func DefaultToolsJsonExists() bool {
	return ToolsJsonExists(DefaultToolsJsonFile())
}

// ReadToolsJson reads and parses tools.json from path into a ToolsPackagesMap.
// A missing file yields an empty map and a nil error. Empty file content also
// yields an empty map.
func ReadToolsJson(path string) (ToolsPackagesMap, error) {
	tools := ToolsPackagesMap{}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return tools, nil
		}
		return nil, fmt.Errorf("failed to read %s: %w", path, err)
	}
	if len(data) == 0 {
		return tools, nil
	}
	if err := json.Unmarshal(data, &tools); err != nil {
		return nil, fmt.Errorf("failed to parse tools.json: %w", err)
	}
	if runtime.GOOS == "windows" {
		for id := range tools {
			pkgs := tools[id]
			for i := range pkgs {
				pkgs[i].Path = filepath.FromSlash(pkgs[i].Path)
			}
			tools[id] = pkgs
		}
	}
	return tools, nil
}

// ReadDefaultToolsJson reads ~/.silabs/tools.json.
func ReadDefaultToolsJson() (ToolsPackagesMap, error) {
	return ReadToolsJson(DefaultToolsJsonFile())
}

// existingSortedEntries returns the entries that have a non-empty Path which
// exists on disk, ordered by descending version (CompareVersionStrings). The
// input order is not assumed to be meaningful; entries with equal versions keep
// their original relative order. The returned slice is a fresh copy.
func existingSortedEntries(pkgs []ToolsPackage) []ToolsPackage {
	out := make([]ToolsPackage, 0, len(pkgs))
	for _, pkg := range pkgs {
		if pkg.Path == "" {
			continue
		}
		if _, err := os.Stat(pkg.Path); err != nil {
			continue
		}
		out = append(out, pkg)
	}
	sort.SliceStable(out, func(i, j int) bool {
		return CompareVersionStrings(out[i].Version, out[j].Version) > 0
	})
	return out
}

// LocateToolsPackage returns the best installed entry for package id from
// tools. Only entries whose Path is non-empty and exists on disk qualify; among
// those the highest version (per CompareVersionStrings, so non-SemVer versions
// such as "12.2.rel1" are tolerated) wins, and the first listed entry wins on
// ties. The result is a pointer to a copy, so modifying it does not affect
// tools. An empty id, an unknown id, or no qualifying entry yields an error.
func LocateToolsPackage(tools ToolsPackagesMap, id string) (*ToolsPackage, error) {
	if id == "" {
		return nil, fmt.Errorf("package id is empty")
	}
	pkgs, ok := tools[id]
	if !ok || len(pkgs) == 0 {
		return nil, fmt.Errorf("package %q not found in tools.json", id)
	}
	hasPath := false
	for _, pkg := range pkgs {
		if pkg.Path != "" {
			hasPath = true
			break
		}
	}
	if !hasPath {
		return nil, fmt.Errorf("package %q has no path in tools.json", id)
	}
	best := existingSortedEntries(pkgs)
	if len(best) == 0 {
		return nil, fmt.Errorf("package %q has no existing path in tools.json", id)
	}
	result := best[0]
	return &result, nil
}

// LocateToolsPackagePath returns the install path for package id from tools.
// It delegates to LocateToolsPackage: the highest-version entry whose Path
// exists on disk is used. Empty id, missing id, missing path, or a path that
// does not exist yields an error.
func LocateToolsPackagePath(tools ToolsPackagesMap, id string) (string, error) {
	pkg, err := LocateToolsPackage(tools, id)
	if err != nil {
		return "", err
	}
	return pkg.Path, nil
}

// defaultInstallProbeIds lists the package ids probed, in order, by
// ResolveInstallDirFromTools when no explicit ids are given.
var defaultInstallProbeIds = []string{"sdm-service", "sdm-cli", "sdm", "sdm-meta", "commander"}

// installDirFromEntries returns the first entry-derived install directory that
// holds a valid local.json manifest, trying entries from highest version down.
func installDirFromEntries(pkgs []ToolsPackage) (string, bool) {
	for _, entry := range existingSortedEntries(pkgs) {
		// Normalize first so a trailing slash cannot turn Dir into a no-op.
		cleanPath := filepath.Clean(filepath.FromSlash(entry.Path))
		candidate := filepath.Dir(cleanPath)
		// SLT's own <activeRoot>/local.json is a top-level JSON array and is
		// rejected by the manifest check.
		if IsValidLocalManifest(filepath.Join(candidate, "local.json")) {
			return candidate, true
		}
	}
	return "", false
}

// ResolveInstallDirFromTools derives the active package install directory from
// tools: the parent directory of a probed package's install path, provided it
// contains a valid local.json manifest.
//
// When probeIds are given they are probed in the order given and nothing else
// is considered. When none are given, the default ids "sdm-service", "sdm-cli",
// "sdm", "sdm-meta" and "commander" are probed first, followed by every other
// entry (in sorted-id order) whose Type is not "system".
//
// For each probed id only entries with an existing, non-empty Path qualify,
// tried from the highest version down. The path is cleaned (so trailing slashes
// are ignored) before taking its parent, and the parent must contain a valid
// local.json. The first valid directory is returned; otherwise an error.
func ResolveInstallDirFromTools(tools ToolsPackagesMap, probeIds ...string) (string, error) {
	probed := make([]string, 0, len(probeIds))
	if len(probeIds) > 0 {
		for _, id := range probeIds {
			if dir, ok := installDirFromEntries(tools[id]); ok {
				return dir, nil
			}
			probed = append(probed, id)
		}
	} else {
		isDefault := make(map[string]bool, len(defaultInstallProbeIds))
		for _, id := range defaultInstallProbeIds {
			isDefault[id] = true
			if dir, ok := installDirFromEntries(tools[id]); ok {
				return dir, nil
			}
			probed = append(probed, id)
		}
		for _, id := range sortedToolsIds(tools) {
			if isDefault[id] {
				continue
			}
			var nonSystem []ToolsPackage
			for _, pkg := range tools[id] {
				if pkg.Type != "system" {
					nonSystem = append(nonSystem, pkg)
				}
			}
			if dir, ok := installDirFromEntries(nonSystem); ok {
				return dir, nil
			}
		}
	}
	return "", fmt.Errorf("no install directory with a valid local.json found in tools.json (probed %s)",
		strings.Join(probed, ", "))
}

// ResolveActiveInstallDir returns the directory holding the active package
// install manifest (local.json).
//
// If ~/.silabs/tools.json exists it is authoritative: the directory is derived
// via ResolveInstallDirFromTools(tools, probeIds...) and any failure is
// returned without falling back to the legacy location. If tools.json does not
// exist, the legacy directory ~/.silabs/slt/installs/archive is used, but only
// when it contains a valid local.json. Otherwise an error is returned.
func ResolveActiveInstallDir(probeIds ...string) (string, error) {
	if DefaultToolsJsonExists() {
		tools, err := ReadDefaultToolsJson()
		if err != nil {
			return "", err
		}
		return ResolveInstallDirFromTools(tools, probeIds...)
	}
	root, err := silabsRootPath()
	if err != nil {
		return "", err
	}
	legacy := filepath.Join(root, silabsRelativeInstallDirectory)
	if !IsValidLocalManifest(filepath.Join(legacy, "local.json")) {
		return "", fmt.Errorf("no tools.json found and no valid local.json in %s", legacy)
	}
	return legacy, nil
}

// FindActivePackage looks up package id (optionally filtered by tags) in the
// active install directory's local.json, as located by ResolveActiveInstallDir.
// The result of FindLocalPackageFrom is returned unchanged: (nil, nil) when the
// package is not found, and (nil, err) when resolution, reading or parsing fails.
func FindActivePackage(id string, tags ...string) (*WingLocalPackage, error) {
	dir, err := ResolveActiveInstallDir()
	if err != nil {
		return nil, err
	}
	return FindLocalPackageFrom(filepath.Join(dir, "local.json"), id, tags...)
}

// sortedToolsIds returns package ids in sorted order for stable output.
func sortedToolsIds(tools ToolsPackagesMap) []string {
	ids := make([]string, 0, len(tools))
	for id := range tools {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

// PrintToolsJson prints a human-readable listing of tools with emojis.
// path is shown in the header (the tools.json file that was read).
func PrintToolsJson(tools ToolsPackagesMap, path string, noEmoji bool) error {
	if tools == nil {
		tools = ToolsPackagesMap{}
	}
	count := tools.Count()
	fmt.Printf("%v Locally installed tools.json: %v, contains %v %v\n",
		w_go.EmojiWrench.Emoji(noEmoji), path, count, w_go.Plural("package", count))

	for _, id := range sortedToolsIds(tools) {
		for _, pkg := range tools[id] {
			fmt.Printf("  %v %v", w_go.EmojiSubtree.Emoji(noEmoji), id)
			if pkg.Version != "" {
				fmt.Printf(" %v", pkg.Version)
			}
			if pkg.Type != "" {
				fmt.Printf(" [%v]", pkg.Type)
			}
			if pkg.Path != "" {
				fmt.Printf(" %v %v", w_go.EmojiRightBoldArrow.Emoji(noEmoji), pkg.Path)
			}
			fmt.Println()
		}
	}
	return nil
}

// PrintToolsJsonJSON pretty-prints tools to stdout as indented JSON.
func PrintToolsJsonJSON(tools ToolsPackagesMap) error {
	if tools == nil {
		tools = ToolsPackagesMap{}
	}
	ordered := make(map[string][]ToolsPackage, len(tools))
	for _, id := range sortedToolsIds(tools) {
		ordered[id] = tools[id]
	}

	data, err := json.MarshalIndent(ordered, "", "  ")
	if err != nil {
		return err
	}
	_, err = fmt.Println(string(data))
	return err
}
