// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_slconf_test

import (
	"errors"
	"io/fs"
	"path/filepath"
	"testing"

	"github.com/SiliconLabsSoftware/util-go/w_slconf"
)

func TestResolve_BasicSunnyDay(t *testing.T) {
	dir := t.TempDir()
	writeConf(t, dir, "first_parent.slconf", "[core]\nmyopt = [\"bar\"]\nother-opt = \"fi\"\n")
	writeConf(t, dir, "second_parent.slconf", "[core]\nmyopt = [\"baz\"]\nnew-option = \"solar\"\n")
	path := writeConf(t, dir, "user.slconf", `
include = ["first_parent.slconf", "second_parent.slconf"]

[prepend.core]
myopt = ["foo"]

[core]
other-opt = "the-clock-ticks-on"
`)
	data, err := w_slconf.ResolveFile(path)
	if err != nil {
		t.Fatal(err)
	}
	assertStrings(t, lookupList(t, data, "core", "myopt"), []string{"foo", "bar"})
	if v, _ := data.LookupString("core", "other-opt"); v != "the-clock-ticks-on" {
		t.Fatalf("other-opt=%q", v)
	}
	if v, _ := data.LookupString("core", "new-option"); v != "solar" {
		t.Fatalf("new-option=%q", v)
	}
	if _, ok := data["include"]; ok {
		t.Fatalf("structural keys leaked into output: %v", data)
	}
	if _, ok := data["prepend"]; ok {
		t.Fatalf("structural keys leaked into output: %v", data)
	}
}

func TestResolve_EmptyListOverrides(t *testing.T) {
	dir := t.TempDir()
	writeConf(t, dir, "parent.slconf", "[core]\nlist-items = [\"The\", \"Clock\"]\n")
	path := writeConf(t, dir, "user.slconf", "include = [\"parent.slconf\"]\n[core]\nlist-items = []\n")
	data, err := w_slconf.ResolveFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := lookupList(t, data, "core", "list-items"); len(got) != 0 {
		t.Fatalf("list-items=%v want empty", got)
	}
	if !data.Has("core", "list-items") {
		t.Fatal("empty list must still be present")
	}
}

func TestResolve_IncludeString(t *testing.T) {
	dir := t.TempDir()
	writeConf(t, dir, "parent.slconf", "[core]\nfromparent = \"yes\"\n")
	path := writeConf(t, dir, "user.slconf", "include = \"parent.slconf\"\n[core]\nlocal = \"ok\"\n")
	data, err := w_slconf.ResolveFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if v, _ := data.LookupString("core", "fromparent"); v != "yes" {
		t.Fatalf("fromparent=%q", v)
	}
}

func TestResolve_AbsoluteInclude(t *testing.T) {
	dir := t.TempDir()
	parent := writeConf(t, dir, "elsewhere/parent.slconf", "[core]\nx = \"1\"\n")
	path := writeConf(t, dir, "user.slconf", "include = ['"+parent+"']\n")
	data, err := w_slconf.ResolveFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if v, _ := data.LookupString("core", "x"); v != "1" {
		t.Fatalf("x=%q", v)
	}
}

// slt used to let included files override the including file and append
// lists. The specification says the including file wins and lists are
// replaced unless prepended.
func TestResolve_IncludingFileOverridesAndListsReplace(t *testing.T) {
	dir := t.TempDir()
	writeConf(t, dir, "parent.slconf", "[core]\nname = \"parent\"\nitems = [\"p1\", \"p2\"]\n")
	path := writeConf(t, dir, "user.slconf", "include = [\"parent.slconf\"]\n[core]\nname = \"child\"\nitems = [\"c1\"]\n")
	data, err := w_slconf.ResolveFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if v, _ := data.LookupString("core", "name"); v != "child" {
		t.Fatalf("name=%q", v)
	}
	assertStrings(t, lookupList(t, data, "core", "items"), []string{"c1"})
}

func TestResolve_SiblingIncludeOrder(t *testing.T) {
	dir := t.TempDir()
	writeConf(t, dir, "a.slconf", "[core]\nv = \"a\"\n")
	writeConf(t, dir, "b.slconf", "[core]\nv = \"b\"\n")
	path := writeConf(t, dir, "user.slconf", "include = [\"a.slconf\", \"b.slconf\"]\n")
	data, err := w_slconf.ResolveFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if v, _ := data.LookupString("core", "v"); v != "a" {
		t.Fatalf("earlier include must win, got %q", v)
	}
}

// A prepend with nothing to attach to leaves the key absent so that a
// caller's default still applies, and creates no namespace for it.
func TestResolve_PrependWithoutBaseStaysAbsent(t *testing.T) {
	dir := t.TempDir()
	path := writeConf(t, dir, "user.slconf", `
[core]
unrelated = ["x"]

[prepend.core]
list-options = ["epona"]

[prepend.nothere]
other = ["y"]

[prepend.mytool.other]
bar = ["z"]
`)
	data, err := w_slconf.ResolveFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if data.Has("core", "list-options") {
		t.Fatalf("list-options must be absent: %v", data)
	}
	if _, ok := data["nothere"]; ok {
		t.Fatalf("namespace created from a bare prepend: %v", data)
	}
	if _, ok := data["mytool"]; ok {
		t.Fatalf("nested namespace created from a bare prepend: %v", data)
	}
	if len(data) != 1 {
		t.Fatalf("unexpected content: %v", data)
	}
}

func TestResolve_SameFilePrepend(t *testing.T) {
	dir := t.TempDir()
	path := writeConf(t, dir, "user.slconf", `
[core]
list-options = ["bar", "baz"]

[prepend.core]
list-options = ["epona"]
`)
	data, err := w_slconf.ResolveFile(path)
	if err != nil {
		t.Fatal(err)
	}
	assertStrings(t, lookupList(t, data, "core", "list-options"), []string{"epona", "bar", "baz"})
}

func TestResolve_PrependNestedNamespace(t *testing.T) {
	dir := t.TempDir()
	path := writeConf(t, dir, "user.slconf", `
[mytool.other]
bar = ["x"]

[prepend.mytool.other]
bar = ["first"]
`)
	data, err := w_slconf.ResolveFile(path)
	if err != nil {
		t.Fatal(err)
	}
	assertStrings(t, lookupList(t, data, "mytool.other", "bar"), []string{"first", "x"})
}

func TestResolve_CircularInclude(t *testing.T) {
	dir := t.TempDir()
	writeConf(t, dir, "a.slconf", "include = [\"b.slconf\"]\n")
	writeConf(t, dir, "b.slconf", "include = [\"a.slconf\"]\n")
	_, err := w_slconf.ResolveFile(filepath.Join(dir, "a.slconf"))
	if !errors.Is(err, w_slconf.ErrCircularInclude) {
		t.Fatalf("err=%v", err)
	}
}

func TestResolve_DiamondIncludeIsNotACycle(t *testing.T) {
	dir := t.TempDir()
	writeConf(t, dir, "base.slconf", "[core]\nv = \"base\"\n")
	writeConf(t, dir, "left.slconf", "include = [\"base.slconf\"]\n")
	writeConf(t, dir, "right.slconf", "include = [\"base.slconf\"]\n")
	path := writeConf(t, dir, "user.slconf", "include = [\"left.slconf\", \"right.slconf\"]\n")
	if _, err := w_slconf.ResolveFile(path); err != nil {
		t.Fatal(err)
	}
}

func TestResolve_BadIncludeType(t *testing.T) {
	dir := t.TempDir()
	for name, body := range map[string]string{
		"int":   "include = 5\n",
		"mixed": "include = [\"a.slconf\", 3]\n",
	} {
		path := writeConf(t, dir, name+".slconf", body)
		if _, err := w_slconf.ResolveFile(path); !errors.Is(err, w_slconf.ErrBadInclude) {
			t.Fatalf("%s: err=%v", name, err)
		}
	}
}

func TestResolve_MissingIncludeWrapsNotExist(t *testing.T) {
	dir := t.TempDir()
	path := writeConf(t, dir, "user.slconf", "include = [\"nope.slconf\"]\n")
	if _, err := w_slconf.ResolveFile(path); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("err=%v", err)
	}
}

func TestResolve_ParseError(t *testing.T) {
	dir := t.TempDir()
	path := writeConf(t, dir, "user.slconf", "[core\nx = \n")
	if _, err := w_slconf.ResolveFile(path); !errors.Is(err, w_slconf.ErrParse) {
		t.Fatalf("err=%v", err)
	}
	if _, _, err := w_slconf.ReadFile(path); !errors.Is(err, w_slconf.ErrParse) {
		t.Fatalf("err=%v", err)
	}
}

func TestResolveIncludes_FromParsedData(t *testing.T) {
	dir := t.TempDir()
	writeConf(t, dir, "parent.slconf", "[core]\nfrom = \"parent\"\nitems = [\"p\"]\n")
	path := writeConf(t, dir, "user.slconf", "include = [\"parent.slconf\"]\n[core]\nitems = [\"u\"]\n")
	leaf, _, err := w_slconf.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	// Both a file path and a directory are accepted as the home.
	for _, home := range []string{path, dir} {
		data, err := leaf.ResolveIncludes(home)
		if err != nil {
			t.Fatal(err)
		}
		if v, _ := data.LookupString("core", "from"); v != "parent" {
			t.Fatalf("home=%s from=%q", home, v)
		}
		assertStrings(t, lookupList(t, data, "core", "items"), []string{"u"})
		if _, still := leaf["include"]; !still {
			t.Fatal("input data was modified")
		}
	}
	if _, err := w_slconf.Data(nil).ResolveIncludes(dir); err == nil {
		t.Fatal("nil data must be an error")
	}
}

func TestReadFile_LowerCasesNamespaces(t *testing.T) {
	dir := t.TempDir()
	path := writeConf(t, dir, "user.slconf", "[Core]\nOptName = \"x\"\n[Mytool.Other]\nbar = 1\n")
	data, _, err := w_slconf.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if v, _ := data.LookupString("CORE", "OptName"); v != "x" {
		t.Fatalf("OptName=%q", v)
	}
	if _, ok := data["core"]; !ok {
		t.Fatalf("namespace not lower cased: %v", data)
	}
	if _, ok := data.LookupString("core", "optname"); ok {
		t.Fatal("option names are case sensitive")
	}
	if got, ok := data.LookupInt("mytool.other", "bar"); !ok || got != 1 {
		t.Fatalf("dotted namespace lookup: %d %v", got, ok)
	}
}

func TestResolve_FailingFS(t *testing.T) {
	dir := t.TempDir()
	path := writeConf(t, dir, "user.slconf", "[core]\nx = \"1\"\n")
	h := w_slconf.New(w_slconf.Options{FS: failFS{fail: map[string]error{"ReadFile": errBoom}}})
	if _, err := h.ResolveFile(path); !errors.Is(err, errBoom) {
		t.Fatalf("err=%v", err)
	}
}
