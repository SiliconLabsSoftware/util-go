// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_slconf

import (
	"path/filepath"
	"runtime"
	"testing"
)

func TestResolvePath(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("see paths_windows_test.go")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	dir := "/base/dir"

	for _, c := range []struct{ in, want string }{
		// Backslash is a separator on every host.
		{`..\global\g.slconf`, "/base/global/g.slconf"},
		{`a\b/c`, "/base/dir/a/b/c"},
		{`a\..\b`, "/base/dir/b"},
		{"./a/../b", "/base/dir/b"},
		{"/abs/x/../y", "/abs/y"},
		// A drive path is not absolute on this host: it stays relative.
		{`C:\x`, "/base/dir/C:/x"},
		// ~ expands before the path is cleaned and is then absolute.
		{"~", home},
		{"~/x", filepath.Join(home, "x")},
		{`~\x\..\y`, filepath.Join(home, "y")},
		{"~user/x", "/base/dir/~user/x"},
		{"a/~/x", "/base/dir/a/~/x"},
		// UNC paths are absolute, keep their prefix, and ".." stops at the share.
		{`\\server\share\a\b`, "//server/share/a/b"},
		{"//server/share/a/b", "//server/share/a/b"},
		{`\\server\share\a\..\..\..\b`, "//server/share/b"},
		{`\\server\share`, "//server/share"},
		{`\\server\share\`, "//server/share"},
		{`\\server`, "//server"},
		{`\\server\share\.\a\\b`, "//server/share/a/b"},
		// Verbatim paths are not touched.
		{`\\?\C:\x\..\y`, `\\?\C:\x\..\y`},
		{`\\?\UNC\server\share\x`, `\\?\UNC\server\share\x`},
		{`\\.\COM1`, `\\.\COM1`},
		// Three slashes is a rooted path, not UNC.
		{"///server/share", "/server/share"},
	} {
		if got := resolvePath(dir, c.in); got != c.want {
			t.Errorf("resolvePath(%q) = %q, want %q", c.in, got, c.want)
		}
	}
	// A UNC directory keeps its prefix when a relative path is joined to it.
	if got := resolvePath("//server/share/dir", `..\..\..\x\y`); got != "//server/share/x/y" {
		t.Errorf("unc dir: %q", got)
	}
	// No directory: nothing to join.
	if got := resolvePath("", "a/../b"); got != "b" {
		t.Errorf("no dir: %q", got)
	}
}

func TestResolvePath_HomeUnknownLeavesTilde(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("see paths_windows_test.go")
	}
	t.Setenv("HOME", "")
	if got := resolvePath("/base", "~/x"); got != "/base/~/x" {
		t.Fatalf("got %q", got)
	}
}

func TestFileDir(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("see paths_windows_test.go")
	}
	for in, want := range map[string]string{
		"/a/b/c.slconf":                "/a/b",
		"//server/share/dir/c.slconf":  "//server/share/dir",
		"//server/share/c.slconf":      "//server/share",
		"//server/share":               "//server/share",
		"//server/share/a/b/c.slconf":  "//server/share/a/b",
		"//server/share/a/b/c.slconf/": "//server/share/a/b/c.slconf",
	} {
		if got := fileDir(in); got != want {
			t.Errorf("fileDir(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestNormalizeInclude(t *testing.T) {
	for _, c := range []struct{ a, b string }{
		{"./autogen/slt.slconf", `autogen\slt.slconf`},
		{`..\a\b.slconf`, "../a/b.slconf"},
		{`\\server\share\a`, "//server/share/a/"},
		{`\\server\share\x\..\a`, `//server/share/a`},
	} {
		if normalizeInclude(c.a) != normalizeInclude(c.b) {
			t.Errorf("%q and %q should match: %q vs %q", c.a, c.b, normalizeInclude(c.a), normalizeInclude(c.b))
		}
	}
	for _, c := range []struct{ a, b string }{
		{`\\server\a`, `\server\a`},
		{`\\server\share\a`, `\\other\share\a`},
		{`\\?\C:\a`, `C:\a`},
	} {
		if normalizeInclude(c.a) == normalizeInclude(c.b) {
			t.Errorf("%q and %q must differ: both %q", c.a, c.b, normalizeInclude(c.a))
		}
	}
}
