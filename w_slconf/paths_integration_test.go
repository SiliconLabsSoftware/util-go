// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_slconf_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/SiliconLabsSoftware/util-go/w_slconf"
)

func TestPaths_BackslashIncludeAndValues(t *testing.T) {
	root := t.TempDir()
	writeConf(t, root, "global/g.slconf", "[core]\nsdk = 'sdks\\gecko'\n")
	user := writeConf(t, root, "proj/user.slconf", `
include = ['..\global\g.slconf']
[core]
mine = 'a\..\b\c'
`)
	cfg, err := w_slconf.ResolveFileChain(user)
	if err != nil {
		t.Fatal(err)
	}
	got, _ := cfg.LookupPath("core", "sdk", w_slconf.PathOptions{})
	if got != filepath.Join(root, "global", "sdks", "gecko") {
		t.Fatalf("sdk = %q", got)
	}
	got, _ = cfg.LookupPath("core", "mine", w_slconf.PathOptions{})
	if got != filepath.Join(root, "proj", "b", "c") {
		t.Fatalf("mine = %q", got)
	}
}

func TestPaths_TildeExpansion(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	root := t.TempDir()
	user := writeConf(t, root, "user.slconf", `
[core]
a = "~/tpl"
b = '~\tpl2'
c = "~user/tpl"
`)
	cfg, err := w_slconf.ResolveFileChain(user)
	if err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]string{
		"a": filepath.Join(home, "tpl"),
		"b": filepath.Join(home, "tpl2"),
		"c": filepath.Join(root, "~user", "tpl"),
	} {
		if got, _ := cfg.LookupPath("core", key, w_slconf.PathOptions{}); got != want {
			t.Errorf("%s = %q, want %q", key, got, want)
		}
	}
}

// readFS serves selected paths from memory and records every read.
type readFS struct {
	w_slconf.OSFS
	files map[string]string
	reads []string
}

func (r *readFS) ReadFile(name string) ([]byte, error) {
	r.reads = append(r.reads, name)
	if body, ok := r.files[name]; ok {
		return []byte(body), nil
	}
	return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
}

func TestPaths_UNCIncludeIsReadAsGiven(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("see paths_windows_test.go")
	}
	rfs := &readFS{files: map[string]string{
		"/work/user.slconf":              "include = ['\\\\server\\share\\dir\\..\\g.slconf', '//server/share/h.slconf']\n[core]\nlocal = 'x'\n",
		"//server/share/g.slconf":        "include = ['sub\\i.slconf']\n[core]\nfrom-g = '..\\rel'\n",
		"//server/share/sub/i.slconf":    "[core]\nfrom-i = 'i.txt'\n",
		"//server/share/h.slconf":        "[core]\nfrom-h = '\\\\other\\share\\f'\n",
		"//server/share/../sub/i.slconf": "wrong",
	}}
	h := w_slconf.New(w_slconf.Options{FS: rfs})
	cfg, err := h.ResolveFileChain("/work/user.slconf")
	if err != nil {
		t.Fatalf("%v (reads: %v)", err, rfs.reads)
	}
	want := []string{"/work/user.slconf", "//server/share/g.slconf", "//server/share/sub/i.slconf", "//server/share/h.slconf"}
	if strings.Join(rfs.reads, "|") != strings.Join(want, "|") {
		t.Fatalf("reads = %v, want %v", rfs.reads, want)
	}
	opts := w_slconf.PathOptions{}
	// Relative to the UNC file's directory, never above the share.
	if got, _ := cfg.LookupPath("core", "from-g", opts); got != "//server/share/rel" {
		t.Fatalf("from-g = %q", got)
	}
	if got, _ := cfg.LookupPath("core", "from-i", opts); got != "//server/share/sub/i.txt" {
		t.Fatalf("from-i = %q", got)
	}
	// A UNC value is absolute and independent of the file's directory.
	if got, _ := cfg.LookupPath("core", "from-h", opts); got != "//other/share/f" {
		t.Fatalf("from-h = %q", got)
	}
	if got, _ := cfg.LookupPath("core", "local", opts); got != "/work/x" {
		t.Fatalf("local = %q", got)
	}
}

func TestPaths_UNCPrependValueIgnoresFileDirectory(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("see paths_windows_test.go")
	}
	root := t.TempDir()
	user := writeConf(t, root, "user.slconf", `
[core]
list = ['a\b']

[prepend.core]
list = ['\\server\share\tools']
`)
	cfg, err := w_slconf.ResolveFileChain(user)
	if err != nil {
		t.Fatal(err)
	}
	got, ok := cfg.LookupPaths("core", "list", w_slconf.PathOptions{})
	want := []string{"//server/share/tools", filepath.Join(root, "a", "b")}
	if !ok || strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("got %v, want %v", got, want)
	}
	got, _ = cfg.LookupPaths("core", "list", w_slconf.PathOptions{ToSlash: true})
	if got[0] != "//server/share/tools" {
		t.Fatalf("ToSlash: %v", got)
	}
}

func TestPaths_UNCRoundTripsThroughTheWriter(t *testing.T) {
	d := w_slconf.Data{"core": w_slconf.Data{
		"unc":  `\\server\share\dir`,
		"list": []any{`\\server\share\a`, `\\?\C:\verbatim`},
	}}
	text, err := w_slconf.Marshal(d, nil, w_slconf.WriteOptions{})
	if err != nil {
		t.Fatal(err)
	}
	back, _, err := w_slconf.Parse("t", text)
	if err != nil {
		t.Fatalf("%v\n%s", err, text)
	}
	if got, _ := back.LookupString("core", "unc"); got != `\\server\share\dir` {
		t.Fatalf("unc = %q\n%s", got, text)
	}
	assertStrings(t, lookupList(t, back, "core", "list"), []string{`\\server\share\a`, `\\?\C:\verbatim`})
}

func TestEnsureInclude_UNCEntriesStayDistinct(t *testing.T) {
	dir := t.TempDir()
	path := writeConf(t, dir, "a.slconf", `include = ['\\server\a']`+"\n")
	for _, entry := range []string{`\server\a`, `\\other\a`} {
		changed, err := w_slconf.EnsureInclude(path, entry, "")
		if err != nil || !changed {
			t.Fatalf("%q: changed=%v err=%v", entry, changed, err)
		}
	}
	// The same UNC path in another spelling is a duplicate.
	changed, err := w_slconf.EnsureInclude(path, "//server/a/", "")
	if err != nil || changed {
		t.Fatalf("duplicate spelling: changed=%v err=%v", changed, err)
	}
	d, _, err := w_slconf.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	assertStrings(t, lookupList(t, w_slconf.Data{"x": d}, "x", "include"), []string{`\\server\a`, `\server\a`, `\\other\a`})
}

func TestEnsureInclude_BackslashDuplicateMatchesResolution(t *testing.T) {
	root := t.TempDir()
	writeConf(t, root, "global/g.slconf", "[core]\nk = 'v'\n")
	user := writeConf(t, root, "proj/user.slconf", "include = ['../global/g.slconf']\n")
	// The entry is a duplicate because resolution reads both spellings as one file.
	changed, err := w_slconf.EnsureInclude(user, `..\global\g.slconf`, "")
	if err != nil || changed {
		t.Fatalf("changed=%v err=%v", changed, err)
	}
	if _, err := os.Stat(filepath.Join(root, "global", "g.slconf")); err != nil {
		t.Fatal(err)
	}
	data, err := w_slconf.ResolveFile(user)
	if err != nil {
		t.Fatal(err)
	}
	if s, _ := data.LookupString("core", "k"); s != "v" {
		t.Fatalf("k = %q", s)
	}
}
