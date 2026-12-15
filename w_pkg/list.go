// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_pkg

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"github.com/SiliconLabsSoftware/util-go/w_go"
)

func Distro() (*WingDistro, *url.URL, error) {
	distroUrl := GetRootDistroUrl()
	jsonUrl, err := url.Parse(distroUrl)
	if err != nil {
		return nil, jsonUrl, err
	}
	var body []byte
	if jsonUrl.Scheme == "file" {
		if !w_go.PathExists(jsonUrl.Path) {
			return nil, jsonUrl, fmt.Errorf("distro.json file not found: %s", distroUrl)
		}
		if body, err = os.ReadFile(jsonUrl.Path); err != nil {
			return nil, jsonUrl, fmt.Errorf("failed to read distro.json file: %s", err)
		}
	} else {
		body, err = w_go.HttpGet(distroUrl)
		if err != nil {
			return nil, jsonUrl, err
		}
	}
	var distro WingDistro
	err = json.Unmarshal(body, &distro)
	if err != nil {
		return nil, jsonUrl, err
	}
	err = validateFeatureLevel(distro.FeatureLevel, "remote distro.json")
	if err != nil {
		return nil, jsonUrl, err
	}

	for _, site := range distro.Sites {
		err = validateFeatureLevel(site.FeatureLevel, fmt.Sprintf("site '%v' in remote distro.json", site.Id))
		if err != nil {
			return nil, jsonUrl, err
		}
		siteUrl, err := url.Parse(site.Url)
		if err != nil {
			continue
		}
		if siteUrl.Host == "" {
			site.Url = jsonUrl.ResolveReference(siteUrl).String()
		}
	}

	return &distro, jsonUrl, nil
}

func Site(siteInfo *WingSiteInfo) (*WingSite, error) {

	siteUrl, err := url.Parse(siteInfo.Url)
	if err != nil {
		return nil, err
	}

	var body []byte
	if siteUrl.Scheme == "file" {
		if !w_go.PathExists(siteUrl.Path) {
			return nil, fmt.Errorf("site.json file not found: %s", siteInfo.Url)
		}
		if body, err = os.ReadFile(siteUrl.Path); err != nil {
			return nil, fmt.Errorf("failed to read site.json file: %s", err)
		}
	} else {
		body, err = w_go.HttpGet(siteInfo.Url)
		if err != nil {
			return nil, err
		}
	}

	var site WingSite
	err = json.Unmarshal(body, &site)
	if err != nil {
		return nil, err
	}
	site.Url = siteInfo.Url

	err = validateFeatureLevel(site.FeatureLevel, "remote site.json")
	if err != nil {
		return nil, err
	}

	// Absolutize the URLs.
	for _, pkg := range site.Packages {
		u, err := url.Parse(pkg.Url)
		if err != nil {
			continue
		}
		if u.Host == "" {
			pkg.Url = siteUrl.ResolveReference(u).String()
		}

		if len(pkg.ReadmeUrl) > 0 {
			u, err = url.Parse(pkg.ReadmeUrl)
			if err == nil {
				if u.Host == "" {
					pkg.ReadmeUrl = siteUrl.ResolveReference(u).String()
				}
			}
		}

	}

	sort.Sort(site)

	return &site, nil
}

// PathToFileURL converts a local filesystem path to a file:// URL suitable for
// Distro/Site loading.
func PathToFileURL(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	u := &url.URL{Scheme: "file", Path: filepath.ToSlash(abs)}
	if !strings.HasPrefix(u.Path, "/") {
		u.Path = "/" + u.Path
	}
	return u.String(), nil
}

// LoadSiteFromFile reads, validates, and returns a site.json from a local path.
// Package archive URLs that are relative are resolved against the file:// URL of path.
func LoadSiteFromFile(path string) (*WingSite, error) {
	fileURL, err := PathToFileURL(path)
	if err != nil {
		return nil, err
	}
	return Site(&WingSiteInfo{Url: fileURL})
}

func ReadRemoteInfo() ([](*WingSite), *url.URL, error) {
	distro, jsonUrl, err := Distro()
	if err != nil {
		return nil, jsonUrl, err
	}

	siteSlice := make([]*WingSite, len(distro.Sites))
	errs := make([]error, len(distro.Sites))

	var wg sync.WaitGroup
	for i := 0; i < len(distro.Sites); i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			siteInfo := distro.Sites[idx]
			site, err := Site(siteInfo)
			if err != nil {
				errs[idx] = err
				return
			}
			siteSlice[idx] = site
		}(i)
	}
	wg.Wait()

	for i, err := range errs {
		if err != nil {
			siteInfo := distro.Sites[i]
			siteUrl, urlErr := url.Parse(siteInfo.Url)
			if urlErr != nil {
				return nil, nil, urlErr
			}
			return nil, siteUrl, fmt.Errorf("could not open URL: %v", siteInfo.Url)
		}
	}
	return siteSlice, jsonUrl, nil
}

func ReadRemoteInfoWithAllowedSiteErrors() ([](*WingSite), *url.URL, error) {
	distro, jsonUrl, err := Distro()
	if err != nil {
		return nil, jsonUrl, err
	}

	siteSlice := make([]*WingSite, len(distro.Sites))

	for i := 0; i < len(distro.Sites); i++ {
		siteInfo := distro.Sites[i]
		site, err := Site(siteInfo)
		if err != nil {
			_, urlErr := url.Parse(siteInfo.Url)
			if urlErr != nil {
				return nil, nil, urlErr
			}
			site = &WingSite{}
		}
		siteSlice[i] = site
	}
	return siteSlice, jsonUrl, nil
}
