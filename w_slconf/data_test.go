// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_slconf_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/SiliconLabsSoftware/util-go/w_slconf"
)

func parse(t *testing.T, text string) w_slconf.Data {
	t.Helper()
	d, _, err := w_slconf.Parse("test", []byte(text))
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestMerge(t *testing.T) {
	dst := parse(t, "[core]\nname = \"a\"\nitems = [\"1\"]\nonly-dst = true\n[slc]\nx = 1\n")
	src := parse(t, "[core]\nname = \"b\"\nitems = [\"2\"]\n[new]\ny = 2\n")

	merged := dst.Merge(src)
	if v, _ := merged.LookupString("core", "name"); v != "b" {
		t.Fatalf("name=%q", v)
	}
	assertStrings(t, lookupList(t, merged, "core", "items"), []string{"2"})
	if b, ok := merged.LookupBool("core", "only-dst"); !ok || !b {
		t.Fatal("dst-only key lost")
	}
	if n, ok := merged.LookupInt("new", "y"); !ok || n != 2 {
		t.Fatal("src-only namespace lost")
	}

	appended := dst.MergeAppend(src)
	assertStrings(t, lookupList(t, appended, "core", "items"), []string{"1", "2"})

	// Inputs are untouched and results do not alias them.
	assertStrings(t, lookupList(t, dst, "core", "items"), []string{"1"})
	ns, _ := merged.Namespace("core")
	ns["name"] = "mutated"
	if v, _ := dst.LookupString("core", "name"); v != "a" {
		t.Fatalf("merge result aliases input: %q", v)
	}
	if v, _ := src.LookupString("core", "name"); v != "b" {
		t.Fatalf("merge result aliases input: %q", v)
	}
}

func TestMerge_NilInputs(t *testing.T) {
	var nilData w_slconf.Data
	if got := nilData.Merge(nil); got == nil || len(got) != 0 {
		t.Fatalf("got %#v", got)
	}
	src := parse(t, "[core]\nx = \"1\"\n")
	if v, _ := nilData.Merge(src).LookupString("core", "x"); v != "1" {
		t.Fatal("nil dst")
	}
	if v, _ := src.Merge(nil).LookupString("core", "x"); v != "1" {
		t.Fatal("nil src")
	}
}

func TestClone(t *testing.T) {
	d := parse(t, "[core]\nitems = [\"a\"]\n")
	c := d.Clone()
	if !reflect.DeepEqual(d, c) {
		t.Fatal("clone differs")
	}
	c["core"].(w_slconf.Data)["items"].([]any)[0] = "changed"
	assertStrings(t, lookupList(t, d, "core", "items"), []string{"a"})
}

func TestWalkStrings(t *testing.T) {
	d := parse(t, "[core]\nroot = '\\\\?\\C:\\sdk'\nitems = [\"\\\\\\\\?\\\\D:\\\\x\", \"plain\"]\nverbose = 3\n")
	d.WalkStrings(func(s string) string { return strings.TrimPrefix(s, `\\?\`) })
	if v, _ := d.LookupString("core", "root"); v != `C:\sdk` {
		t.Fatalf("root=%q", v)
	}
	assertStrings(t, lookupList(t, d, "core", "items"), []string{`D:\x`, "plain"})
	if n, ok := d.LookupInt("core", "verbose"); !ok || n != 3 {
		t.Fatal("non-string value changed")
	}
}

func TestWalk_ReplacesScalars(t *testing.T) {
	d := parse(t, "[core]\nn = 1\ns = \"x\"\nl = [1, 2]\n")
	d.Walk(func(v any) any {
		if n, ok := v.(int64); ok {
			return n * 10
		}
		return v
	})
	if n, _ := d.LookupInt("core", "n"); n != 10 {
		t.Fatalf("n=%d", n)
	}
	v, _ := d.Lookup("core", "l")
	if !reflect.DeepEqual(v, []any{int64(10), int64(20)}) {
		t.Fatalf("l=%#v", v)
	}
}

func TestAllStrings(t *testing.T) {
	d := parse(t, "[core]\na = \"z\"\nb = [\"y\", \"z\"]\nn = 1\n[slc.sub]\nc = \"x\"\n")
	assertStrings(t, d.AllStrings(), []string{"x", "y", "z"})
	if got := (w_slconf.Data{}).AllStrings(); len(got) != 0 {
		t.Fatalf("got %v", got)
	}
}

func TestSortStringLists(t *testing.T) {
	d := parse(t, "[core]\nb = [\"c\", \"a\", \"b\"]\nmixed = [\"b\", 1, \"a\"]\n[slc.sub]\nl = [\"z\", \"y\"]\n")
	d.SortStringLists()
	assertStrings(t, lookupList(t, d, "core", "b"), []string{"a", "b", "c"})
	v, _ := d.Lookup("core", "mixed")
	if !reflect.DeepEqual(v, []any{"b", int64(1), "a"}) {
		t.Fatalf("mixed list must stay as is: %#v", v)
	}
	assertStrings(t, lookupList(t, d, "slc.sub", "l"), []string{"y", "z"})
}

func TestListOps(t *testing.T) {
	d := w_slconf.Data{}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(d.AppendList("Core", "tool-path", "b", "c"))
	must(d.PrependList("core", "tool-path", "a"))
	assertStrings(t, lookupList(t, d, "core", "tool-path"), []string{"a", "b", "c"})
	if len(d) != 1 {
		t.Fatalf("namespace case created a second table: %v", d)
	}

	must(d.AddUnique("core", "tool-path", "b", "d", "d"))
	assertStrings(t, lookupList(t, d, "core", "tool-path"), []string{"a", "b", "c", "d"})

	must(d.RemoveFromList("core", "tool-path", "b", "zzz"))
	assertStrings(t, lookupList(t, d, "core", "tool-path"), []string{"a", "c", "d"})

	must(d.SetList("core", "tool-path", "only"))
	assertStrings(t, lookupList(t, d, "core", "tool-path"), []string{"only"})

	must(d.RemoveFromList("core", "tool-path", "only"))
	if !d.Has("core", "tool-path") || len(lookupList(t, d, "core", "tool-path")) != 0 {
		t.Fatal("removing the last item leaves an empty list")
	}

	// Removing from something that is not there neither fails nor creates it.
	must(d.RemoveFromList("nothere", "x", "a"))
	if _, ok := d["nothere"]; ok {
		t.Fatal("remove created a namespace")
	}

	// A string reads as a list of one; other types are rejected.
	d2 := parse(t, "[core]\ntoolchain = \"gcc\"\nverbose = 1\n")
	must(d2.AppendList("core", "toolchain", "llvm"))
	assertStrings(t, lookupList(t, d2, "core", "toolchain"), []string{"gcc", "llvm"})
	if err := d2.AppendList("core", "verbose", "x"); !errors.Is(err, w_slconf.ErrNotList) {
		t.Fatalf("err=%v", err)
	}
	if err := d2.AppendList("core.verbose.deeper", "x", "x"); err == nil {
		t.Fatal("expected error for namespace that is not a table")
	}
}

func TestListOps_DottedNamespaceCreatesTables(t *testing.T) {
	d := w_slconf.Data{}
	if err := d.AppendList("mytool.other", "bar", "x"); err != nil {
		t.Fatal(err)
	}
	assertStrings(t, lookupList(t, d, "mytool.other", "bar"), []string{"x"})
}

func TestLookups(t *testing.T) {
	d := parse(t, `
[core]
s = "str"
l = ["first", "second"]
mixed = ["a", 1]
empty = []
emptystr = ""
b = true
n = 7
f = 1.5
`)
	if got, ok := d.LookupString("core", "l"); !ok || got != "first" {
		t.Fatal("first element of list")
	}
	if _, ok := d.LookupString("core", "mixed"); !ok {
		t.Fatal("first element is a string")
	}
	if _, ok := d.LookupString("core", "empty"); ok {
		t.Fatal("empty list has no string")
	}
	if got, ok := d.LookupString("core", "f"); !ok || got != "1.5" {
		t.Fatalf("f=%q", got)
	}
	if _, ok := d.LookupStrings("core", "mixed"); ok {
		t.Fatal("mixed list is not a string list")
	}
	if _, ok := d.LookupStrings("core", "emptystr"); ok {
		t.Fatal("empty string is not a list item")
	}
	if got, ok := d.LookupStrings("core", "s"); !ok || len(got) != 1 {
		t.Fatal("string reads as list of one")
	}
	if _, ok := d.LookupBool("core", "s"); ok {
		t.Fatal("string is not a bool")
	}
	if _, ok := d.LookupInt("core", "f"); ok {
		t.Fatal("float must not read as int")
	}
	if _, ok := d.LookupInt("core", "s"); ok {
		t.Fatal("string must not read as int")
	}
	if !d.Has("core", "empty") || d.Has("core", "nope") || d.Has("nope", "x") {
		t.Fatal("Has")
	}
}
