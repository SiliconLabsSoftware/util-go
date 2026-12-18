// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_slconf_test

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/SiliconLabsSoftware/util-go/w_slconf"
)

// The tests in this file pin the core-first, inline-list layout (WriteOptions with
// CoreFirstOrder and InlineLists) and its round-trip guarantees.

var inlineStyle = w_slconf.WriteOptions{CategoryOrder: w_slconf.CoreFirstOrder, InlineLists: true}

func marshalInlineStyle(t *testing.T, d w_slconf.Data) string {
	t.Helper()
	out, err := w_slconf.Marshal(d, nil, inlineStyle)
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

func TestWriterOptions_DefaultsAreUnchanged(t *testing.T) {
	d := w_slconf.Data{
		"slc":  w_slconf.Data{"a": []any{"x", "y"}},
		"core": w_slconf.Data{"b": "v"},
		"abc":  w_slconf.Data{"c": "v"},
	}
	out, err := w_slconf.Marshal(d, nil, w_slconf.WriteOptions{})
	if err != nil {
		t.Fatal(err)
	}
	want := "[abc]\nc = \"v\"\n\n[core]\nb = \"v\"\n\n[slc]\na = [\n  \"x\",\n  \"y\",\n]\n"
	if string(out) != want {
		t.Fatalf("got\n%s\nwant\n%s", out, want)
	}
}

func TestWriterOptions_CategoryOrder(t *testing.T) {
	d := w_slconf.Data{
		"zebra": w_slconf.Data{"k": "1"},
		"slc":   w_slconf.Data{"k": "2"},
		"apple": w_slconf.Data{"k": "3"},
		"core":  w_slconf.Data{"k": "4"},
	}
	order := func(names ...string) string {
		out, err := w_slconf.Marshal(d, nil, w_slconf.WriteOptions{CategoryOrder: names})
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, line := range strings.Split(string(out), "\n") {
			if strings.HasPrefix(line, "[") {
				got = append(got, strings.Trim(line, "[]"))
			}
		}
		return strings.Join(got, ",")
	}
	for _, c := range []struct {
		order []string
		want  string
	}{
		{nil, "apple,core,slc,zebra"},
		{w_slconf.CoreFirstOrder, "core,slc,apple,zebra"},
		{[]string{"zebra", "missing", "zebra", "core"}, "zebra,core,apple,slc"},
	} {
		if got := order(c.order...); got != c.want {
			t.Errorf("order %v: got %s, want %s", c.order, got, c.want)
		}
	}
}

// This layout writes include first, then stray top-level keys, then core,
// slc and the other categories alphabetically, with sub-categories grouped
// under their parent and every list on one line.
func TestWriterOptions_CoreFirstLayout(t *testing.T) {
	data, _, err := w_slconf.ReadFile(filepath.Join("testdata", "conformance", "category", "lotsa_categories.slconf"))
	if err != nil {
		t.Fatal(err)
	}
	data["include"] = []any{"autogen/slt_autogen.slconf"}
	data["core"] = w_slconf.Data{"hardware": []any{"brd4186c", "brd4194a"}}

	want := `include = [ "autogen/slt_autogen.slconf" ]
astray = "I should be second, not first"

[core]
hardware = [ "brd4186c", "brd4194a" ]

[slc]
dragon = "tomorrow"

[slc.candlestick]
fire = "hot"
mayor = "not anymore"
tree = "pretty"

[slc.candlestick.opera]
whatthe = "i don't know"

[apple]
candy = "nope"

[apple.pear.guava]
fruit = "lots"
`
	got := marshalInlineStyle(t, data)
	if got != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}
}

func TestWriterOptions_InlineListRoundTrips(t *testing.T) {
	d := w_slconf.Data{
		"include": []any{"../shared/common.slconf", `C:\Users\dev\global.slconf`},
		"core":    w_slconf.Data{"hardware": []any{"brd4186c", "brd4194a"}, "empty": []any{}},
		"slc":     w_slconf.Data{"special": "\"\b\t\n\f\r", "ctl": "a\x00b\x7fc"},
	}
	text := marshalInlineStyle(t, d)
	for _, want := range []string{
		`hardware = [ "brd4186c", "brd4194a" ]`,
		`include = [ "../shared/common.slconf", "C:\\Users\\dev\\global.slconf" ]`,
		`empty = []`,
		`\"\b\t\n\f\r`,
		`"a\u0000b\u007Fc"`,
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("missing %q in\n%s", want, text)
		}
	}
	if !strings.HasPrefix(text, "include = [") {
		t.Fatalf("include must come first:\n%s", text)
	}
	back, _, err := w_slconf.Parse("roundtrip", []byte(text))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(back, d) {
		t.Fatalf("round trip differs:\n got %#v\nwant %#v", back, d)
	}
}

func TestWriterOptions_InlineListDropsItemComments(t *testing.T) {
	d := w_slconf.Data{"core": w_slconf.Data{"tool-path": []any{"/a", "/b"}, "name": "x"}}
	comments := w_slconf.Comments{
		w_slconf.CommentKey("core", "tool-path", "/a"): "first",
		w_slconf.CommentKey("core", "name", "x"):       "the name",
	}
	out, err := w_slconf.Marshal(d, comments, inlineStyle)
	if err != nil {
		t.Fatal(err)
	}
	text := string(out)
	if strings.Contains(text, "first") {
		t.Fatalf("list item comment kept in inline form:\n%s", text)
	}
	if !strings.Contains(text, `name = "x" # the name`) {
		t.Fatalf("scalar comment lost:\n%s", text)
	}
}

// An update leaves unrelated categories and keys alone, replaces lists
// wholesale, and replaces include.
func TestWriterOptions_UpdatePreservesUntouchedValues(t *testing.T) {
	dir := t.TempDir()
	path := writeConf(t, dir, "user.slconf", `include = [ "C:\\Users\\dev\\global.slconf" ]
[core]
hardware = [ "brd4183a" ]

[slc]
exporter-templates = [ "templates" ]
sdk-package-path = [ "/opt/sdk" ]
`)
	data, comments, err := w_slconf.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := data.SetList("slc", "sdk-package-path", "/opt/newsdk"); err != nil {
		t.Fatal(err)
	}
	if err := data.SetList("core", "hardware", "brd4186c", "brd4194a"); err != nil {
		t.Fatal(err)
	}
	data["boomslang"] = "slang.boom"
	data["include"] = []any{"new_parent.slconf"}
	if err := w_slconf.WriteFileWithComments(path, data, comments, inlineStyle); err != nil {
		t.Fatal(err)
	}

	text := readText(t, path)
	for _, want := range []string{
		`hardware = [ "brd4186c", "brd4194a" ]`,
		`exporter-templates = [ "templates" ]`,
		`sdk-package-path = [ "/opt/newsdk" ]`,
		`include = [ "new_parent.slconf" ]`,
		`boomslang = "slang.boom"`,
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("missing %q in\n%s", want, text)
		}
	}
	for _, gone := range []string{"brd4183a", "/opt/sdk\"", "global.slconf"} {
		if strings.Contains(text, gone) {
			t.Fatalf("stale %q in\n%s", gone, text)
		}
	}
}
