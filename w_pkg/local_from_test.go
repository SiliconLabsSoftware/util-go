// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_pkg

import (
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"
)

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func mkTestDirs(t *testing.T, base string, rel ...string) {
	t.Helper()
	for _, r := range rel {
		if err := os.MkdirAll(filepath.Join(base, r), 0o755); err != nil {
			t.Fatal(err)
		}
	}
}

// dirSnapshot returns "relpath|size|mtime" lines for everything below root.
func dirSnapshot(t *testing.T, root string) []string {
	t.Helper()
	var out []string
	err := filepath.Walk(root, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		out = append(out, rel+"|"+info.ModTime().Format(time.RFC3339Nano)+"|"+strconv.FormatInt(info.Size(), 10))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestIsValidLocalManifest(t *testing.T) {
	dir := t.TempDir()
	cases := []struct {
		name    string
		content string
		want    bool
	}{
		{"valid", `{"packages":[{"id":"a","version":"1.0.0","installPath":"x"}]}`, true},
		{"empty packages array", `{"packages":[]}`, true},
		{"top-level empty array", `[]`, false},
		{"top-level array with objects", `[{"packages":[]}]`, false},
		{"null packages", `{"packages":null}`, false},
		{"missing packages", `{"distro":[]}`, false},
		{"top-level null", `null`, false},
		{"bad json", `{invalid`, false},
		{"empty file", ``, false},
		{"packages not an array", `{"packages":{}}`, false},
	}
	for i, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := filepath.Join(dir, string(rune('a'+i))+".json")
			writeTestFile(t, p, tc.content)
			if got := IsValidLocalManifest(p); got != tc.want {
				t.Fatalf("IsValidLocalManifest(%q) = %v, want %v", tc.content, got, tc.want)
			}
		})
	}

	t.Run("missing file", func(t *testing.T) {
		p := filepath.Join(dir, "nope", "local.json")
		if IsValidLocalManifest(p) {
			t.Fatal("expected false for missing file")
		}
		if _, err := os.Stat(filepath.Join(dir, "nope")); !os.IsNotExist(err) {
			t.Fatal("IsValidLocalManifest must not create anything")
		}
	})
	t.Run("directory", func(t *testing.T) {
		if IsValidLocalManifest(dir) {
			t.Fatal("expected false for a directory")
		}
	})
	t.Run("empty path", func(t *testing.T) {
		if IsValidLocalManifest("") {
			t.Fatal("expected false for empty path")
		}
	})
}

func TestReadLocalInfoFromReadOnly(t *testing.T) {
	dir := t.TempDir()
	mkTestDirs(t, dir, "exists")
	lj := filepath.Join(dir, "local.json")
	// Contains a missing path, a duplicate and a null entry: all would trigger a rewrite in ReadLocalInfo.
	content := `{"featureLevel":1,"packages":[
		{"id":"a","version":"1.0.0","installPath":"exists"},
		{"id":"a","version":"1.0.0","installPath":"exists"},
		{"id":"b","version":"1.0.0","installPath":"missing"},
		null
	]}`
	writeTestFile(t, lj, content)
	past := time.Now().Add(-48 * time.Hour)
	if err := os.Chtimes(lj, past, past); err != nil {
		t.Fatal(err)
	}
	before := dirSnapshot(t, dir)

	info, err := ReadLocalInfoFrom(lj)
	if err != nil {
		t.Fatal(err)
	}
	if len(info.Packages) != 1 {
		t.Fatalf("expected 1 package after filtering, got %d", len(info.Packages))
	}

	after := dirSnapshot(t, dir)
	if !reflect.DeepEqual(before, after) {
		t.Fatalf("directory changed:\nbefore=%v\nafter=%v", before, after)
	}
	data, _ := os.ReadFile(lj)
	if string(data) != content {
		t.Fatal("local.json content was modified")
	}
}

func TestReadLocalInfoFromMissingFile(t *testing.T) {
	dir := t.TempDir()
	lj := filepath.Join(dir, "sub", "local.json")
	info, err := ReadLocalInfoFrom(lj)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info == nil || len(info.Packages) != 0 {
		t.Fatalf("expected empty info, got %+v", info)
	}
	if info.MetaFile != lj {
		t.Fatalf("MetaFile = %q, want %q", info.MetaFile, lj)
	}
	if info.FeatureLevel != PackageLibraryFeatureLevel {
		t.Fatalf("FeatureLevel = %d", info.FeatureLevel)
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 0 {
		t.Fatalf("nothing should be created, found %v", entries)
	}
}

func TestReadLocalInfoFromPathResolution(t *testing.T) {
	root := t.TempDir()
	mDir := filepath.Join(root, "manifest")
	absDir := filepath.Join(root, "elsewhere", "abs-pkg")
	mkTestDirs(t, mDir, "rel-pkg", filepath.Join("nested", "pkg"), "dotted")
	mkTestDirs(t, root, filepath.Join("elsewhere", "abs-pkg"))
	lj := filepath.Join(mDir, "local.json")

	absJSON := strings.ReplaceAll(absDir, `\`, `\\`)
	writeTestFile(t, lj, `{"packages":[
		{"id":"rel","version":"1.0.0","installPath":"rel-pkg"},
		{"id":"slash","version":"1.0.0","installPath":"nested/pkg"},
		{"id":"dot","version":"1.0.0","installPath":"./dotted/"},
		{"id":"abs","version":"1.0.0","installPath":"`+absJSON+`"}
	]}`)

	info, err := ReadLocalInfoFrom(lj)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, p := range info.Packages {
		got[p.Id] = p.InstallPath
	}
	want := map[string]string{
		"rel":   filepath.Join(mDir, "rel-pkg"),
		"slash": filepath.Join(mDir, "nested", "pkg"),
		"dot":   filepath.Join(mDir, "dotted"),
		"abs":   absDir,
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	if info.MetaFile != lj {
		t.Fatalf("MetaFile = %q", info.MetaFile)
	}
}

func TestReadLocalInfoFromFiltersMissingAndDuplicates(t *testing.T) {
	dir := t.TempDir()
	mkTestDirs(t, dir, "p1", "p2")
	lj := filepath.Join(dir, "local.json")
	writeTestFile(t, lj, `{"packages":[
		{"id":"a","version":"1.0.0","installPath":"p1"},
		{"id":"a","version":"1.0.0","installPath":"./p1"},
		{"id":"a","version":"1.0.0","installPath":"p2"},
		{"id":"a","version":"2.0.0","installPath":"p1"},
		{"id":"gone","version":"1.0.0","installPath":"nope"},
		{"id":"noPath","version":"1.0.0"},
		null
	]}`)
	info, err := ReadLocalInfoFrom(lj)
	if err != nil {
		t.Fatal(err)
	}
	if len(info.Packages) != 3 {
		t.Fatalf("expected 3 packages, got %d: %+v", len(info.Packages), info.Packages)
	}
	for _, p := range info.Packages {
		if p == nil || p.Id != "a" {
			t.Fatalf("unexpected package %+v", p)
		}
	}
}

func TestReadLocalInfoFromErrors(t *testing.T) {
	dir := t.TempDir()

	t.Run("top-level array rejected", func(t *testing.T) {
		lj := filepath.Join(dir, "array.json")
		writeTestFile(t, lj, `[]`)
		info, err := ReadLocalInfoFrom(lj)
		if err == nil || info != nil {
			t.Fatalf("expected error, got info=%v err=%v", info, err)
		}
	})
	t.Run("top-level null rejected", func(t *testing.T) {
		lj := filepath.Join(dir, "null.json")
		writeTestFile(t, lj, `null`)
		if _, err := ReadLocalInfoFrom(lj); err == nil {
			t.Fatal("expected error")
		}
	})
	t.Run("bad json", func(t *testing.T) {
		lj := filepath.Join(dir, "bad.json")
		writeTestFile(t, lj, `{invalid`)
		if _, err := ReadLocalInfoFrom(lj); err == nil {
			t.Fatal("expected error")
		}
	})
	t.Run("feature level too high", func(t *testing.T) {
		lj := filepath.Join(dir, "fl.json")
		writeTestFile(t, lj, `{"featureLevel":99,"packages":[]}`)
		if _, err := ReadLocalInfoFrom(lj); err == nil {
			t.Fatal("expected feature level error")
		}
	})
	t.Run("feature level ok is normalized", func(t *testing.T) {
		lj := filepath.Join(dir, "fl-ok.json")
		writeTestFile(t, lj, `{"featureLevel":1,"packages":[]}`)
		info, err := ReadLocalInfoFrom(lj)
		if err != nil {
			t.Fatal(err)
		}
		if info.FeatureLevel != PackageLibraryFeatureLevel {
			t.Fatalf("FeatureLevel = %d", info.FeatureLevel)
		}
	})
}

func TestReadLocalInfoFromEmptyPathUsesLocalJsonFile(t *testing.T) {
	tempDir := t.TempDir()
	orig := downloadCacheDirectory
	SetDownloadCacheDirectory(tempDir)
	t.Cleanup(func() { SetDownloadCacheDirectory(orig) })

	mkTestDirs(t, tempDir, "pkg")
	writeTestFile(t, filepath.Join(tempDir, "local.json"),
		`{"packages":[{"id":"a","version":"1.0.0","installPath":"pkg"}]}`)

	info, err := ReadLocalInfoFrom("")
	if err != nil {
		t.Fatal(err)
	}
	if info.MetaFile != filepath.Join(tempDir, "local.json") {
		t.Fatalf("MetaFile = %q", info.MetaFile)
	}
	if len(info.Packages) != 1 || info.Packages[0].InstallPath != filepath.Join(tempDir, "pkg") {
		t.Fatalf("unexpected packages %+v", info.Packages)
	}

	p, err := FindLocalPackageFrom("", "a")
	if err != nil || p == nil || p.Id != "a" {
		t.Fatalf("FindLocalPackageFrom(\"\") = %+v, %v", p, err)
	}
}

func TestFindLocalPackageFrom(t *testing.T) {
	dir := t.TempDir()
	mkTestDirs(t, dir, "v1", "v2", "v3", "other", "arm", "arm-sdk", "z1", "z2")
	lj := filepath.Join(dir, "local.json")
	writeTestFile(t, lj, `{"packages":[
		{"id":"semver","version":"0.9.0","installPath":"v1"},
		{"id":"semver","version":"0.10.0","installPath":"v2"},
		{"id":"semver","version":"0.2.0","installPath":"v3"},
		{"id":"arm-gcc","version":"12.2.33","installPath":"arm"},
		{"id":"arm-gcc","version":"12.2.rel1","installPath":"arm-sdk"},
		{"id":"other","version":"9.9.9","installPath":"other"},
		{"id":"tagged","version":"1.0.0","installPath":"v1","tags":["a"]},
		{"id":"tagged","version":"2.0.0","installPath":"v2","tags":["a","b"]},
		{"id":"tagged","version":"3.0.0","installPath":"v3","tags":["b"]},
		{"id":"tie","version":"1.0.0","installPath":"z1","name":"first"},
		{"id":"tie","version":"1.0.0","installPath":"z2","name":"second"},
		{"id":"ghost","version":"5.0.0","installPath":"does-not-exist"},
		{"id":"ghost","version":"1.0.0","installPath":"v1"}
	]}`)

	t.Run("0.10.0 beats 0.9.0", func(t *testing.T) {
		p, err := FindLocalPackageFrom(lj, "semver")
		if err != nil || p == nil || p.Version != "0.10.0" {
			t.Fatalf("got %+v, %v", p, err)
		}
		if p.InstallPath != filepath.Join(dir, "v2") {
			t.Fatalf("InstallPath = %q", p.InstallPath)
		}
	})
	t.Run("non-semver versions", func(t *testing.T) {
		p, err := FindLocalPackageFrom(lj, "arm-gcc")
		if err != nil || p == nil {
			t.Fatalf("got %+v, %v", p, err)
		}
		// Extended SLT versions: a non-numeric segment (rel1) sorts above a numeric one (33).
		if p.Version != "12.2.rel1" {
			t.Fatalf("Version = %q, want 12.2.rel1", p.Version)
		}
	})
	t.Run("id filtering", func(t *testing.T) {
		p, err := FindLocalPackageFrom(lj, "other")
		if err != nil || p == nil || p.Id != "other" || p.Version != "9.9.9" {
			t.Fatalf("got %+v, %v", p, err)
		}
	})
	t.Run("not found", func(t *testing.T) {
		p, err := FindLocalPackageFrom(lj, "unknown")
		if err != nil || p != nil {
			t.Fatalf("expected nil,nil got %+v, %v", p, err)
		}
	})
	t.Run("no tags matches all", func(t *testing.T) {
		p, err := FindLocalPackageFrom(lj, "tagged")
		if err != nil || p == nil || p.Version != "3.0.0" {
			t.Fatalf("got %+v, %v", p, err)
		}
	})
	t.Run("single tag", func(t *testing.T) {
		p, err := FindLocalPackageFrom(lj, "tagged", "a")
		if err != nil || p == nil || p.Version != "2.0.0" {
			t.Fatalf("got %+v, %v", p, err)
		}
	})
	t.Run("all tags required (AND)", func(t *testing.T) {
		p, err := FindLocalPackageFrom(lj, "tagged", "a", "b")
		if err != nil || p == nil || p.Version != "2.0.0" {
			t.Fatalf("got %+v, %v", p, err)
		}
		p, err = FindLocalPackageFrom(lj, "tagged", "a", "c")
		if err != nil || p != nil {
			t.Fatalf("expected nil,nil for unmatched tag, got %+v, %v", p, err)
		}
	})
	t.Run("tie keeps first", func(t *testing.T) {
		p, err := FindLocalPackageFrom(lj, "tie")
		if err != nil || p == nil || p.Name != "first" {
			t.Fatalf("got %+v, %v", p, err)
		}
	})
	t.Run("missing install path excluded", func(t *testing.T) {
		p, err := FindLocalPackageFrom(lj, "ghost")
		if err != nil || p == nil || p.Version != "1.0.0" {
			t.Fatalf("got %+v, %v", p, err)
		}
	})
}

func TestFindLocalPackageFromErrorsAndMissingFile(t *testing.T) {
	dir := t.TempDir()

	p, err := FindLocalPackageFrom(filepath.Join(dir, "local.json"), "a")
	if err != nil || p != nil {
		t.Fatalf("missing file: expected nil,nil got %+v, %v", p, err)
	}

	lj := filepath.Join(dir, "array.json")
	writeTestFile(t, lj, `[]`)
	p, err = FindLocalPackageFrom(lj, "a")
	if err == nil || p != nil {
		t.Fatalf("top-level array: expected nil,err got %+v, %v", p, err)
	}

	bad := filepath.Join(dir, "bad.json")
	writeTestFile(t, bad, `{nope`)
	if p, err = FindLocalPackageFrom(bad, "a"); err == nil || p != nil {
		t.Fatalf("bad json: expected nil,err got %+v, %v", p, err)
	}
}
