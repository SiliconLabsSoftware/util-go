// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_pkg

import (
	"fmt"
	"github.com/SiliconLabsSoftware/util-go/w_go"
)

// Struct of this type carries along the information about which local package needs to be
// updated with which remote package
type WingPackageUpdate struct {
	localPackage  *WingLocalPackage
	remotePackage *WingPackage
}

func PerformUpdates(packageUpdates []*WingPackageUpdate, noEmoji bool, sec *w_go.DownloadOptions) error {
	fmt.Printf("%v Performing updates...\n", w_go.EmojiWrench.Emoji(noEmoji))
	for _, p := range packageUpdates {
		fmt.Printf("  %v Upgrading %v: %v ==> %v...\n", w_go.EmojiSubtree.Emoji(noEmoji), p.localPackage.Name, p.localPackage.Version, p.remotePackage.Version)
		_, err := RemovePackage(p.localPackage.Id, p.localPackage.Tags)
		if err != nil {
			return fmt.Errorf("could not remove package %v: %v", p.localPackage.Id, err)
		}
		_, err = DownloadAndInstallPackage(p.remotePackage.Id, p.remotePackage.Version, true, p.remotePackage.Tags, sec, nil, nil)
		if err != nil {
			return fmt.Errorf("could not download and install package %v: %v", p.remotePackage.Id, err)
		}
	}
	return nil
}

func PrintUpgradeList(noEmoji bool) ([]*WingPackageUpdate, error) {
	updatedPackages := []*WingPackageUpdate{}
	li, err := ReadLocalInfo()
	if err != nil {
		return updatedPackages, err
	}
	siteArray, _, err := ReadRemoteInfo()
	if err != nil {
		return updatedPackages, err
	}
	recordDistroIntoLocalInfo(li)
	defer WriteLocalInfo(li)

	for _, ri := range siteArray {
		for _, localPackage := range li.Packages {
			remotePackage := ri.Package(localPackage.Id)
			if remotePackage != nil {
				var loc = fmt.Sprintf("%vb%v", localPackage.Version, localPackage.Build)
				var rem = fmt.Sprintf("%vb%v", remotePackage.Version, remotePackage.Build)
				if rem > loc {
					updatedPackages = append(updatedPackages, &WingPackageUpdate{localPackage, remotePackage})
					fmt.Printf("%v ==> %v\n", localPackage.Label(), rem)
				}
			}
		}
	}
	if len(updatedPackages) == 0 {
		fmt.Printf("No updates available.\n")
	}
	return updatedPackages, nil
}
