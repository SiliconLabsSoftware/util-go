// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_pkg

import "github.com/Masterminds/semver/v3"

type WingVersion struct {
	isLatest bool
	ver      *semver.Version
}

// Version parsing function
func ParseVersion(version string) (*WingVersion, error) {
	if version == "latest" {
		// Latest version. The ver stays nil.
		return &WingVersion{isLatest: true}, nil
	}

	ver, err := semver.NewVersion(version)
	if err != nil {
		return nil, err
	}
	return &WingVersion{ver: ver}, nil
}

// Version comparison function
func (v *WingVersion) Compare(other *WingVersion) int {
	if v.isLatest && other.isLatest {
		return 0
	} else if v.isLatest {
		return 1
	} else if other.isLatest {
		return -1
	}
	return v.ver.Compare(other.ver)
}
