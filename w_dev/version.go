// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_dev

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Masterminds/semver/v3"
)

// ReadVersion reads a semantic version from path.
//
// If path is a directory, the VERSION file inside it is used. If path is a
// file, that file is read directly. Leading "v" is accepted (v1.2.3 and
// 1.2.3 both parse). Returns an error if the path does not exist or the
// contents are not a semantic version.
func ReadVersion(path string) (*semver.Version, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	filePath := path
	if info.IsDir() {
		filePath = filepath.Join(path, "VERSION")
	}
	raw, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}
	text := strings.TrimSpace(string(raw))
	ver, err := semver.NewVersion(text)
	if err != nil {
		return nil, fmt.Errorf("%s: not a semantic version: %q", filePath, text)
	}
	return ver, nil
}

// MatchesVersion reports whether version equals the semantic version at path
// (see ReadVersion). Leading "v" on either side is ignored for comparison.
// Returns an error if version is not a semantic version, or if ReadVersion
// fails.
func MatchesVersion(version string, path string) (bool, error) {
	want, err := semver.NewVersion(strings.TrimSpace(version))
	if err != nil {
		return false, fmt.Errorf("version %q is not a semantic version: %w", version, err)
	}
	got, err := ReadVersion(path)
	if err != nil {
		return false, err
	}
	return want.Equal(got), nil
}
