/*
Copyright © 2023 Silicon Labs
Author: timotej.ecimovic@silabs.com
*/

package w_pkg

import (
	"net/url"
	"path/filepath"
	"testing"
)

func TestBasicFunctionality(t *testing.T) {
	li, _ := ReadLocalInfo()
	if li == nil {
		t.Errorf("Local info should not be nil.")
	}
}

// Commented out because it requires a remote server to be available.
func _TestRemoteServer(t *testing.T) {
	site, url, err := ReadRemoteInfo()
	if site == nil {
		t.Errorf("Remote info should not be nil.")
	}
	if url == nil {
		t.Errorf("Remote info should not be nil.")
	}
	if err != nil {
		t.Error(err)
	}
}

// Commented out because it requires a remote server to be available.
func _TestLocalDistroFile(t *testing.T) {
	absPath, err := filepath.Abs("testdata/distro.json")
	if err != nil {
		t.Errorf("Error getting absolute path: %v", err)
	}
	fileURL := &url.URL{
		Scheme: "file",
		Path:   filepath.ToSlash(absPath),
	}
	SetRootDistroUrl(fileURL.String())
	site, url, err := ReadRemoteInfo()
	if url == nil || site == nil {
		t.Errorf("Remote info should not be nil: %v", fileURL.String())
	}
	if err != nil {
		t.Error(err)
	}
}
