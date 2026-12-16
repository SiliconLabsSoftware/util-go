// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

// Registry functionality.

package w_apack

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/tidwall/gjson"
)

const apackJSONFilename = "apack.json"
const apackJSONLinkFilename = "apack-link.json"
const apackRegistryDirName = ".silabs"
const apackRegistryFilename = "apack-registry.json"
const defaultRegistryRelativeDir = "slt/installs/archive"

// registryFilePath returns the path to ~/.silabs/apack-registry.json.
func registryFilePath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve home directory: %w", err)
	}
	return filepath.Join(home, apackRegistryDirName, apackRegistryFilename), nil
}

// defaultRegistryDirectory returns ~/.silabs/slt/installs/archive.
func defaultRegistryDirectory() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve home directory: %w", err)
	}
	return filepath.Join(home, apackRegistryDirName, defaultRegistryRelativeDir), nil
}

// LoadRegisteredDirectory attempts to load an adapter pack from directory and
// returns a RegisteredAdapterPack with state and loadError set accordingly.
func LoadRegisteredDirectory(directory string) RegisteredAdapterPack {
	registered := RegisteredAdapterPack{
		directory: directory,
		state:     AdapterPackLoadStateNotLoaded,
	}

	pack, err := LoadAdapterPack(directory)
	if err != nil {
		registered.state = AdapterPackLoadStateLoadFailure
		registered.loadError = err
		return registered
	}

	registered.state = AdapterPackLoadStateLoadSuccess
	registered.adapterPack = &pack
	return registered
}

// LoadedRegistryFromDirectory builds a LoadedRegistry containing a single
// RegisteredAdapterPack loaded from directory (success or failure).
func LoadedRegistryFromDirectory(directory string) LoadedRegistry {
	return LoadedRegistry{
		packs: []RegisteredAdapterPack{LoadRegisteredDirectory(directory)},
	}
}

// LoadRegistry reads ~/.silabs/apack-registry.json (a JSON array of directory paths)
// and loads each entry via LoadRegisteredDirectory. If the file does not exist, it is
// created with a single default entry (~/.silabs/slt/installs/archive) and then loaded.
// Invalid JSON or other read failures return an error.
func LoadRegistry() (LoadedRegistry, error) {
	path, err := registryFilePath()
	if err != nil {
		return LoadedRegistry{}, err
	}
	return loadRegistryFromFile(path)
}

// ListRegistryDirectories returns the directory paths stored in ~/.silabs/apack-registry.json
// without loading adapter packs. If the file does not exist, returns the default path
// ~/.silabs/slt/installs/archive (without creating the file).
func ListRegistryDirectories() ([]string, error) {
	path, err := registryFilePath()
	if err != nil {
		return nil, err
	}
	return readRegistryDirectories(path)
}

// AddRegistryDirectory appends directory to ~/.silabs/apack-registry.json if it is not
// already listed. Returns true when the path was added, false when it was already present.
func AddRegistryDirectory(directory string) (bool, error) {
	path, err := registryFilePath()
	if err != nil {
		return false, err
	}
	return addRegistryDirectory(path, directory)
}

// RemoveRegistryDirectory removes directory from ~/.silabs/apack-registry.json if present.
// Returns true when the path was removed, false when it was not listed.
func RemoveRegistryDirectory(directory string) (bool, error) {
	path, err := registryFilePath()
	if err != nil {
		return false, err
	}
	return removeRegistryDirectory(path, directory)
}

func loadRegistryFromFile(path string) (LoadedRegistry, error) {
	directories, err := readRegistryDirectories(path)
	if err != nil {
		return LoadedRegistry{}, err
	}
	if err := materializeRegistryFileIfMissing(path, directories); err != nil {
		return LoadedRegistry{}, err
	}

	registry := LoadedRegistry{
		packs: make([]RegisteredAdapterPack, 0, len(directories)),
	}
	for _, directory := range directories {
		registry.packs = append(registry.packs, LoadRegisteredDirectory(directory))
	}
	return registry, nil
}

func readRegistryDirectories(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return missingRegistryDirectories(path)
		}
		return nil, fmt.Errorf("read %s: %w", path, err)
	}

	var directories []string
	if err := json.Unmarshal(data, &directories); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	if directories == nil {
		directories = []string{}
	}
	return directories, nil
}

// missingRegistryDirectories returns the implicit default registry contents when
// path is the real ~/.silabs/apack-registry.json and that file is absent. Other
// missing paths (e.g. tests) are treated as an empty list.
func missingRegistryDirectories(path string) ([]string, error) {
	registryPath, err := registryFilePath()
	if err != nil {
		return nil, err
	}
	if path != registryPath {
		return []string{}, nil
	}
	defaultDir, err := defaultRegistryDirectory()
	if err != nil {
		return nil, err
	}
	return []string{defaultDir}, nil
}

// materializeRegistryFileIfMissing creates the real registry JSON file when it is
// missing, writing directories (typically the default archive path). Non-registry
// paths are left untouched so tests can use temporary missing files.
func materializeRegistryFileIfMissing(path string, directories []string) error {
	if _, err := os.Stat(path); err == nil {
		return nil
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("stat %s: %w", path, err)
	}

	registryPath, err := registryFilePath()
	if err != nil {
		return err
	}
	if path != registryPath {
		return nil
	}
	return writeRegistryDirectories(path, directories)
}

func writeRegistryDirectories(path string, directories []string) error {
	if directories == nil {
		directories = []string{}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create registry directory %s: %w", filepath.Dir(path), err)
	}
	data, err := json.MarshalIndent(directories, "", "  ")
	if err != nil {
		return fmt.Errorf("encode registry: %w", err)
	}
	data = append(data, '\n')
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}

func addRegistryDirectory(path, directory string) (bool, error) {
	directories, err := readRegistryDirectories(path)
	if err != nil {
		return false, err
	}
	for _, existing := range directories {
		if existing == directory {
			return false, nil
		}
	}
	directories = append(directories, directory)
	if err := writeRegistryDirectories(path, directories); err != nil {
		return false, err
	}
	return true, nil
}

func removeRegistryDirectory(path, directory string) (bool, error) {
	directories, err := readRegistryDirectories(path)
	if err != nil {
		return false, err
	}
	next := make([]string, 0, len(directories))
	removed := false
	for _, existing := range directories {
		if existing == directory {
			removed = true
			continue
		}
		next = append(next, existing)
	}
	if !removed {
		return false, nil
	}
	if err := writeRegistryDirectories(path, next); err != nil {
		return false, err
	}
	return true, nil
}

// LoadAdapterPack resolves apackJsonOrDirectoryPath to an apack.json file (either
// the path to that file, or directory containing apack.json), validates JSON, loads
// the root via gjson.Get (@this into AdapterPack.apackJson for unstructured querying).
// On resolve/read failure, fewer fields are populated. If JSON parsing fails after a
// successful read, isValid is false and apackJson is left unset.
func LoadAdapterPack(apackJsonOrDirectoryPath string) (AdapterPack, error) {
	path, err := resolveApackJSONPath(apackJsonOrDirectoryPath)
	if err != nil {
		return AdapterPack{
			isValid:       false,
			apackJsonPath: apackJsonOrDirectoryPath,
		}, err
	}
	dir := filepath.Dir(path)
	pack := AdapterPack{
		apackJsonPath:  path,
		apackDirectory: dir,
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return pack, fmt.Errorf("read apack.json: %w", err)
	}

	if !gjson.ValidBytes(data) {
		pack.isValid = false
		return pack, fmt.Errorf("invalid JSON in %s", path)
	}

	root := gjson.GetBytes(data, "@this")
	if !root.Exists() {
		pack.isValid = false
		return pack, fmt.Errorf("could not parse JSON root in %s", path)
	}

	pack.apackId = root.Get("id").String()
	pack.apackJson = ApackJson{Result: root}
	pack.label = root.Get("label").String()
	pack.description = root.Get("description").String()
	pack.featureLevel = root.Get("featureLevel").String()
	pack.requiredFeatureLevel = root.Get("requiredFeatureLevel").String()
	pack.isValid = true
	pack.functions = make(map[string]ApackFunction)
	pack.tests = make([]ApackTest, 0)
	pack.executables = make([]ApackExecutable, 0)

	// path array
	p := root.Get("path")
	if p.Exists() && p.IsArray() {
		p.ForEach(func(key, value gjson.Result) bool {
			if value.Type == gjson.String {
				pack.path = append(pack.path, value.String())
			}
			return true
		})
	}

	// Determine the pack.aiVisibility based on the "aiVisibility" attribute in the JSON. If it's not present, default to "restrictive".
	// If it's present but not one of the valid values, log a warning and default to "disable".
	aiVisStr := root.Get("aiVisibility").String()
	switch aiVisStr {
	case string(AiVisibilityDisable):
		pack.aiVisibility = AiVisibilityDisable
	case string(AiVisibilityPermissive):
		pack.aiVisibility = AiVisibilityPermissive
	case string(AiVisibilityRestrictive):
		pack.aiVisibility = AiVisibilityRestrictive
	default:
		pack.aiVisibility = AiVisibilityRestrictive
	}

	// Now, if the read-in JSON is an array, or if it contains a "link" attribute at the top, then it is a link and has children.
	var linkArray gjson.Result
	if root.IsArray() {
		linkArray = root
	} else if root.Get("link").IsArray() {
		linkArray = root.Get("link")
	}

	if linkArray.Exists() {
		// Iterate over the array and load each linked apack, adding to pack.linkedAdapterPacks. If any fail to load, log the error and skip that one, but keep going with the rest.
		linkArray.ForEach(func(key, value gjson.Result) bool {
			if value.Type != gjson.String {
				// These are special "search" cases and such.
				var search = value.Get("type")
				if search.Exists() && search.Type == gjson.String && search.String() == "search" {
					// Search case iterates over first level subdirectories of pack.apackDirectory and loads each subdirectory as an adapter pack.
					// It should NOT recursively iterate over entire tree, only first level subdirectories.

					entries, err := os.ReadDir(pack.apackDirectory)
					if err != nil {
						fmt.Printf("Error reading directory %s for search link: %v\n", pack.apackDirectory, err)
						return true // continue iterating
					}

					for _, entry := range entries {
						if entry.IsDir() {
							linkedPath := filepath.Join(pack.apackDirectory, entry.Name())
							linkedPack, err := LoadAdapterPack(linkedPath)
							if err != nil {
								// That's fine, not everything has to be adapter pack.
								continue
							} else {
								pack.linkedAdapterPacks = append(pack.linkedAdapterPacks, linkedPack)
							}
						}
					}
				} else {
					fmt.Printf("Invalid type entry in %s: expected string, only type \"search\" is supported.\n", value.String())
					return true // continue iterating
				}
			} else {
				// These are plain strings, that are just names of the files.
				linkedPath := filepath.Join(pack.apackDirectory, value.String())
				linkedPack, err := LoadAdapterPack(linkedPath)
				if err != nil {
					fmt.Printf("Error loading linked adapter pack at %s: %v\n", linkedPath, err)
				} else {
					pack.linkedAdapterPacks = append(pack.linkedAdapterPacks, linkedPack)
				}
			}
			return true // continue iterating
		})
	}

	// We have loaded everything in now, including the linked adapter packs recursively.
	// Now we have to process the data for a given adapter pack:
	err = pack.processData(root)
	if err != nil {
		return pack, fmt.Errorf("Error while processing data for %s: %w", path, err)
	}

	return pack, nil
}

func (ap *AdapterPack) processData(root gjson.Result) error {
	allFunctions := root.Get("function.@keys")
	for _, functionKey := range allFunctions.Array() {
		functionData := root.Get(fmt.Sprintf("function.%s", functionKey.String()))
		function := ApackFunction{
			name:         functionKey.String(),
			cmd:          functionData.Get("cmd").String(),
			aiVisibility: AiVisibility(functionData.Get("aiVisibility").String()),
		}
		ap.functions[function.name] = function
	}

	allExecutables := root.Get("executable.@keys")
	for _, exeKey := range allExecutables.Array() {
		exeData := root.Get(fmt.Sprintf("executable.%s", exeKey.String()))

		s := strings.Split(exeKey.String(), ":")

		var exe ApackExecutable
		if len(s) < 2 {
			exe = ApackExecutable{
				name:     exeKey.String(),
				exe:      exeKey.String(),
				platform: nil,
			}
		} else {
			exe = ApackExecutable{
				name:     exeKey.String(),
				exe:      s[0],
				platform: createPlatform(s[1]),
			}
		}

		exeData.Get("lib").ForEach(func(key, value gjson.Result) bool {
			exe.lib = append(exe.lib, value.String())
			return true
		})
		exeData.Get("arg").ForEach(func(key, value gjson.Result) bool {
			exe.arg = append(exe.arg, value.String())
			return true
		})
		ap.executables = append(ap.executables, exe)
	}
	return nil
}

func createPlatform(s string) *ApackPlatform {
	parts := strings.Split(s, ".")
	if len(parts) < 2 {
		// Accept short OS-only platform strings and default the architecture.
		switch s {
		case "linux":
			return &ApackPlatform{os: "linux", arch: "amd64"}
		case "windows", "win", "win32":
			return &ApackPlatform{os: "windows", arch: "amd64"}
		case "darwin", "mac", "macosx":
			return &ApackPlatform{os: "darwin", arch: "amd64"}
		}
		fmt.Printf("Invalid platform string (too few parts): %s\n", s)
		return nil
	}
	var os string
	var arch string
	switch parts[0] {
	case "windows", "win", "Windows", "WIN", "win32", "Win32":
		os = "windows"
	case "linux", "Linux", "LINUX":
		os = "linux"
	case "darwin", "Darwin", "mac", "Mac", "MAC", "macosx", "MacOSX", "macos", "MacOS":
		os = "darwin"
	default:
		fmt.Printf("Invalid OS in platform string: %s\n", s)
		return nil
	}

	switch parts[1] {
	case "amd64", "x86_64", "x64", "x86":
		arch = "amd64"
	case "arm64", "aarch64":
		arch = "arm64"
	default:
		fmt.Printf("Invalid architecture in platform string: %s\n", s)
		return nil
	}

	return &ApackPlatform{
		os:   os,
		arch: arch,
	}
}

func resolveApackJSONPath(apackJsonOrDirectoryPath string) (string, error) {
	if apackJsonOrDirectoryPath == "" {
		return "", errors.New("adapter pack path is empty")
	}
	clean := filepath.Clean(apackJsonOrDirectoryPath)
	fi, err := os.Stat(clean)
	if err != nil {
		return "", err
	}
	if fi.IsDir() {
		joined := filepath.Join(clean, apackJSONFilename)
		if _, err := os.Stat(joined); err != nil {
			joined = filepath.Join(clean, apackJSONLinkFilename)
			if _, err := os.Stat(joined); err != nil {
				return "", fmt.Errorf("%s: %w", joined, err)
			}
		}
		return joined, nil
	}
	return clean, nil
}

func GetAdapterPack(apackId string) {

}
