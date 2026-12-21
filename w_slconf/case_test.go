// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_slconf_test

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/SiliconLabsSoftware/util-go/w_slconf"
)

// Namespace (table) names are case insensitive at every depth; option names
// and string values are not.

func TestCase_ParseLowersEveryTableName(t *testing.T) {
	d, _, err := w_slconf.Parse("t", []byte(`
[Mytool.Other]
Tool-Path = "a"
tool-path = "b"

[SLC]
x = "1"

[Prepend.MyTool.Other]
list = ["p"]
`))
	if err != nil {
		t.Fatal(err)
	}
	other, ok := w_slconf.AsMap(d["mytool"])
	if !ok {
		t.Fatalf("mytool missing: %v", d)
	}
	if _, ok := other["other"]; !ok {
		t.Fatalf("mytool.other missing: %v", d)
	}
	for _, spelling := range []string{"mytool.other", "MyTool.Other", "MYTOOL.OTHER", "mytool.OTHER"} {
		if s, ok := d.LookupString(spelling, "Tool-Path"); !ok || s != "a" {
			t.Errorf("%s: Tool-Path = %q, %v", spelling, s, ok)
		}
		if s, ok := d.LookupString(spelling, "tool-path"); !ok || s != "b" {
			t.Errorf("%s: tool-path = %q, %v", spelling, s, ok)
		}
	}
	if _, ok := d["prepend"]; !ok {
		t.Fatalf("prepend missing: %v", d)
	}
	if s, ok := d.LookupString("slc", "x"); !ok || s != "1" {
		t.Fatalf("slc.x = %q, %v", s, ok)
	}
}

func TestCase_MergeAcrossIncludesAndPrepend(t *testing.T) {
	root := t.TempDir()
	writeConf(t, root, "parent.slconf", `
[MyTool.Other]
a = "from-parent"
list = ["base"]

[Prepend.MYTOOL.other]
list = ["first"]
`)
	user := writeConf(t, root, "user.slconf", `
include = ["parent.slconf"]

[mytool.OTHER]
b = "from-user"
`)
	d, err := w_slconf.ResolveFile(user)
	if err != nil {
		t.Fatal(err)
	}
	if len(d) != 1 {
		t.Fatalf("expected one namespace, got %v", d)
	}
	if s, _ := d.LookupString("mytool.other", "a"); s != "from-parent" {
		t.Fatalf("a = %q", s)
	}
	if s, _ := d.LookupString("mytool.other", "b"); s != "from-user" {
		t.Fatalf("b = %q", s)
	}
	assertStrings(t, lookupList(t, d, "mytool.other", "list"), []string{"first", "base"})

	cfg, err := w_slconf.ResolveFileChain(user)
	if err != nil {
		t.Fatal(err)
	}
	got, ok := cfg.LookupPaths("MyTool.OTHER", "list", w_slconf.PathOptions{})
	want := []string{filepath.Join(root, "first"), filepath.Join(root, "base")}
	if !ok || !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, %v; want %v", got, ok, want)
	}
}

func TestCase_DataMergeMatchesTableNames(t *testing.T) {
	a := w_slconf.Data{"SLC": w_slconf.Data{"a": "1", "Opt": "x"}}
	b := w_slconf.Data{"slc": w_slconf.Data{"b": "2", "opt": "y"}}
	for name, merged := range map[string]w_slconf.Data{"Merge": a.Merge(b), "MergeAppend": a.MergeAppend(b)} {
		if len(merged) != 1 {
			t.Fatalf("%s: expected one table, got %v", name, merged)
		}
		tbl, ok := w_slconf.AsMap(merged["SLC"])
		if !ok {
			t.Fatalf("%s: the first operand's spelling must be kept: %v", name, merged)
		}
		// Option names are exact: Opt and opt stay apart.
		if tbl["a"] != "1" || tbl["b"] != "2" || tbl["Opt"] != "x" || tbl["opt"] != "y" {
			t.Fatalf("%s: %v", name, tbl)
		}
	}
	// A table never merges into a non-table of the same name.
	c := w_slconf.Data{"slc": "scalar"}.Merge(w_slconf.Data{"SLC": w_slconf.Data{"a": "1"}})
	if len(c) != 2 {
		t.Fatalf("scalar and table must not merge: %v", c)
	}
}

func TestCase_ListOpsUseTheExistingTable(t *testing.T) {
	d := w_slconf.Data{"Mytool": w_slconf.Data{"Other": w_slconf.Data{"list": []any{"a"}}}}
	if err := d.AppendList("MYTOOL.other", "list", "b"); err != nil {
		t.Fatal(err)
	}
	if err := d.SetList("mytool.OTHER", "new", "x"); err != nil {
		t.Fatal(err)
	}
	if len(d) != 1 {
		t.Fatalf("a second top-level table was created: %v", d)
	}
	assertStrings(t, lookupList(t, d, "mytool.other", "list"), []string{"a", "b"})
	assertStrings(t, lookupList(t, d, "mytool.other", "new"), []string{"x"})
	other, _ := d.Namespace("mytool.other")
	if len(other) != 2 {
		t.Fatalf("a second nested table was created: %v", d)
	}
}

func TestCase_EnsureIncludeFindsAnyCaseOfTheKey(t *testing.T) {
	dir := t.TempDir()
	path := writeConf(t, dir, "a.slconf", "Include = [\"a.slconf\"]\n\n[core]\nk = \"v\"\n")
	changed, err := w_slconf.EnsureInclude(path, "b.slconf", "")
	if err != nil || !changed {
		t.Fatalf("changed=%v err=%v", changed, err)
	}
	want := "Include = [\"a.slconf\", \"b.slconf\"]\n\n[core]\nk = \"v\"\n"
	if got := readText(t, path); got != want {
		t.Fatalf("got\n%q\nwant\n%q", got, want)
	}
	if _, _, err := w_slconf.ReadFile(path); err != nil {
		t.Fatal(err)
	}
}

func TestCase_WritesUseLowerCaseTableNames(t *testing.T) {
	d, _, err := w_slconf.Parse("t", []byte("[Mytool.Other]\nOpt = \"v\"\n"))
	if err != nil {
		t.Fatal(err)
	}
	out, err := w_slconf.Marshal(d, nil, w_slconf.WriteOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if want := "[mytool.other]\nOpt = \"v\"\n"; string(out) != want {
		t.Fatalf("got %q want %q", out, want)
	}
}
