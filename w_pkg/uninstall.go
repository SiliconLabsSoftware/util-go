// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_pkg

import "fmt"

// Uninstalls a given specific package by removing it and potentially any dependencies depending on other parameter settings,
// if possible.
func UninstallPackage(pkgId string, version string, includeDeps bool, force bool) (*WingLocalPackage, error) {
	// TODO part of later tickets to implement these features here.
	if includeDeps || !force {
		return nil, fmt.Errorf("non-forced package removal or total dependency uninstallation are currently not supported. Cannot uninstall %s %s under these conditions", pkgId, version)
	}

	localPkg, err := RemoveVersionedPackage(pkgId, version, nil)
	if err != nil {
		return nil, fmt.Errorf("could not uninstall %s %s: %v", pkgId, version, err)
	}

	// Package removal has been indicated successful at this point. Return what we removed for clients.
	return localPkg, nil
}
