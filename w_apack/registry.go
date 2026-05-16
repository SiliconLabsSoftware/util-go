/*
Copyright © 2026 Silicon Labs

Registry functionality.
*/
package w_apack

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/tidwall/gjson"
)

const apackJSONFilename = "apack.json"
const apackJSONLinkFilename = "apack-link.json"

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
	pack.isValid = true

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

	return pack, nil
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
