// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

//go:build windows

package w_slconf

import "testing"

func TestResolvePath_Windows(t *testing.T) {
	dir := `C:\base\dir`
	for _, c := range []struct{ in, want string }{
		{`..\global\g.slconf`, `C:\base\global\g.slconf`},
		{`a/b\c`, `C:\base\dir\a\b\c`},
		{`D:\abs\x\..\y`, `D:\abs\y`},
		{`\\server\share\a\..\b`, `\\server\share\b`},
		{`//server/share/a/b`, `\\server\share\a\b`},
		{`\\server\share\a\..\..\..\b`, `\\server\share\b`},
		{`\\?\C:\x\..\y`, `\\?\C:\x\..\y`},
	} {
		if got := resolvePath(dir, c.in); got != c.want {
			t.Errorf("resolvePath(%q) = %q, want %q", c.in, got, c.want)
		}
	}
	if got := resolvePath(`\\server\share\dir`, `sub\f`); got != `\\server\share\dir\sub\f` {
		t.Errorf("relative to a UNC directory: %q", got)
	}
}

func TestFileDir_Windows(t *testing.T) {
	for in, want := range map[string]string{
		`C:\a\b.slconf`:               `C:\a`,
		`\\server\share\dir\b.slconf`: `\\server\share\dir`,
	} {
		if got := fileDir(in); got != want {
			t.Errorf("fileDir(%q) = %q, want %q", in, got, want)
		}
	}
}
