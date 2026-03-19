/*
Copyright © 2023 Silicon Labs
*/
package w_pkg

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"silabs/wing/w_api"
	"silabs/wing/w_go"
	"silabs/wing/w_http"
	"sort"
	"sync"
)

func Distro() (*w_api.WingDistro, *url.URL, error) {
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
		body, err = w_http.RestGet(distroUrl)
		if err != nil {
			return nil, jsonUrl, err
		}
	}
	var distro w_api.WingDistro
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

func Site(siteInfo *w_api.WingSiteInfo) (*w_api.WingSite, error) {

	siteUrl, err := url.Parse(siteInfo.Url)
	if err != nil {
		return nil, err
	}

	body, err := w_http.RestGet(siteInfo.Url)
	if err != nil {
		return nil, err
	}

	var site w_api.WingSite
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

func ReadRemoteInfo() ([](*w_api.WingSite), *url.URL, error) {
	distro, jsonUrl, err := Distro()
	if err != nil {
		return nil, jsonUrl, err
	}

	siteSlice := make([]*w_api.WingSite, len(distro.Sites))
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

func ReadRemoteInfoWithAllowedSiteErrors() ([](*w_api.WingSite), *url.URL, error) {
	distro, jsonUrl, err := Distro()
	if err != nil {
		return nil, jsonUrl, err
	}

	siteSlice := make([]*w_api.WingSite, len(distro.Sites))

	for i := 0; i < len(distro.Sites); i++ {
		siteInfo := distro.Sites[i]
		site, err := Site(siteInfo)
		if err != nil {
			_, urlErr := url.Parse(siteInfo.Url)
			if urlErr != nil {
				return nil, nil, urlErr
			}
			site = &w_api.WingSite{}
		}
		siteSlice[i] = site
	}
	return siteSlice, jsonUrl, nil
}
