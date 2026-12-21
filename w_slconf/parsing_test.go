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

// testdata/parsing holds parser inputs: valid files with the shapes the
// parser must keep (deep tables, unrelated namespaces, non-string types) and
// files whose handling is pinned here.

type parseCase struct {
	file string
	// wantErr is the sentinel the Go parser must return, or nil if it must succeed.
	wantErr error
	// check runs extra assertions on a successful parse.
	check func(t *testing.T, d w_slconf.Data)
	// note documents a lenient behavior that the test pins.
	note string
}

func TestParsing(t *testing.T) {
	cases := []parseCase{
		{
			file: "standalone_basic.toml",
			check: func(t *testing.T, d w_slconf.Data) {
				assertStrings(t, lookupList(t, d, "core", "tool-path"), []string{"down/with/the/sickness", "morning/view"})
				assertStrings(t, lookupList(t, d, "slc", "with"), []string{"raincloud", "wake", "dream"})
				if s, ok := d.LookupString("slc", "dream"); !ok || s != "dreaming" {
					t.Fatalf("slc.dream = %q, %v", s, ok)
				}
				assertStrings(t, lookupList(t, d, "slc.dragon", "shout"), []string{"yol"})
				// Namespaces unknown to SLT are always kept.
				assertStrings(t, lookupList(t, d, "duet", "singers"), []string{"marko", "tarja"})
				assertStrings(t, lookupList(t, d, "duet.slc", "with"), []string{"sneaky!"})
			},
		},
		{
			file: "deep_category.toml",
			check: func(t *testing.T, d w_slconf.Data) {
				assertStrings(t, lookupList(t, d, "core.hardware", "board"), []string{"brd4183a"})
				assertStrings(t, lookupList(t, d, "core.hardware.knots.end.of.time", "toolchain"), []string{"gcc"})
			},
		},
		{
			file: "category_after_prepend.toml",
			check: func(t *testing.T, d w_slconf.Data) {
				if s, ok := d.LookupString("core", "other-opt"); !ok || s != "the-clock-ticks-on" {
					t.Fatalf("core.other-opt = %q, %v", s, ok)
				}
				prepend, ok := w_slconf.AsMap(d[w_slconf.KeyPrepend])
				if !ok {
					t.Fatal("prepend table missing")
				}
				assertStrings(t, lookupList(t, prepend, "core", "myopt"), []string{"foo"})
			},
		},
		{
			file: "no_prepend_if_not_for_us.toml",
			check: func(t *testing.T, d w_slconf.Data) {
				if s, ok := d.LookupString("core", "place"); !ok || s != "arid-nexus" {
					t.Fatalf("core.place = %q, %v", s, ok)
				}
			},
		},
		{
			file: "unknown_types_allowed_for_other_tools.toml",
			check: func(t *testing.T, d w_slconf.Data) {
				if n, ok := d.LookupInt("dragonborn", "shout_timer"); !ok || n != 9000 {
					t.Fatalf("dragonborn.shout_timer = %d, %v", n, ok)
				}
			},
			note: "Scalars keep their native TOML types.",
		},
		{file: "bad_not_even_toml.toml", wantErr: w_slconf.ErrParse},
		{
			file: "bad_category_just_string.toml",
			check: func(t *testing.T, d w_slconf.Data) {
				if d["core"] != "this is, like, so wrong." {
					t.Fatalf("core = %v", d["core"])
				}
			},
			note: "A scalar named like a namespace is parsed as an ordinary top-level key.",
		},
		{
			file: "bad_include_not_array.toml",
			check: func(t *testing.T, d w_slconf.Data) {
				if d[w_slconf.KeyInclude] != "just_one" {
					t.Fatalf("include = %v", d[w_slconf.KeyInclude])
				}
			},
			note: "A single string include is accepted as a list of one.",
		},
		{
			file: "bad_nested_prepend.toml",
			check: func(t *testing.T, d w_slconf.Data) {
				if _, ok := w_slconf.AsMap(d[w_slconf.KeyPrepend]); !ok {
					t.Fatal("prepend table missing")
				}
			},
			note: "A nested [prepend.prepend] is parsed and ignored when prepends are applied.",
		},
	}

	for _, c := range cases {
		t.Run(c.file, func(t *testing.T) {
			if c.note != "" {
				t.Log(c.note)
			}
			d, _, err := w_slconf.ReadFile(filepath.Join("testdata", "parsing", c.file))
			if c.wantErr != nil {
				if !errors.Is(err, c.wantErr) {
					t.Fatalf("err = %v, want %v", err, c.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if c.check != nil {
				c.check(t, d)
			}
		})
	}
}

// Every file in testdata/parsing must be covered above, so that added data is
// not silently ignored.
func TestParsing_Complete(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("testdata", "parsing", "*.toml"))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"bad_category_just_string.toml", "bad_include_not_array.toml", "bad_nested_prepend.toml",
		"bad_not_even_toml.toml", "category_after_prepend.toml", "deep_category.toml",
		"no_prepend_if_not_for_us.toml", "standalone_basic.toml", "unknown_types_allowed_for_other_tools.toml",
	}
	var got []string
	for _, f := range files {
		got = append(got, filepath.Base(f))
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("testdata/parsing files changed:\n got %v\nwant %v\nadd them to TestParsing", got, want)
	}
}
