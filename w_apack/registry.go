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

var adapterPackRegistryInstance AdapterPackRegistry

const apackJSONFilename = "apack.json"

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
			return "", fmt.Errorf("%s: %w", joined, err)
		}
		return joined, nil
	}
	return clean, nil
}

func GetAdapterPack(apackId string) {

}
