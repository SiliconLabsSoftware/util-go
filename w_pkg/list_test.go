// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_pkg

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadSiteFromFile(t *testing.T) {
	dir := t.TempDir()
	sitePath := filepath.Join(dir, "site.json")
	content := `{
  "id": "test-site",
  "description": "Test site",
  "featureLevel": 0,
  "packages": [
    {
      "id": "pkg-a",
      "name": "Package A",
      "os": "linux",
      "arch": "amd64",
      "version": "1.0.0",
      "build": "abc",
      "url": "pkg-a.tar.gz",
      "hash": "sha256-deadbeef"
    }
  ]
}
`
	if err := os.WriteFile(sitePath, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	site, err := LoadSiteFromFile(sitePath)
	if err != nil {
		t.Fatal(err)
	}
	if site.Id != "test-site" {
		t.Fatalf("Id = %q", site.Id)
	}
	if len(site.Packages) != 1 {
		t.Fatalf("len(Packages) = %d", len(site.Packages))
	}
	pkg := site.Packages[0]
	if pkg.Id != "pkg-a" {
		t.Fatalf("package id = %q", pkg.Id)
	}
	if !strings.HasPrefix(pkg.Url, "file://") {
		t.Fatalf("expected absolutized file:// package url, got %q", pkg.Url)
	}
	if !strings.HasSuffix(pkg.Url, "/pkg-a.tar.gz") {
		t.Fatalf("unexpected package url suffix: %q", pkg.Url)
	}
	if !strings.HasPrefix(site.Url, "file://") {
		t.Fatalf("expected file:// site url, got %q", site.Url)
	}
}

func TestLoadSiteFromFileMissing(t *testing.T) {
	_, err := LoadSiteFromFile(filepath.Join(t.TempDir(), "missing-site.json"))
	if err == nil {
		t.Fatal("expected error for missing site.json")
	}
}

func TestPathToFileURL(t *testing.T) {
	got, err := PathToFileURL("/tmp/example/site.json")
	if err != nil {
		t.Fatal(err)
	}
	if got != "file:///tmp/example/site.json" {
		t.Fatalf("got %q", got)
	}
}
