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
func DefaultToolsJsonFile() string {
	home, err := os.UserHomeDir()
	if err != nil {
		panic("Could not locate user home directory.")
	}
	return filepath.Join(home, silabsRootDirectory, "tools.json")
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

// LocateToolsPackagePath returns the install path for package id from tools.
// If multiple entries exist for the id, the first entry with a non-empty Path
// is used. Missing id or empty path yields an error.
func LocateToolsPackagePath(tools ToolsPackagesMap, id string) (string, error) {
	if id == "" {
		return "", fmt.Errorf("package id is empty")
	}
	pkgs, ok := tools[id]
	if !ok || len(pkgs) == 0 {
		return "", fmt.Errorf("package %q not found in tools.json", id)
	}
	for _, pkg := range pkgs {
		if pkg.Path != "" {
			return pkg.Path, nil
		}
	}
	return "", fmt.Errorf("package %q has no path in tools.json", id)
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
