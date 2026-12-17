// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_pkg

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	validEmptyManifest = `{"featureLevel":3,"packages":[]}`
	sltArrayManifest   = `[]`
)

// mustMkdir creates dir (and parents) and returns it.
func mustMkdir(t *testing.T, dir string) string {
	t.Helper()
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	return dir
}

// mustWrite writes content to path, creating parent directories.
func mustWrite(t *testing.T, path, content string) {
	t.Helper()
	mustMkdir(t, filepath.Dir(path))
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}

// setTestHome redirects the user home directory to a fresh temp dir.
func setTestHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	return home
}

func writeToolsJsonFile(t *testing.T, path string, tools ToolsPackagesMap) {
	t.Helper()
	data, err := json.Marshal(tools)
	if err != nil {
		t.Fatal(err)
	}
	mustWrite(t, path, string(data))
}

func TestToolsJsonExists(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "tools.json")
	mustWrite(t, file, "{}")

	if !ToolsJsonExists(file) {
		t.Error("expected existing file to be reported")
	}
	if ToolsJsonExists(filepath.Join(dir, "missing.json")) {
		t.Error("missing file must not exist")
	}
	if ToolsJsonExists(dir) {
		t.Error("a directory is not a tools.json file")
	}
	if ToolsJsonExists("") {
		t.Error("empty path must not exist")
	}
}

func TestDefaultToolsJsonExists(t *testing.T) {
	home := setTestHome(t)
	if DefaultToolsJsonExists() {
		t.Fatal("tools.json must not exist in an empty home")
	}
	mustWrite(t, filepath.Join(home, ".silabs", "tools.json"), "{}")
	if !DefaultToolsJsonExists() {
		t.Fatal("tools.json should be detected")
	}
}

func TestLocateToolsPackage(t *testing.T) {
	root := t.TempDir()
	v1 := mustMkdir(t, filepath.Join(root, "tool-1.0.0"))
	v2 := mustMkdir(t, filepath.Join(root, "tool-2.0.0"))
	v10 := mustMkdir(t, filepath.Join(root, "tool-10.0.0"))
	missing := filepath.Join(root, "tool-99.0.0-missing")

	tools := ToolsPackagesMap{
		"tool": {
			{Version: "2.0.0", Path: v2},
			{Version: "99.0.0", Path: missing}, // highest but absent on disk
			{Version: "10.0.0", Path: v10},
			{Version: "50.0.0", Path: ""}, // highest but no path
			{Version: "1.0.0", Path: v1},
		},
	}
	got, err := LocateToolsPackage(tools, "tool")
	if err != nil {
		t.Fatal(err)
	}
	if got.Version != "10.0.0" || got.Path != v10 {
		t.Fatalf("got %+v", got)
	}
}

func TestLocateToolsPackageNonSemver(t *testing.T) {
	root := t.TempDir()
	a := mustMkdir(t, filepath.Join(root, "a"))
	b := mustMkdir(t, filepath.Join(root, "b"))
	c := mustMkdir(t, filepath.Join(root, "c"))
	tools := ToolsPackagesMap{
		"gcc": {
			{Version: "12.2.33", Path: a},
			{Version: "12.2.rel1", Path: b},
			{Version: "12.1.0", Path: c},
		},
	}
	got, err := LocateToolsPackage(tools, "gcc")
	if err != nil {
		t.Fatal(err)
	}
	if got.Version != "12.2.rel1" || got.Path != b {
		t.Fatalf("got %+v", got)
	}
}

func TestLocateToolsPackageTieKeepsFirst(t *testing.T) {
	root := t.TempDir()
	first := mustMkdir(t, filepath.Join(root, "first"))
	second := mustMkdir(t, filepath.Join(root, "second"))
	tools := ToolsPackagesMap{
		"tool": {
			{Version: "1.0.0", Path: first},
			{Version: "1.0.0", Path: second},
		},
	}
	got, err := LocateToolsPackage(tools, "tool")
	if err != nil {
		t.Fatal(err)
	}
	if got.Path != first {
		t.Fatalf("expected first entry on tie, got %+v", got)
	}
}

func TestLocateToolsPackageErrors(t *testing.T) {
	root := t.TempDir()
	tools := ToolsPackagesMap{
		"nopath":  {{Version: "1.0.0"}},
		"missing": {{Version: "1.0.0", Path: filepath.Join(root, "does-not-exist")}},
		"empty":   {},
	}
	if _, err := LocateToolsPackage(tools, ""); err == nil {
		t.Error("expected error for empty id")
	}
	if _, err := LocateToolsPackage(tools, "unknown"); err == nil {
		t.Error("expected error for unknown id")
	}
	if _, err := LocateToolsPackage(tools, "empty"); err == nil {
		t.Error("expected error for id with no entries")
	}
	if _, err := LocateToolsPackage(tools, "nopath"); err == nil {
		t.Error("expected error for entry without path")
	}
	if _, err := LocateToolsPackage(tools, "missing"); err == nil {
		t.Error("expected error when no path exists on disk")
	}
	if _, err := LocateToolsPackage(nil, "x"); err == nil {
		t.Error("expected error for nil map")
	}
}

func TestLocateToolsPackageReturnsCopy(t *testing.T) {
	dir := mustMkdir(t, filepath.Join(t.TempDir(), "tool"))
	tools := ToolsPackagesMap{"tool": {{Version: "1.0.0", Path: dir, Type: "x"}}}

	got, err := LocateToolsPackage(tools, "tool")
	if err != nil {
		t.Fatal(err)
	}
	got.Version = "changed"
	got.Path = "changed"
	if tools["tool"][0].Version != "1.0.0" || tools["tool"][0].Path != dir {
		t.Fatalf("original mutated: %+v", tools["tool"][0])
	}
}

func TestLocateToolsPackagePathDelegates(t *testing.T) {
	root := t.TempDir()
	old := mustMkdir(t, filepath.Join(root, "old"))
	newer := mustMkdir(t, filepath.Join(root, "new"))
	tools := ToolsPackagesMap{"tool": {
		{Version: "1.0.0", Path: old},
		{Version: "2.0.0", Path: newer},
	}}
	got, err := LocateToolsPackagePath(tools, "tool")
	if err != nil {
		t.Fatal(err)
	}
	if got != newer {
		t.Fatalf("got %q want %q", got, newer)
	}
}

// installLayout creates <root>/<name>/ as a package dir under root and returns
// the package dir. Does not touch local.json.
func installLayout(t *testing.T, root, name string) string {
	t.Helper()
	return mustMkdir(t, filepath.Join(root, name))
}

func TestResolveInstallDirFromTools(t *testing.T) {
	root := t.TempDir()
	mustWrite(t, filepath.Join(root, "local.json"), validEmptyManifest)
	sdm := installLayout(t, root, "sdm-linux-x64")

	tools := ToolsPackagesMap{"sdm": {{Version: "1.0.0", Path: sdm}}}
	got, err := ResolveInstallDirFromTools(tools)
	if err != nil {
		t.Fatal(err)
	}
	if got != root {
		t.Fatalf("got %q want %q", got, root)
	}
}

func TestResolveInstallDirFromToolsTrailingSlash(t *testing.T) {
	root := t.TempDir()
	mustWrite(t, filepath.Join(root, "local.json"), validEmptyManifest)
	sdm := installLayout(t, root, "sdm-linux-x64")

	sep := string(filepath.Separator)
	for _, p := range []string{sdm + sep, sdm + sep + sep, filepath.ToSlash(sdm) + "/"} {
		tools := ToolsPackagesMap{"sdm": {{Version: "1.0.0", Path: p}}}
		got, err := ResolveInstallDirFromTools(tools)
		if err != nil {
			t.Fatalf("path %q: %v", p, err)
		}
		if got != root {
			t.Fatalf("path %q: got %q want %q", p, got, root)
		}
	}
}

func TestResolveInstallDirFromToolsSlashNormalization(t *testing.T) {
	// Forward slashes (as written in tools.json on every platform) and
	// redundant elements must normalize to the native, cleaned directory.
	root := t.TempDir()
	mustWrite(t, filepath.Join(root, "local.json"), validEmptyManifest)
	sdm := installLayout(t, root, "sdm-linux-x64")

	p := filepath.ToSlash(sdm) + "/./"
	tools := ToolsPackagesMap{"sdm": {{Version: "1.0.0", Path: p}}}
	got, err := ResolveInstallDirFromTools(tools)
	if err != nil {
		t.Fatal(err)
	}
	if got != root {
		t.Fatalf("got %q want %q", got, root)
	}
}

func TestResolveInstallDirFromToolsHighestVersionWins(t *testing.T) {
	rootOld := t.TempDir()
	rootNew := t.TempDir()
	mustWrite(t, filepath.Join(rootOld, "local.json"), validEmptyManifest)
	mustWrite(t, filepath.Join(rootNew, "local.json"), validEmptyManifest)
	oldDir := installLayout(t, rootOld, "sdm")
	midDir := installLayout(t, rootOld, "sdm-mid")
	newDir := installLayout(t, rootNew, "sdm")

	tools := ToolsPackagesMap{"sdm": {
		{Version: "1.2.0", Path: midDir},
		{Version: "1.10.0", Path: newDir},
		{Version: "1.1.0", Path: oldDir},
	}}
	got, err := ResolveInstallDirFromTools(tools)
	if err != nil {
		t.Fatal(err)
	}
	if got != rootNew {
		t.Fatalf("got %q want %q", got, rootNew)
	}
}

func TestResolveInstallDirFromToolsSkipsInvalidAndMissing(t *testing.T) {
	rootBad := t.TempDir()  // local.json is SLT's "[]"
	rootGood := t.TempDir() // valid manifest
	mustWrite(t, filepath.Join(rootBad, "local.json"), sltArrayManifest)
	mustWrite(t, filepath.Join(rootGood, "local.json"), validEmptyManifest)
	bad := installLayout(t, rootBad, "sdm")
	good := installLayout(t, rootGood, "sdm")
	gone := filepath.Join(t.TempDir(), "gone", "sdm")

	tools := ToolsPackagesMap{"sdm": {
		{Version: "9.0.0", Path: gone}, // highest, not on disk
		{Version: "5.0.0", Path: bad},  // existing, but SLT array manifest
		{Version: "1.0.0", Path: good},
	}}
	got, err := ResolveInstallDirFromTools(tools)
	if err != nil {
		t.Fatal(err)
	}
	if got != rootGood {
		t.Fatalf("got %q want %q", got, rootGood)
	}
}

func TestResolveInstallDirFromToolsRejectsSLTArrayManifest(t *testing.T) {
	root := t.TempDir()
	mustWrite(t, filepath.Join(root, "local.json"), sltArrayManifest)
	dir := installLayout(t, root, "sdm")

	tools := ToolsPackagesMap{"sdm": {{Version: "1.0.0", Path: dir}}}
	if got, err := ResolveInstallDirFromTools(tools); err == nil {
		t.Fatalf("expected error, got %q", got)
	}
}

func TestResolveInstallDirFromToolsNoLocalJson(t *testing.T) {
	root := t.TempDir()
	dir := installLayout(t, root, "sdm")
	tools := ToolsPackagesMap{"sdm": {{Version: "1.0.0", Path: dir}}}
	if got, err := ResolveInstallDirFromTools(tools); err == nil {
		t.Fatalf("expected error, got %q", got)
	}
}

func TestResolveInstallDirFromToolsEmpty(t *testing.T) {
	if _, err := ResolveInstallDirFromTools(nil); err == nil {
		t.Fatal("expected error for nil tools")
	}
	if _, err := ResolveInstallDirFromTools(ToolsPackagesMap{}); err == nil {
		t.Fatal("expected error for empty tools")
	}
	if _, err := ResolveInstallDirFromTools(ToolsPackagesMap{"sdm": {{Version: "1"}}}); err == nil {
		t.Fatal("expected error for entries without path")
	}
}

func TestResolveInstallDirFromToolsPreferredOrder(t *testing.T) {
	rootService := t.TempDir()
	rootCommander := t.TempDir()
	rootOther := t.TempDir()
	for _, r := range []string{rootService, rootCommander, rootOther} {
		mustWrite(t, filepath.Join(r, "local.json"), validEmptyManifest)
	}
	service := installLayout(t, rootService, "sdm-service")
	commander := installLayout(t, rootCommander, "commander")
	other := installLayout(t, rootOther, "other")

	tools := ToolsPackagesMap{
		"other":       {{Version: "99.0.0", Path: other}},
		"commander":   {{Version: "50.0.0", Path: commander}},
		"sdm-service": {{Version: "0.0.1", Path: service}},
	}
	// Preferred order wins over versions across different ids.
	got, err := ResolveInstallDirFromTools(tools)
	if err != nil {
		t.Fatal(err)
	}
	if got != rootService {
		t.Fatalf("default: got %q want %q", got, rootService)
	}

	// Explicit ids are probed in the given order.
	got, err = ResolveInstallDirFromTools(tools, "commander", "sdm-service")
	if err != nil {
		t.Fatal(err)
	}
	if got != rootCommander {
		t.Fatalf("explicit: got %q want %q", got, rootCommander)
	}

	// commander without a valid manifest falls through to the next id.
	mustWrite(t, filepath.Join(rootCommander, "local.json"), sltArrayManifest)
	got, err = ResolveInstallDirFromTools(tools, "commander", "sdm-service")
	if err != nil {
		t.Fatal(err)
	}
	if got != rootService {
		t.Fatalf("fallthrough: got %q want %q", got, rootService)
	}
}

func TestResolveInstallDirFromToolsExplicitIdsNoSweep(t *testing.T) {
	root := t.TempDir()
	mustWrite(t, filepath.Join(root, "local.json"), validEmptyManifest)
	other := installLayout(t, root, "other")

	tools := ToolsPackagesMap{"other": {{Version: "1.0.0", Path: other}}}

	// Default: generic sweep finds the non-system entry.
	got, err := ResolveInstallDirFromTools(tools)
	if err != nil {
		t.Fatal(err)
	}
	if got != root {
		t.Fatalf("sweep: got %q want %q", got, root)
	}
	// Explicit ids: no sweep fallback.
	if got, err := ResolveInstallDirFromTools(tools, "sdm"); err == nil {
		t.Fatalf("expected error for explicit id without entries, got %q", got)
	}
	// Explicit id naming the entry works.
	if got, err := ResolveInstallDirFromTools(tools, "other"); err != nil || got != root {
		t.Fatalf("explicit other: got %q, %v", got, err)
	}
}

func TestResolveInstallDirFromToolsSweepIgnoresSystemAndForeign(t *testing.T) {
	// "system" rows (e.g. slt-cli binary in a dir that happens to hold a valid
	// manifest) must be ignored by the generic sweep; foreign rows whose parent
	// has no valid manifest (conan, etc.) are simply rejected.
	rootSys := t.TempDir()
	rootConan := t.TempDir()
	rootGood := t.TempDir()
	mustWrite(t, filepath.Join(rootSys, "local.json"), validEmptyManifest)
	mustWrite(t, filepath.Join(rootConan, "local.json"), sltArrayManifest)
	mustWrite(t, filepath.Join(rootGood, "local.json"), validEmptyManifest)
	sys := installLayout(t, rootSys, "slt")
	conan := installLayout(t, rootConan, "conan")
	good := installLayout(t, rootGood, "zzz")

	tools := ToolsPackagesMap{
		"aaa-system": {{Version: "9.0.0", Path: sys, Type: "system"}},
		"conan":      {{Version: "2.0.0", Path: conan, Type: "conan"}},
		"zzz":        {{Version: "1.0.0", Path: good}},
	}
	got, err := ResolveInstallDirFromTools(tools)
	if err != nil {
		t.Fatal(err)
	}
	if got != rootGood {
		t.Fatalf("got %q want %q", got, rootGood)
	}

	// Without the good row, nothing qualifies.
	delete(tools, "zzz")
	if got, err := ResolveInstallDirFromTools(tools); err == nil {
		t.Fatalf("expected error, got %q", got)
	}
}

func TestResolveInstallDirFromToolsSweepSortedIds(t *testing.T) {
	rootA := t.TempDir()
	rootB := t.TempDir()
	mustWrite(t, filepath.Join(rootA, "local.json"), validEmptyManifest)
	mustWrite(t, filepath.Join(rootB, "local.json"), validEmptyManifest)
	a := installLayout(t, rootA, "a")
	b := installLayout(t, rootB, "b")

	tools := ToolsPackagesMap{
		"bbb": {{Version: "9.0.0", Path: b}},
		"aaa": {{Version: "1.0.0", Path: a}},
	}
	for i := 0; i < 20; i++ { // map iteration is random; result must be stable
		got, err := ResolveInstallDirFromTools(tools)
		if err != nil {
			t.Fatal(err)
		}
		if got != rootA {
			t.Fatalf("got %q want %q", got, rootA)
		}
	}
}

func TestResolveInstallDirFromToolsExplicitIdIgnoresType(t *testing.T) {
	root := t.TempDir()
	mustWrite(t, filepath.Join(root, "local.json"), validEmptyManifest)
	dir := installLayout(t, root, "x")
	tools := ToolsPackagesMap{"custom": {{Version: "1.0.0", Path: dir, Type: "system"}}}

	got, err := ResolveInstallDirFromTools(tools, "custom")
	if err != nil {
		t.Fatal(err)
	}
	if got != root {
		t.Fatalf("got %q want %q", got, root)
	}
}

// writeLegacyArchive creates ~/.silabs/slt/installs/archive/local.json under home.
func writeLegacyArchive(t *testing.T, home, content string) string {
	t.Helper()
	dir := filepath.Join(home, silabsRootDirectory, silabsRelativeInstallDirectory)
	mustWrite(t, filepath.Join(dir, "local.json"), content)
	return dir
}

func TestResolveActiveInstallDirToolsJsonAuthoritative(t *testing.T) {
	home := setTestHome(t)
	legacy := writeLegacyArchive(t, home, validEmptyManifest)

	root := t.TempDir()
	mustWrite(t, filepath.Join(root, "local.json"), validEmptyManifest)
	sdm := installLayout(t, root, "sdm-linux-x64")
	writeToolsJsonFile(t, DefaultToolsJsonFile(), ToolsPackagesMap{
		"sdm": {{Version: "1.0.0", Path: sdm + string(filepath.Separator)}},
	})

	got, err := ResolveActiveInstallDir()
	if err != nil {
		t.Fatal(err)
	}
	if got != root {
		t.Fatalf("got %q want %q (legacy %q)", got, root, legacy)
	}
}

func TestResolveActiveInstallDirNoLegacyFallbackWhenToolsJsonPresent(t *testing.T) {
	home := setTestHome(t)
	writeLegacyArchive(t, home, validEmptyManifest) // valid, but must be ignored

	// tools.json exists but yields no usable entry.
	writeToolsJsonFile(t, DefaultToolsJsonFile(), ToolsPackagesMap{
		"sdm": {{Version: "1.0.0", Path: filepath.Join(t.TempDir(), "gone")}},
	})
	if got, err := ResolveActiveInstallDir(); err == nil {
		t.Fatalf("expected error without legacy fallback, got %q", got)
	}

	// Empty tools.json object: still authoritative.
	writeToolsJsonFile(t, DefaultToolsJsonFile(), ToolsPackagesMap{})
	if got, err := ResolveActiveInstallDir(); err == nil {
		t.Fatalf("expected error for empty tools.json, got %q", got)
	}
}

func TestResolveActiveInstallDirCorruptToolsJson(t *testing.T) {
	home := setTestHome(t)
	writeLegacyArchive(t, home, validEmptyManifest)
	mustWrite(t, DefaultToolsJsonFile(), "{not-json")
	if got, err := ResolveActiveInstallDir(); err == nil {
		t.Fatalf("expected parse error, got %q", got)
	}
}

func TestResolveActiveInstallDirProbeIds(t *testing.T) {
	setTestHome(t)
	rootA := t.TempDir()
	rootB := t.TempDir()
	mustWrite(t, filepath.Join(rootA, "local.json"), validEmptyManifest)
	mustWrite(t, filepath.Join(rootB, "local.json"), validEmptyManifest)
	a := installLayout(t, rootA, "a")
	b := installLayout(t, rootB, "b")
	writeToolsJsonFile(t, DefaultToolsJsonFile(), ToolsPackagesMap{
		"sdm":       {{Version: "1.0.0", Path: a}},
		"commander": {{Version: "1.0.0", Path: b}},
	})

	got, err := ResolveActiveInstallDir("commander")
	if err != nil {
		t.Fatal(err)
	}
	if got != rootB {
		t.Fatalf("got %q want %q", got, rootB)
	}
}

func TestResolveActiveInstallDirLegacyFallback(t *testing.T) {
	home := setTestHome(t)
	legacy := writeLegacyArchive(t, home, validEmptyManifest)
	if DefaultToolsJsonExists() {
		t.Fatal("tools.json must be absent for this test")
	}
	got, err := ResolveActiveInstallDir()
	if err != nil {
		t.Fatal(err)
	}
	if got != legacy {
		t.Fatalf("got %q want %q", got, legacy)
	}
}

func TestResolveActiveInstallDirLegacyInvalid(t *testing.T) {
	home := setTestHome(t)
	// Missing local.json altogether.
	if got, err := ResolveActiveInstallDir(); err == nil {
		t.Fatalf("expected error for missing legacy manifest, got %q", got)
	}
	// SLT array manifest.
	writeLegacyArchive(t, home, sltArrayManifest)
	if got, err := ResolveActiveInstallDir(); err == nil {
		t.Fatalf("expected error for [] legacy manifest, got %q", got)
	}
}

func TestResolveActiveInstallDirDoesNotCreateFiles(t *testing.T) {
	home := setTestHome(t)
	_, _ = ResolveActiveInstallDir()
	if _, err := os.Stat(filepath.Join(home, silabsRootDirectory)); !os.IsNotExist(err) {
		t.Fatalf("resolution must be read-only, stat err = %v", err)
	}
}

func TestFindActivePackageFromToolsJson(t *testing.T) {
	setTestHome(t)
	root := t.TempDir()
	sdm := installLayout(t, root, "sdm-linux-x64")
	inst1 := mustMkdir(t, filepath.Join(root, "installs", "foo-1"))
	inst2 := mustMkdir(t, filepath.Join(root, "installs", "foo-2"))
	manifest := map[string]any{
		"featureLevel": 3,
		"packages": []map[string]any{
			{"id": "foo", "version": "1.0.0", "installPath": inst1, "tags": []string{"a"}},
			{"id": "foo", "version": "12.2.rel1", "installPath": inst2, "tags": []string{"a", "b"}},
		},
	}
	data, err := json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}
	mustWrite(t, filepath.Join(root, "local.json"), string(data))
	writeToolsJsonFile(t, DefaultToolsJsonFile(), ToolsPackagesMap{
		"sdm": {{Version: "1.0.0", Path: sdm}},
	})

	pkg, err := FindActivePackage("foo")
	if err != nil {
		t.Fatal(err)
	}
	if pkg == nil || pkg.Version != "12.2.rel1" {
		t.Fatalf("got %+v", pkg)
	}

	pkg, err = FindActivePackage("foo", "a")
	if err != nil || pkg == nil || pkg.Version != "12.2.rel1" {
		t.Fatalf("tag a: %+v, %v", pkg, err)
	}

	pkg, err = FindActivePackage("foo", "a", "zzz")
	if err != nil || pkg != nil {
		t.Fatalf("expected (nil,nil) for unmatched tags, got %+v, %v", pkg, err)
	}

	pkg, err = FindActivePackage("unknown")
	if err != nil || pkg != nil {
		t.Fatalf("expected (nil,nil) for unknown id, got %+v, %v", pkg, err)
	}
}

func TestFindActivePackageLegacy(t *testing.T) {
	home := setTestHome(t)
	legacy := writeLegacyArchive(t, home, validEmptyManifest)
	inst := mustMkdir(t, filepath.Join(legacy, "bar"))
	manifest, err := json.Marshal(map[string]any{
		"featureLevel": 3,
		"packages":     []map[string]any{{"id": "bar", "version": "2.0.0", "installPath": inst}},
	})
	if err != nil {
		t.Fatal(err)
	}
	mustWrite(t, filepath.Join(legacy, "local.json"), string(manifest))

	pkg, err := FindActivePackage("bar")
	if err != nil {
		t.Fatal(err)
	}
	if pkg == nil || pkg.Id != "bar" || pkg.Version != "2.0.0" {
		t.Fatalf("got %+v", pkg)
	}
}

func TestFindActivePackageResolutionError(t *testing.T) {
	setTestHome(t) // no tools.json, no legacy archive
	pkg, err := FindActivePackage("foo")
	if err == nil || pkg != nil {
		t.Fatalf("expected (nil, err), got %+v, %v", pkg, err)
	}
	if !strings.Contains(err.Error(), "local.json") {
		t.Fatalf("unexpected error: %v", err)
	}
}
