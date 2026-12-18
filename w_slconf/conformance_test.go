// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_slconf_test

import (
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/SiliconLabsSoftware/util-go/w_slconf"
)

// The conformance sets are language agnostic: each directory holds input
// .slconf files, the entry point user.slconf, and the expected resolution in
// result.slconf (compared as parsed TOML, so formatting does not matter). When
// a directory also holds result_3rdtools.slconf, that file is the expected
// result of a full parse (one that keeps namespaces unknown to SLT); it is
// preferred over result.slconf, which in that case lists only what SLT itself
// reads. Other implementations of the SLT Configuration File Specification can
// run the same directories.

var conformanceRoots = []string{
	filepath.Join("testdata", "conformance"),
}

func TestConformance_Resolution(t *testing.T) {
	ran := 0
	for _, root := range conformanceRoots {
		cases, err := os.ReadDir(root)
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range cases {
			dir := filepath.Join(root, c.Name())
			entry := filepath.Join(dir, "user.slconf")
			expectedPath := expectedResultPath(dir)
			if !c.IsDir() || expectedPath == "" || !fileExists(entry) {
				continue
			}
			ran++
			t.Run(filepath.ToSlash(dir), func(t *testing.T) {
				got, err := w_slconf.ResolveFile(entry)
				if err != nil {
					t.Fatal(err)
				}
				want, _, err := w_slconf.ReadFile(expectedPath)
				if err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(got, want) {
					t.Fatalf("resolved\n got: %#v\nwant: %#v", got, want)
				}
			})
		}
	}
	if ran == 0 {
		t.Fatal("no conformance cases found")
	}
}

func expectedResultPath(dir string) string {
	for _, name := range []string{"result_3rdtools.slconf", "result.slconf"} {
		if p := filepath.Join(dir, name); fileExists(p) {
			return p
		}
	}
	return ""
}

func TestConformance_Lookups(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "lookups")
	data, err := w_slconf.ResolveFile(filepath.Join(dir, "user.slconf"))
	if err != nil {
		t.Fatal(err)
	}
	spec, err := os.ReadFile(filepath.Join(dir, "lookups.txt"))
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(string(spec), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		kind, ref := fields[0], fields[1]
		want := ""
		if len(fields) > 2 {
			want = fields[2]
		}
		dot := strings.LastIndex(ref, ".")
		ns, key := ref[:dot], ref[dot+1:]
		t.Run(line, func(t *testing.T) {
			switch kind {
			case "string":
				if got, ok := data.LookupString(ns, key); !ok || got != want {
					t.Fatalf("got %q ok=%v", got, ok)
				}
			case "strings":
				got, ok := data.LookupStrings(ns, key)
				if !ok || strings.Join(got, ",") != want {
					t.Fatalf("got %q ok=%v", got, ok)
				}
			case "bool":
				if got, ok := data.LookupBool(ns, key); !ok || (want == "true") != got {
					t.Fatalf("got %v ok=%v", got, ok)
				}
			case "int":
				if got, ok := data.LookupInt(ns, key); !ok || want != strconv.Itoa(got) {
					t.Fatalf("got %d ok=%v", got, ok)
				}
			case "missing":
				if s, ok := data.LookupString(ns, key); ok {
					t.Fatalf("string lookup found %q", s)
				}
				if l, ok := data.LookupStrings(ns, key); ok {
					t.Fatalf("list lookup found %q", l)
				}
			default:
				t.Fatalf("unknown kind %q", kind)
			}
		})
	}
}

func fileExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}
