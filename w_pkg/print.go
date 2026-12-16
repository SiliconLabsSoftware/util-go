// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_pkg

import (
	"fmt"
	"sort"

	"github.com/SiliconLabsSoftware/util-go/w_go"
)

func PerformInteractiveUpdates(noEmoji bool, sec *w_go.DownloadOptions) error {
	updatedPackages, err := PrintUpgradeList(noEmoji)
	if err != nil {
		return err
	}
	if len(updatedPackages) > 0 {
		yes := w_go.YesNo("Updates are available. Do you wish to update?", noEmoji)
		if yes {
			err = PerformUpdates(updatedPackages, noEmoji, sec)
			if err != nil {
				return err
			}
		}
	}
	return nil
}

// Queries and prints out the state of local packages.
func PrintLocalPackages(noEmoji bool) error {
	li, err := ReadLocalInfo()
	if err != nil {
		return err
	}
	fmt.Printf("%v Installed %v %v at: %v\n", w_go.EmojiCheck.Emoji(noEmoji), li.Count(), w_go.Plural("package", li.Count()), li.MetaFile)
	for _, pkg := range li.Packages {
		fmt.Printf("  %v %v", w_go.EmojiSubtree.Emoji(noEmoji), pkg.Label())
		printPackageTags(pkg.Tags)
		fmt.Printf(" %v %v", w_go.EmojiRightBoldArrow.Emoji(noEmoji), pkg.InstallPath)
		if pkg.Path != "" {
			fmt.Printf(" [%s]", pkg.Path)
		}
		fmt.Println()
	}

	fmt.Printf("\n%v Other metadata:\n", w_go.EmojiPointRight.Emoji(noEmoji))
	fmt.Printf("  %v metafile: %v\n", w_go.EmojiSubtree.Emoji(noEmoji), li.MetaFile)
	fmt.Printf("  %v feature level: %v\n", w_go.EmojiSubtree.Emoji(noEmoji), li.FeatureLevel)
	fmt.Printf("  %v distro sites used:\n", w_go.EmojiSubtree.Emoji(noEmoji))
	for _, d := range li.Distro {
		fmt.Printf("     %v %v\n", w_go.EmojiSubtree.Emoji(noEmoji), d)
	}
	return WriteLocalInfo(li)
}

func printPackageTags(tags []string) {
	if len(tags) == 0 {
		fmt.Printf("")
	} else {
		fmt.Print(" [")
		sep := " "
		for _, tag := range tags {
			fmt.Printf("%v%v", sep, tag)
			sep = ", "
		}
		fmt.Print(" ]")
	}

}

func printGroupPackages(noEmoji bool, pkgs [](*WingGroupPackage)) {
	if len(pkgs) == 0 {
		fmt.Printf("")
	} else {
		fmt.Print(" [")
		sep := " "
		for _, pkg := range pkgs {
			pkgType := ""
			if pkg.IndependentPackage {
				pkgType = w_go.EmojiPackage.Emoji(noEmoji)
			}
			fmt.Printf("%v%v%v:%v", sep, pkgType, pkg.Id, pkg.Version)
			sep = ", "
		}
		fmt.Print(" ]")
	}

}

// Prints out the package. If id is invalid, it prints that out.
func PrintRemotePackages(pkgIds []string, noEmoji bool) error {
	siteArray, _, err := ReadRemoteInfo()
	if err != nil {
		return err
	}
	if len(siteArray) == 0 {
		fmt.Printf("%v Distro was parsed successfully, but it does not contain any sites.\n", w_go.EmojiWarning.Emoji(noEmoji))
		return nil
	}

	for _, pkgId := range pkgIds {
		fmt.Printf("%v Searching for '%v':\n", w_go.EmojiMagnifierRight.Emoji(noEmoji), pkgId)
		found := false
		for _, site := range siteArray {

			if len(site.Groups) > 0 {
				for _, item := range site.Groups {
					if item.Id != pkgId {
						continue
					}
					found = true
					fmt.Printf("   %v: %v %v: %v", w_go.EmojiGiftPackage.Emoji(noEmoji), item.Id, item.Version, item.Name)
					printGroupPackages(noEmoji, item.GroupPackages)
					fmt.Println()
				}
			}

			sort.Sort(PackageByPlatform(site.Packages))
			if len(site.Packages) > 0 {
				for _, item := range site.Packages {
					if item.Id != pkgId {
						continue
					}
					found = true

					fmt.Printf("   %v: %v %v+%v: %v", w_go.EmojiPackage.Emoji(noEmoji), item.Id, item.Version, item.Build, item.Name)
					fmt.Printf("\n     %v OS: %v\n", w_go.EmojiSubtree.Emoji(noEmoji), item.Os)
					fmt.Printf("     %v Architecture: %v\n", w_go.EmojiSubtree.Emoji(noEmoji), item.Arch)
					fmt.Printf("     %v Path: %v\n", w_go.EmojiSubtree.Emoji(noEmoji), item.Path)
					fmt.Printf("     %v Directory: %v\n", w_go.EmojiSubtree.Emoji(noEmoji), item.Dir)
					fmt.Printf("     %v Content: %v\n", w_go.EmojiSubtree.Emoji(noEmoji), item.Content)
					fmt.Printf("     %v Package URL: %v\n", w_go.EmojiSubtree.Emoji(noEmoji), item.Url)
					fmt.Printf("     %v Package hash: %v\n", w_go.EmojiSubtree.Emoji(noEmoji), item.Hash)
					fmt.Printf("     %v Readme URL: %v\n", w_go.EmojiSubtree.Emoji(noEmoji), item.ReadmeUrl)
					fmt.Printf("     %v Release notes URL: %v\n", w_go.EmojiSubtree.Emoji(noEmoji), item.ReleaseNotesUrl)
					fmt.Printf("     %v Tags: ", w_go.EmojiSubtree.Emoji(noEmoji))
					printPackageTags(item.Tags)
					fmt.Printf("\n     %v Force clean: %v\n", w_go.EmojiSubtree.Emoji(noEmoji), item.ForceClean)
					fmt.Printf("     %v Compatible version: %v\n", w_go.EmojiSubtree.Emoji(noEmoji), item.CompatibleVersion)
					fmt.Printf("     %v Independent package: %v\n", w_go.EmojiSubtree.Emoji(noEmoji), item.IndependentPackage)
					fmt.Println()
				}
			}
		}
		if !found {
			fmt.Printf("   %v not found.\n", w_go.EmojiOneWayStreet.Emoji(noEmoji))
		}
	}
	return nil
}

// PrintSite prints one site's groups and packages using the same formatting as
// PrintPackageList, without touching local install metadata.
func PrintSite(site *WingSite, noEmoji bool) {
	if site == nil {
		return
	}
	fmt.Printf("\n%v %v: %v\n", w_go.EmojiCheck.Emoji(noEmoji), site.Description, site.Url)

	if len(site.Groups) > 0 {
		fmt.Printf("\n%v %v %v:\n", w_go.EmojiGiftPackage.Emoji(noEmoji), len(site.Groups), w_go.Plural("group", len(site.Groups)))
		for _, item := range site.Groups {
			fmt.Printf(" %v %v %v: %v", w_go.EmojiSubtree.Emoji(noEmoji), item.Id, item.Version, item.Name)
			printGroupPackages(noEmoji, item.GroupPackages)
			fmt.Println()
		}
	}

	sort.Sort(PackageByPlatform(site.Packages))
	if len(site.Packages) > 0 {
		fmt.Printf("\n%v %v %v:\n", w_go.EmojiPackage.Emoji(noEmoji), len(site.Packages), w_go.Plural("package", len(site.Packages)))
		platform := "----"
		for _, item := range site.Packages {
			pkgOs := item.Os
			pkgArch := item.Arch
			pkgPlatform := pkgOs + "/" + pkgArch

			if pkgPlatform != platform {
				platform = pkgPlatform
				ch := ""
				if w_go.IsOsLinux(pkgOs) {
					ch = w_go.EmojiLinux.Emoji(noEmoji)
				} else if w_go.IsOsWindows(pkgOs) {
					ch = w_go.EmojiWindows.Emoji(noEmoji)
				} else if w_go.IsOsMac(pkgOs) {
					ch = w_go.EmojiMac.Emoji(noEmoji)
				} else {
					ch = w_go.EmojiBooks.Emoji(noEmoji)
				}
				archOutput := platform
				if archOutput == "/" {
					archOutput = " not architecture specific"
				}
				fmt.Printf("\n%v%v:\n", ch, archOutput)
			}
			fmt.Printf(" %v %v %v+%v: %v", w_go.EmojiSubtree.Emoji(noEmoji), item.Id, item.Version, item.Build, item.Name)
			printPackageTags(item.Tags)
			fmt.Println()
		}
	}
}

// Prints out the packages available on remote server.
func PrintPackageList(noEmoji bool) error {
	siteArray, url, err := ReadRemoteInfo()
	if err != nil {
		return err
	}
	if len(siteArray) == 0 {
		fmt.Printf("%v Distro was parsed successfully, but it does not contain any sites.\n", w_go.EmojiWarning.Emoji(noEmoji))
		return nil
	}

	li, err := ReadLocalInfo()
	if err != nil {
		return err
	}
	recordDistroIntoLocalInfo(li)
	defer WriteLocalInfo(li)

	fmt.Printf("Distro url: %v\n\n", url)
	for _, site := range siteArray {
		PrintSite(site, noEmoji)
	}

	return nil
}
