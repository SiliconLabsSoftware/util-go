// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_slconf_test

import (
	"errors"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/SiliconLabsSoftware/util-go/w_slconf"
)

func chainFixture(t *testing.T) (root, user string) {
	t.Helper()
	root = t.TempDir()
	writeConf(t, root, "global/global.slconf", `
[core]
sdk = "sdks/gecko"
extensions = ["ext/global-a", "ext/global-b"]
only-global = "g.txt"
`)
	user = writeConf(t, root, "proj/user.slconf", `
include = ["../global/global.slconf"]

[core]
mine = "local/file"

[prepend.core]
extensions = ["pre/local"]
`)
	return root, user
}

func TestChain_DataMatchesResolveFile(t *testing.T) {
	_, user := chainFixture(t)
	want, err := w_slconf.ResolveFile(user)
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := w_slconf.ResolveFileChain(user)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(cfg.Data, want) {
		t.Fatalf("Data mismatch:\n got %v\nwant %v", cfg.Data, want)
	}
	if len(cfg.Units) != 2 {
		t.Fatalf("units = %d, want 2", len(cfg.Units))
	}
	if filepath.Base(cfg.Units[0].Path) != "user.slconf" || filepath.Base(cfg.Units[1].Path) != "global.slconf" {
		t.Fatalf("unit order: %q, %q", cfg.Units[0].Path, cfg.Units[1].Path)
	}
}

func TestChain_PathsResolveAgainstDefiningFile(t *testing.T) {
	root, user := chainFixture(t)
	cfg, err := w_slconf.ResolveFileChain(user)
	if err != nil {
		t.Fatal(err)
	}
	opts := w_slconf.PathOptions{}

	// Defined only in global/: resolves against global/, not the leaf's dir.
	got, ok := cfg.LookupPath("core", "sdk", opts)
	if !ok || got != filepath.Join(root, "global", "sdks", "gecko") {
		t.Fatalf("sdk = %q, %v", got, ok)
	}
	got, ok = cfg.LookupPath("core", "mine", opts)
	if !ok || got != filepath.Join(root, "proj", "local", "file") {
		t.Fatalf("mine = %q, %v", got, ok)
	}

	// The prepend item comes from proj/, the list from global/.
	list, ok := cfg.LookupPaths("core", "extensions", opts)
	want := []string{
		filepath.Join(root, "proj", "pre", "local"),
		filepath.Join(root, "global", "ext", "global-a"),
		filepath.Join(root, "global", "ext", "global-b"),
	}
	if !ok || !reflect.DeepEqual(list, want) {
		t.Fatalf("extensions = %v, %v; want %v", list, ok, want)
	}

	if _, ok := cfg.LookupPath("core", "absent", opts); ok {
		t.Fatal("absent key found")
	}
	if _, ok := cfg.LookupPaths("core", "extensions", opts); !ok {
		t.Fatal("repeat lookup failed")
	}
}

func TestChain_LeafValueWinsOverIncluded(t *testing.T) {
	root := t.TempDir()
	writeConf(t, root, "global/global.slconf", "[core]\nsdk = \"from/global\"\n")
	user := writeConf(t, root, "proj/user.slconf", `
include = ["../global/global.slconf"]
[core]
sdk = "from/leaf"
`)
	cfg, err := w_slconf.ResolveFileChain(user)
	if err != nil {
		t.Fatal(err)
	}
	got, _ := cfg.LookupPath("core", "sdk", w_slconf.PathOptions{})
	if got != filepath.Join(root, "proj", "from", "leaf") {
		t.Fatalf("sdk = %q", got)
	}
	u, ok := cfg.DefiningUnit("core", "sdk")
	if !ok || filepath.Base(u.Path) != "user.slconf" {
		t.Fatalf("defining unit = %+v", u)
	}
}

func TestChain_AbsolutePathsAreOnlyCleaned(t *testing.T) {
	root := t.TempDir()
	abs := filepath.Join(root, "abs", "..", "elsewhere")
	user := writeConf(t, root, "user.slconf", "[core]\nsdk = '"+abs+"'\n")
	cfg, err := w_slconf.ResolveFileChain(user)
	if err != nil {
		t.Fatal(err)
	}
	got, _ := cfg.LookupPath("core", "sdk", w_slconf.PathOptions{})
	if got != filepath.Join(root, "elsewhere") {
		t.Fatalf("sdk = %q", got)
	}
}

func TestChain_ToSlash(t *testing.T) {
	root := t.TempDir()
	user := writeConf(t, root, "user.slconf", "[core]\nsdk = 'a\\b'\nlist = ['x\\y']\n")
	cfg, err := w_slconf.ResolveFileChain(user)
	if err != nil {
		t.Fatal(err)
	}
	opts := w_slconf.PathOptions{ToSlash: true}
	dir := filepath.ToSlash(root)
	got, _ := cfg.LookupPath("core", "sdk", opts)
	if got != dir+"/a/b" {
		t.Fatalf("sdk = %q, want %q", got, dir+"/a/b")
	}
	list, _ := cfg.LookupPaths("core", "list", opts)
	if len(list) != 1 || list[0] != dir+"/x/y" {
		t.Fatalf("list = %v", list)
	}
}

func TestChain_PrependWithoutBaseIsAbsent(t *testing.T) {
	root := t.TempDir()
	user := writeConf(t, root, "user.slconf", "[prepend.core]\nlist = [\"a\"]\n")
	cfg, err := w_slconf.ResolveFileChain(user)
	if err != nil {
		t.Fatal(err)
	}
	if paths, ok := cfg.LookupPaths("core", "list", w_slconf.PathOptions{}); ok {
		t.Fatalf("expected absent, got %v", paths)
	}
}

func TestChain_NonStringListIsNotAPath(t *testing.T) {
	root := t.TempDir()
	user := writeConf(t, root, "user.slconf", "[core]\nnums = [1, 2]\nn = 3\n")
	cfg, err := w_slconf.ResolveFileChain(user)
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"nums", "n"} {
		if p, ok := cfg.LookupPaths("core", k, w_slconf.PathOptions{}); ok {
			t.Fatalf("%s: got %v", k, p)
		}
	}
}

func TestChain_CircularInclude(t *testing.T) {
	root := t.TempDir()
	a := writeConf(t, root, "a.slconf", "include = [\"b.slconf\"]\n")
	writeConf(t, root, "b.slconf", "include = [\"a.slconf\"]\n")
	if _, err := w_slconf.ResolveFileChain(a); !errors.Is(err, w_slconf.ErrCircularInclude) {
		t.Fatalf("err = %v", err)
	}
}

func TestChain_ResolveDataChain(t *testing.T) {
	root, user := chainFixture(t)
	raw, _, err := w_slconf.ReadFile(user)
	if err != nil {
		t.Fatal(err)
	}
	// home may be the directory or the file itself.
	for _, home := range []string{filepath.Dir(user), user} {
		cfg, err := w_slconf.ResolveDataChain(raw, home)
		if err != nil {
			t.Fatal(err)
		}
		got, _ := cfg.LookupPath("core", "sdk", w_slconf.PathOptions{})
		if got != filepath.Join(root, "global", "sdks", "gecko") {
			t.Fatalf("home %s: sdk = %q", home, got)
		}
	}
	if _, err := w_slconf.ResolveDataChain(nil, root); !errors.Is(err, w_slconf.ErrBadInclude) {
		t.Fatalf("nil data err = %v", err)
	}
}
