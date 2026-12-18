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

// editCase is one text-level edit: the file before, the operation, the file
// after (byte for byte).
type editCase struct {
	name   string
	before string
	do     func(path string) error
	after  string
}

func setKey(ns, key string, v any) func(string) error {
	return func(p string) error { return w_slconf.UpdateUserValue(p, ns, key, v) }
}

func listOp(ns, key string, op w_slconf.ListOp, vals ...string) func(string) error {
	return func(p string) error { return w_slconf.UpdateUserList(p, ns, key, op, vals...) }
}

func runEditCases(t *testing.T, cases []editCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := writeConf(t, t.TempDir(), "user.slconf", tc.before)
			if err := tc.do(path); err != nil {
				t.Fatal(err)
			}
			if got := readText(t, path); got != tc.after {
				t.Fatalf("got:\n%q\nwant:\n%q", got, tc.after)
			}
			// The result is always valid.
			if _, _, err := w_slconf.ReadFile(path); err != nil {
				t.Fatalf("result does not parse: %v", err)
			}
		})
	}
}

func TestEdit_ScalarsKeepEveryComment(t *testing.T) {
	runEditCases(t, []editCase{
		{
			name: "replace string keeps trailing comment and everything else",
			before: "# file header\n\n# about core\n[core]\n# about name\nname = \"old\" # why\nother = true # flag\n\n" +
				"# about flash\n[flash]\nx = 1 # one\n# end of file\n",
			do: setKey("core", "name", "new"),
			after: "# file header\n\n# about core\n[core]\n# about name\nname = \"new\" # why\nother = true # flag\n\n" +
				"# about flash\n[flash]\nx = 1 # one\n# end of file\n",
		},
		{
			name:   "replace bool and int keep trailing comments",
			before: "[core]\nb = true # flag\nn = 1 # count\n",
			do: func(p string) error {
				if err := w_slconf.UpdateUserValue(p, "core", "b", false); err != nil {
					return err
				}
				return w_slconf.UpdateUserValue(p, "core", "n", int64(42))
			},
			after: "[core]\nb = false # flag\nn = 42 # count\n",
		},
		{
			name:   "layout and order are not re-sorted",
			before: "[zeta]\nz = \"1\"\n\n[alpha]\na = \"1\"\nb = \"2\"\n",
			do:     setKey("alpha", "a", "9"),
			after:  "[zeta]\nz = \"1\"\n\n[alpha]\na = \"9\"\nb = \"2\"\n",
		},
		{
			name:   "value with hash quotes escapes and UNC backslashes",
			before: "[core]\np = \"x\" # keep\n",
			do:     setKey("core", "p", `\\server\share\a "b" # not a comment`),
			after:  "[core]\np = \"\\\\\\\\server\\\\share\\\\a \\\"b\\\" # not a comment\" # keep\n",
		},
		{
			name:   "replaced multi-line array keeps its comments above the key",
			before: "[core]\n# doc\nlist = [\n  \"a\", # first\n  # between\n  \"b\",\n] # tail\nafter = 1\n",
			do:     setKey("core", "list", "scalar"),
			after:  "[core]\n# doc\n# first\n# between\nlist = \"scalar\" # tail\nafter = 1\n",
		},
		{
			name:   "string replaced by a list keeps the trailing comment",
			before: "[core]\nx = \"a\" # note\n",
			do:     setKey("core", "x", []string{"a", "b"}),
			after:  "[core]\nx = [ \"a\", \"b\" ] # note\n",
		},
		{
			name:   "case-insensitive table header keeps its spelling",
			before: "[Core]\nx = 1\n",
			do:     setKey("core", "y", "2"),
			after:  "[Core]\nx = 1\ny = \"2\"\n",
		},
		{
			name:   "dotted namespace header matched ignoring case and spacing",
			before: "[ MyTool . Other ]\nx = 1\n",
			do:     setKey("mytool.other", "x", int64(2)),
			after:  "[ MyTool . Other ]\nx = 2\n",
		},
	})
}

func TestEdit_NewKeysAndTables(t *testing.T) {
	runEditCases(t, []editCase{
		{
			name:   "new key lands at the end of its table before the next table",
			before: "[core]\na = 1 # one\n\n# about flash\n[flash]\nb = 2\n",
			do:     setKey("core", "c", "3"),
			after:  "[core]\na = 1 # one\nc = \"3\"\n\n# about flash\n[flash]\nb = 2\n",
		},
		{
			name:   "new key in an empty table",
			before: "[core]\n\n[flash]\nb = 2\n",
			do:     setKey("core", "c", "3"),
			after:  "[core]\nc = \"3\"\n\n[flash]\nb = 2\n",
		},
		{
			name:   "new namespace goes to the end after a blank line",
			before: "[core]\na = 1\n# trailing comment\n",
			do:     setKey("Example", "name", "n"),
			after:  "[core]\na = 1\n# trailing comment\n\n[example]\nname = \"n\"\n",
		},
		{
			name:   "new dotted namespace",
			before: "[core]\na = 1\n",
			do:     setKey("mytool.sub", "k", "v"),
			after:  "[core]\na = 1\n\n[mytool.sub]\nk = \"v\"\n",
		},
		{
			name:   "no trailing newline at end of file",
			before: "[core]\na = 1",
			do:     setKey("core", "b", "2"),
			after:  "[core]\na = 1\nb = \"2\"\n",
		},
		{
			name:   "no trailing newline, new namespace",
			before: "[core]\na = 1",
			do:     setKey("x", "b", "2"),
			after:  "[core]\na = 1\n\n[x]\nb = \"2\"\n",
		},
		{
			name:   "empty file",
			before: "",
			do:     setKey("core", "b", "2"),
			after:  "[core]\nb = \"2\"\n",
		},
		{
			name:   "comment-only file",
			before: "# just a comment\n",
			do:     setKey("core", "b", "2"),
			after:  "# just a comment\n\n[core]\nb = \"2\"\n",
		},
		{
			name:   "CRLF file keeps its line endings",
			before: "[core]\r\na = 1 # c\r\n\r\n[flash]\r\nb = 2\r\n",
			do:     setKey("core", "n", "v"),
			after:  "[core]\r\na = 1 # c\r\nn = \"v\"\r\n\r\n[flash]\r\nb = 2\r\n",
		},
		{
			name:   "CRLF new namespace",
			before: "[core]\r\na = 1\r\n",
			do:     setKey("x", "n", "v"),
			after:  "[core]\r\na = 1\r\n\r\n[x]\r\nn = \"v\"\r\n",
		},
		{
			name:   "new list uses one item per line",
			before: "[core]\na = 1\n",
			do:     setKey("core", "l", []string{"a", "b"}),
			after:  "[core]\na = 1\nl = [\n  \"a\",\n  \"b\",\n]\n",
		},
		{
			name:   "sub-table after the namespace table is not disturbed",
			before: "[core]\na = 1\n[core.sub]\nz = 1\n",
			do:     setKey("core", "b", "2"),
			after:  "[core]\na = 1\nb = \"2\"\n[core.sub]\nz = 1\n",
		},
	})
}

func TestEdit_Lists(t *testing.T) {
	runEditCases(t, []editCase{
		{
			name:   "append to single-line list",
			before: "[core]\nl = [\"a\", \"b\"] # note\n",
			do:     listOp("core", "l", w_slconf.ListAppend, "c"),
			after:  "[core]\nl = [\"a\", \"b\", \"c\"] # note\n",
		},
		{
			name:   "prepend to single-line list",
			before: "[core]\nl = [\"a\", \"b\"] # note\n",
			do:     listOp("core", "l", w_slconf.ListPrepend, "z"),
			after:  "[core]\nl = [\"z\", \"a\", \"b\"] # note\n",
		},
		{
			name:   "append to multi-line list with comments",
			before: "[core]\nl = [\n  \"a\", # first\n  # between\n  \"b\" # last\n] # tail\n",
			do:     listOp("core", "l", w_slconf.ListAppend, "c"),
			after:  "[core]\nl = [\n  \"a\", # first\n  # between\n  \"b\", # last\n  \"c\",\n] # tail\n",
		},
		{
			name:   "prepend to multi-line list with comments",
			before: "[core]\nl = [\n  # head\n  \"a\", # first\n  \"b\",\n]\n",
			do:     listOp("core", "l", w_slconf.ListPrepend, "z"),
			after:  "[core]\nl = [\n  # head\n  \"z\",\n  \"a\", # first\n  \"b\",\n]\n",
		},
		{
			name:   "add unique skips existing and appends new",
			before: "[core]\nl = [\n  \"a\",\n  \"b\",\n]\n",
			do:     listOp("core", "l", w_slconf.ListAddUnique, "b", "c"),
			after:  "[core]\nl = [\n  \"a\",\n  \"b\",\n  \"c\",\n]\n",
		},
		{
			name:   "remove from single-line list",
			before: "[core]\nl = [\"a\", \"b\", \"c\"] # note\n",
			do:     listOp("core", "l", w_slconf.ListRemove, "b"),
			after:  "[core]\nl = [\"a\", \"c\"] # note\n",
		},
		{
			name:   "remove last item of single-line list",
			before: "[core]\nl = [\"a\", \"b\"]\n",
			do:     listOp("core", "l", w_slconf.ListRemove, "b"),
			after:  "[core]\nl = [\"a\"]\n",
		},
		{
			name:   "remove from multi-line list drops the line",
			before: "[core]\nl = [\n  \"a\",\n  \"b\",\n  \"c\",\n]\n",
			do:     listOp("core", "l", w_slconf.ListRemove, "b"),
			after:  "[core]\nl = [\n  \"a\",\n  \"c\",\n]\n",
		},
		{
			name:   "removed item's comment is kept as a full-line comment",
			before: "[core]\nl = [\n  \"a\", # about a\n  \"b\", # about b\n]\n",
			do:     listOp("core", "l", w_slconf.ListRemove, "a"),
			after:  "[core]\nl = [\n  # about a\n  \"b\", # about b\n]\n",
		},
		{
			name:   "remove the last item of a multi-line list without a trailing comma",
			before: "[core]\nl = [\n  \"a\",\n  \"b\"\n]\n",
			do:     listOp("core", "l", w_slconf.ListRemove, "b"),
			after:  "[core]\nl = [\n  \"a\",\n]\n",
		},
		{
			name:   "set on a commented multi-line array keeps its comments above the key",
			before: "[core]\nl = [\n  \"a\", # about a\n  \"b\",\n]\n",
			do:     listOp("core", "l", w_slconf.ListSet, "x", "y"),
			after:  "[core]\n# about a\nl = [\n  \"x\",\n  \"y\",\n]\n",
		},
		{
			name:   "set on a single-line list",
			before: "[core]\nl = [\"a\"] # c\n",
			do:     listOp("core", "l", w_slconf.ListSet, "x", "y"),
			after:  "[core]\nl = [ \"x\", \"y\" ] # c\n",
		},
		{
			name:   "list created in an existing table",
			before: "[core]\nn = 1\n",
			do:     listOp("core", "l", w_slconf.ListAppend, "a"),
			after:  "[core]\nn = 1\nl = [\n  \"a\",\n]\n",
		},
		{
			name:   "list under a prepend namespace",
			before: "include = [\"a.slconf\"]\n\n[core]\nx = 1\n",
			do:     listOp("prepend.core", "l", w_slconf.ListAppend, "p"),
			after:  "include = [\"a.slconf\"]\n\n[core]\nx = 1\n\n[prepend.core]\nl = [\n  \"p\",\n]\n",
		},
	})
}

func TestEdit_NoOpLeavesFileUntouched(t *testing.T) {
	dir := t.TempDir()
	src := "# c\n[core]\nname = \"x\" # keep\nl = [\n  \"a\", # a\n]\n"
	path := writeConf(t, dir, "user.slconf", src)
	old := time0(t, path)

	if err := w_slconf.UpdateUserKey(path, "core", "name", "x"); err != nil {
		t.Fatal(err)
	}
	if err := w_slconf.UpdateUserList(path, "core", "l", w_slconf.ListAddUnique, "a"); err != nil {
		t.Fatal(err)
	}
	if err := w_slconf.UpdateUserList(path, "core", "l", w_slconf.ListRemove, "missing"); err != nil {
		t.Fatal(err)
	}
	if got := readText(t, path); got != src {
		t.Fatalf("file changed: %q", got)
	}
	if time0(t, path) != old {
		t.Fatal("file was rewritten")
	}
	// A no-op never creates a missing file for a remove.
	missing := filepath.Join(dir, "none.slconf")
	if err := w_slconf.UpdateUserList(missing, "core", "l", w_slconf.ListRemove, "a"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(missing); err == nil {
		t.Fatal("remove on a missing file must not create it")
	}
}

func time0(t *testing.T, path string) int64 {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	return info.ModTime().UnixNano()
}

func TestEdit_UnsupportedLayoutsAreRefusedAndUntouched(t *testing.T) {
	cases := []struct{ name, src, ns string }{
		{"inline table", "core = { x = 1 }\n", "core"},
		{"dotted key at root", "core.x = 1\n", "core"},
		{"dotted key one level down", "[mytool]\nsub.x = 1\n", "mytool.sub"},
		{"array of tables", "[[core]]\nx = 1\n", "core"},
		{"inside array of tables", "[[core.items]]\nx = 1\n", "core.items"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := writeConf(t, t.TempDir(), "user.slconf", tc.src)
			err := w_slconf.UpdateUserKey(path, tc.ns, "y", "z")
			if err == nil {
				t.Fatal("expected an error")
			}
			if got := readText(t, path); got != tc.src {
				t.Fatalf("file changed: %q", got)
			}
		})
	}

	t.Run("dotted key for the requested key", func(t *testing.T) {
		src := "[core]\nhw.x = 1\n"
		path := writeConf(t, t.TempDir(), "user.slconf", src)
		if err := w_slconf.UpdateUserValue(path, "core", "hw", "z"); err == nil {
			t.Fatal("expected an error")
		}
		if readText(t, path) != src {
			t.Fatal("file changed")
		}
	})
	t.Run("requested key is a table", func(t *testing.T) {
		src := "[core]\n[core.sub]\nx = 1\n"
		path := writeConf(t, t.TempDir(), "user.slconf", src)
		if err := w_slconf.UpdateUserValue(path, "core", "sub", "z"); err == nil {
			t.Fatal("expected an error")
		}
		if readText(t, path) != src {
			t.Fatal("file changed")
		}
	})
	t.Run("invalid TOML", func(t *testing.T) {
		src := "[core\nx = 1\n"
		path := writeConf(t, t.TempDir(), "user.slconf", src)
		if err := w_slconf.UpdateUserKey(path, "core", "y", "z"); !errors.Is(err, w_slconf.ErrParse) {
			t.Fatalf("err=%v", err)
		}
		if readText(t, path) != src {
			t.Fatal("file changed")
		}
	})
	t.Run("empty namespace", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "user.slconf")
		for _, ns := range []string{"", ".", "a..b"} {
			if err := w_slconf.UpdateUserKey(path, ns, "y", "z"); err == nil {
				t.Fatalf("namespace %q accepted", ns)
			}
		}
		if _, err := os.Stat(path); err == nil {
			t.Fatal("file created for an invalid namespace")
		}
	})
}

func TestEdit_MissingFileIsCreated(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "user.slconf")
	if err := w_slconf.UpdateUserKey(path, "core", "x", "1"); err != nil {
		t.Fatal(err)
	}
	if got := readText(t, path); got != "[core]\nx = \"1\"\n" {
		t.Fatalf("%q", got)
	}
}

func TestEdit_SetMissingKeysOnlyAppends(t *testing.T) {
	src := "# header\n[core]\nboard = \"set\" # chosen\n\n# flash settings\n[flash]\nf = 1\n"
	path := writeConf(t, t.TempDir(), "user.slconf", src)
	written, err := w_slconf.SetMissingKeys(path, "core", map[string]string{
		"board": "ignored", "part": "efr32", "empty": "", "a": "1",
	})
	if err != nil {
		t.Fatal(err)
	}
	assertStrings(t, written, []string{"a", "part"})
	want := "# header\n[core]\nboard = \"set\" # chosen\na = \"1\"\npart = \"efr32\"\n\n# flash settings\n[flash]\nf = 1\n"
	if got := readText(t, path); got != want {
		t.Fatalf("got %q", got)
	}

	// Nothing to add: byte-identical.
	written, err = w_slconf.SetMissingKeys(path, "core", map[string]string{"board": "x", "a": "y"})
	if err != nil || written != nil || readText(t, path) != want {
		t.Fatalf("written=%v err=%v", written, err)
	}
}

func TestEdit_DoesNotBleedCommentsToNewKeys(t *testing.T) {
	path := writeConf(t, t.TempDir(), "user.slconf", "[core]\na = \"same\" # about a\n")
	if err := w_slconf.UpdateUserKey(path, "core", "b", "same"); err != nil {
		t.Fatal(err)
	}
	if got := readText(t, path); got != "[core]\na = \"same\" # about a\nb = \"same\"\n" {
		t.Fatalf("got %q", got)
	}
}

func TestEdit_FailingFSNeverLeavesPartialFile(t *testing.T) {
	for _, op := range []string{"WriteFile", "Rename"} {
		t.Run(op, func(t *testing.T) {
			src := "[core]\na = 1 # keep\n"
			path := writeConf(t, t.TempDir(), "user.slconf", src)
			h := w_slconf.New(w_slconf.Options{FS: failFS{fail: map[string]error{op: errBoom}}})
			if err := h.UpdateUserKey(path, "core", "b", "2"); !errors.Is(err, errBoom) {
				t.Fatalf("err=%v", err)
			}
			if readText(t, path) != src {
				t.Fatal("original file damaged")
			}
			entries, _ := os.ReadDir(filepath.Dir(path))
			for _, e := range entries {
				if strings.HasSuffix(e.Name(), ".tmp") {
					t.Fatalf("temp file left behind: %s", e.Name())
				}
			}
		})
	}
}
