// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_slconf_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SiliconLabsSoftware/util-go/w_slconf"
)

func writeConf(t *testing.T, dir, name, contents string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
	return path
}

func readText(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func lookupList(t *testing.T, data w_slconf.Data, ns, key string) []string {
	t.Helper()
	v, ok := data.Lookup(ns, key)
	if !ok {
		return nil
	}
	list, ok := v.([]any)
	if !ok {
		t.Fatalf("expected list for %s.%s, got %T", ns, key, v)
	}
	out := make([]string, 0, len(list))
	for _, item := range list {
		s, ok := item.(string)
		if !ok {
			t.Fatalf("non-string list item: %#v", item)
		}
		out = append(out, s)
	}
	return out
}

func assertStrings(t *testing.T, got, want []string) {
	t.Helper()
	if strings.Join(got, "\x00") != strings.Join(want, "\x00") || len(got) != len(want) {
		t.Fatalf("got %q want %q", got, want)
	}
}

// failFS wraps the OS filesystem and fails selected operations.
type failFS struct {
	w_slconf.OSFS
	fail map[string]error // op name -> error
}

func (f failFS) check(op string) error { return f.fail[op] }

func (f failFS) ReadFile(n string) ([]byte, error) {
	if err := f.check("ReadFile"); err != nil {
		return nil, err
	}
	return f.OSFS.ReadFile(n)
}

func (f failFS) WriteFile(n string, d []byte, p os.FileMode) error {
	if err := f.check("WriteFile"); err != nil {
		return err
	}
	return f.OSFS.WriteFile(n, d, p)
}

func (f failFS) MkdirAll(n string, p os.FileMode) error {
	if err := f.check("MkdirAll"); err != nil {
		return err
	}
	return f.OSFS.MkdirAll(n, p)
}

func (f failFS) Rename(a, b string) error {
	if err := f.check("Rename"); err != nil {
		return err
	}
	return f.OSFS.Rename(a, b)
}

func (f failFS) Stat(n string) (os.FileInfo, error) {
	if err := f.check("Stat"); err != nil {
		return nil, err
	}
	return f.OSFS.Stat(n)
}

func (f failFS) ReadDir(n string) ([]os.DirEntry, error) {
	if err := f.check("ReadDir"); err != nil {
		return nil, err
	}
	return f.OSFS.ReadDir(n)
}

var errBoom = errors.New("boom")
