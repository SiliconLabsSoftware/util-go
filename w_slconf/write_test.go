// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_slconf_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/SiliconLabsSoftware/util-go/w_slconf"
)

func TestMarshal_Layout(t *testing.T) {
	d := w_slconf.Data{
		"slc":     w_slconf.Data{"sdk-package-path": []any{"/a", "/b"}},
		"include": []any{"autogen/slt.slconf"},
		"core": w_slconf.Data{
			"verbose": int64(2),
			"flag":    true,
			"ratio":   1.5,
			"whole":   float64(3),
			"empty":   []any{},
			"name":    "x",
			"sub":     w_slconf.Data{"k": "v"},
		},
		"only-subtables": w_slconf.Data{"child": w_slconf.Data{"a": int64(1)}},
		"empty-table":    w_slconf.Data{},
	}
	got, err := w_slconf.Marshal(d, nil, w_slconf.WriteOptions{Header: "Generated\n# already a comment"})
	if err != nil {
		t.Fatal(err)
	}
	want := `# Generated
# already a comment
include = [
  "autogen/slt.slconf",
]

[core]
empty = []
flag = true
name = "x"
ratio = 1.5
verbose = 2
whole = 3.0

[core.sub]
k = "v"

[empty-table]

[only-subtables.child]
a = 1

[slc]
sdk-package-path = [
  "/a",
  "/b",
]
`
	if string(got) != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestMarshal_RoundTripsAwkwardStrings(t *testing.T) {
	d := w_slconf.Data{"core": w_slconf.Data{
		"win":                  `C:\Users\me\sdk`,
		"unc":                  `\\?\C:\sdk`,
		"quote":                `say "hi"`,
		"multi":                "line1\nline2\ttab",
		"uni":                  "caf\u00e9 \u2603",
		"ctl":                  "bell\x07del\x7f",
		"hash":                 "a # not a comment",
		"quoted key.with dots": "v",
	}}
	text, err := w_slconf.Marshal(d, nil, w_slconf.WriteOptions{})
	if err != nil {
		t.Fatal(err)
	}
	back, _, err := w_slconf.Parse("rt", text)
	if err != nil {
		t.Fatalf("%v\n%s", err, text)
	}
	if !reflect.DeepEqual(back, d) {
		t.Fatalf("round trip differs\n%s\n got %#v\nwant %#v", text, back, d)
	}
}

func TestMarshal_TypedValuesAndDates(t *testing.T) {
	src := "[core]\nwhen = 2026-01-02T03:04:05Z\nday = 2026-01-02\nints = [1, 2]\ninline = [{ a = 1 }]\n"
	d := parse(t, src)
	text, err := w_slconf.Marshal(d, nil, w_slconf.WriteOptions{})
	if err != nil {
		t.Fatal(err)
	}
	back, _, err := w_slconf.Parse("rt", text)
	if err != nil {
		t.Fatalf("%v\n%s", err, text)
	}
	if !reflect.DeepEqual(back, d) {
		t.Fatalf("round trip differs\n%s\n got %#v\nwant %#v", text, back, d)
	}

	// Go typed slices and maps are accepted.
	text, err = w_slconf.Marshal(w_slconf.Data{"core": map[string]any{"l": []string{"a"}, "i": 3, "m": map[string]string{"k": "v"}}}, nil, w_slconf.WriteOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(text), "l = [\n  \"a\",\n]") || !strings.Contains(string(text), "i = 3") {
		t.Fatalf("%s", text)
	}

	if _, err := w_slconf.Marshal(w_slconf.Data{"core": w_slconf.Data{"bad": struct{}{}}}, nil, w_slconf.WriteOptions{}); !errors.Is(err, w_slconf.ErrUnsupportedValue) {
		t.Fatalf("err=%v", err)
	}
	if _, err := w_slconf.Marshal(w_slconf.Data{"core": w_slconf.Data{"bad": nil}}, nil, w_slconf.WriteOptions{}); !errors.Is(err, w_slconf.ErrUnsupportedValue) {
		t.Fatalf("err=%v", err)
	}
}

func TestReadFile_CollectsComments(t *testing.T) {
	dir := t.TempDir()
	path := writeConf(t, dir, "a.slconf", `
[core]
name = "x" # the name
lit = 'C:\lit\path' # literal
tool-path = [
    "/a",   # first tool
    "C:\\win\\tool" # windows tool
    ,
    "/c"
]
no-comment = "y"
esc = "q\"uote" # has quote
`)
	_, comments, err := w_slconf.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	ck := w_slconf.CommentKey
	want := w_slconf.Comments{
		ck("core", "name", "x"):                "the name",
		ck("core", "lit", `C:\lit\path`):       "literal",
		ck("core", "tool-path", "/a"):          "first tool",
		ck("core", "tool-path", `C:\win\tool`): "windows tool",
		ck("core", "esc", `q"uote`):            "has quote",
	}
	if !reflect.DeepEqual(comments, want) {
		t.Fatalf("got %#v\nwant %#v", comments, want)
	}
}

func TestReadFile_DuplicateCommentIsLoggedAndLastWins(t *testing.T) {
	var logged []string
	h := w_slconf.New(w_slconf.Options{Logf: func(f string, a ...any) { logged = append(logged, f) }})
	_, c, err := h.Parse("t", []byte("[core]\na = [\n  \"v\", # one\n  \"v\", # two\n]\n"))
	if err != nil {
		t.Fatal(err)
	}
	if c[w_slconf.CommentKey("core", "a", "v")] != "two" || len(logged) != 1 {
		t.Fatalf("c=%v logged=%v", c, logged)
	}
}

func TestComments_MergeAndTransform(t *testing.T) {
	ck := w_slconf.CommentKey
	a := w_slconf.Comments{ck("core", "k", "x"): "one", ck("core", "k", "y"): "same"}
	conflicts := a.Merge(w_slconf.Comments{ck("core", "k", "x"): "two", ck("core", "k", "y"): "same", ck("core", "k", "z"): "new"})
	if !reflect.DeepEqual(conflicts, []string{ck("core", "k", "x")}) || a[ck("core", "k", "x")] != "two" || a[ck("core", "k", "z")] != "new" {
		t.Fatalf("a=%v conflicts=%v", a, conflicts)
	}
	b := a.Transform(strings.ToUpper)
	if b[ck("core", "k", "X")] != "two" || len(b) != 3 {
		t.Fatalf("b=%v", b)
	}
}

func TestWriteFileWithComments_RoundTrip(t *testing.T) {
	dir := t.TempDir()
	src := writeConf(t, dir, "in.slconf", `
include = ["parent.slconf"]

[core]
name = "x" # the name
tool-path = [
  "C:\\win\\tool", # windows tool
  "/b",
]
`)
	data, comments, err := w_slconf.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "nested", "out.slconf")
	if err := w_slconf.WriteFileWithComments(out, data, comments, w_slconf.WriteOptions{Header: "Generated by test"}); err != nil {
		t.Fatal(err)
	}
	text := readText(t, out)
	for _, want := range []string{
		"# Generated by test\n",
		`name = "x" # the name`,
		`"C:\\win\\tool", # windows tool`,
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("missing %q in\n%s", want, text)
		}
	}
	back, backComments, err := w_slconf.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(back, data) || !reflect.DeepEqual(backComments, comments) {
		t.Fatalf("round trip differs:\n%s", text)
	}
	if _, err := os.Stat(out + ".tmp"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatal("temp file left behind")
	}
}

func TestWriteFile_CommentsFollowValuesAfterEdit(t *testing.T) {
	dir := t.TempDir()
	src := writeConf(t, dir, "a.slconf", "[core]\ntool-path = [\n  \"/a\", # keep me\n]\n")
	data, comments, _ := w_slconf.ReadFile(src)
	if err := data.PrependList("core", "tool-path", "/new"); err != nil {
		t.Fatal(err)
	}
	if err := w_slconf.WriteFileWithComments(src, data, comments, w_slconf.WriteOptions{}); err != nil {
		t.Fatal(err)
	}
	text := readText(t, src)
	if !strings.Contains(text, "\"/new\",\n  \"/a\", # keep me") {
		t.Fatalf("%s", text)
	}
}

func TestWriteFile_FailurePaths(t *testing.T) {
	data := w_slconf.Data{"core": w_slconf.Data{"x": "1"}}
	for _, op := range []string{"MkdirAll", "WriteFile", "Rename"} {
		t.Run(op, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "sub", "out.slconf")
			h := w_slconf.New(w_slconf.Options{FS: failFS{fail: map[string]error{op: errBoom}}})
			if err := h.WriteFile(path, data); !errors.Is(err, errBoom) {
				t.Fatalf("err=%v", err)
			}
			if _, err := os.Stat(path); err == nil {
				t.Fatal("destination must not exist after a failed write")
			}
			if _, err := os.Stat(path + ".tmp"); err == nil {
				t.Fatal("temp file left behind")
			}
		})
	}
}

func TestWriteFile_FailedReplaceKeepsOldFile(t *testing.T) {
	dir := t.TempDir()
	path := writeConf(t, dir, "user.slconf", "[core]\nold = \"yes\"\n")
	h := w_slconf.New(w_slconf.Options{FS: failFS{fail: map[string]error{"Rename": errBoom}}})
	if err := h.WriteFile(path, w_slconf.Data{"core": w_slconf.Data{"new": "yes"}}); err == nil {
		t.Fatal("expected error")
	}
	if got := readText(t, path); got != "[core]\nold = \"yes\"\n" {
		t.Fatalf("old file damaged: %q", got)
	}
}

func TestUpdateUserValue(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "user.slconf")

	if err := w_slconf.UpdateUserKey(path, "core", "toolchain", "llvm"); err != nil {
		t.Fatal(err)
	}
	if err := w_slconf.UpdateUserValue(path, "Core", "verbose", int64(2)); err != nil {
		t.Fatal(err)
	}
	if err := w_slconf.UpdateUserValue(path, "flash", "binary-files", []string{"a.s37"}); err != nil {
		t.Fatal(err)
	}
	data, _, err := w_slconf.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if v, _ := data.LookupString("core", "toolchain"); v != "llvm" {
		t.Fatalf("toolchain=%q", v)
	}
	if n, _ := data.LookupInt("core", "verbose"); n != 2 {
		t.Fatalf("verbose=%d", n)
	}
	assertStrings(t, lookupList(t, data, "flash", "binary-files"), []string{"a.s37"})
}

func TestUpdateUserValue_KeepsValueComments(t *testing.T) {
	dir := t.TempDir()
	path := writeConf(t, dir, "user.slconf", "[core]\nname = \"x\" # keep\n")
	if err := w_slconf.UpdateUserKey(path, "core", "other", "y"); err != nil {
		t.Fatal(err)
	}
	if text := readText(t, path); text != "[core]\nname = \"x\" # keep\nother = \"y\"\n" {
		t.Fatalf("%q", text)
	}
}

func TestUpdateUserValue_Errors(t *testing.T) {
	dir := t.TempDir()
	bad := writeConf(t, dir, "bad.slconf", "[core\n")
	if err := w_slconf.UpdateUserKey(bad, "core", "x", "y"); !errors.Is(err, w_slconf.ErrParse) {
		t.Fatalf("err=%v", err)
	}
	notTable := writeConf(t, dir, "nt.slconf", "core = \"scalar\"\n")
	if err := w_slconf.UpdateUserKey(notTable, "core", "x", "y"); err == nil {
		t.Fatal("expected error when namespace is not a table")
	}
	h := w_slconf.New(w_slconf.Options{FS: failFS{fail: map[string]error{"Stat": errBoom}}})
	if err := h.UpdateUserKey(filepath.Join(dir, "u.slconf"), "core", "x", "y"); !errors.Is(err, errBoom) {
		t.Fatalf("err=%v", err)
	}
}

func TestUpdateUserList(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "user.slconf")
	if err := w_slconf.UpdateUserList(path, "core", "tool-path", w_slconf.ListAddUnique, "/a", "/b"); err != nil {
		t.Fatal(err)
	}
	if err := w_slconf.UpdateUserList(path, "core", "tool-path", w_slconf.ListAddUnique, "/b", "/c"); err != nil {
		t.Fatal(err)
	}
	if err := w_slconf.UpdateUserList(path, "core", "tool-path", w_slconf.ListRemove, "/a"); err != nil {
		t.Fatal(err)
	}
	data, _, _ := w_slconf.ReadFile(path)
	assertStrings(t, lookupList(t, data, "core", "tool-path"), []string{"/b", "/c"})

	writeConf(t, dir, "scalar.slconf", "[core]\nn = 1\n")
	err := w_slconf.UpdateUserList(filepath.Join(dir, "scalar.slconf"), "core", "n", w_slconf.ListAppend, "x")
	if !errors.Is(err, w_slconf.ErrNotList) {
		t.Fatalf("err=%v", err)
	}
}

func TestSetMissingKeys(t *testing.T) {
	dir := t.TempDir()
	path := writeConf(t, dir, "user.slconf", "[core]\nboard = \"set\"\n")
	written, err := w_slconf.SetMissingKeys(path, "core", map[string]string{
		"board": "ignored", "part": "efr32", "toolchain": "", "a": "1",
	})
	if err != nil {
		t.Fatal(err)
	}
	assertStrings(t, written, []string{"a", "part"})
	data, _, _ := w_slconf.ReadFile(path)
	if v, _ := data.LookupString("core", "board"); v != "set" {
		t.Fatalf("board=%q", v)
	}
	if v, _ := data.LookupString("core", "part"); v != "efr32" {
		t.Fatalf("part=%q", v)
	}
	if data.Has("core", "toolchain") {
		t.Fatal("empty value must not be written")
	}

	before := readText(t, path)
	written, err = w_slconf.SetMissingKeys(path, "core", map[string]string{"board": "x"})
	if err != nil || written != nil || readText(t, path) != before {
		t.Fatalf("written=%v err=%v", written, err)
	}
}

func TestSetMissingKeys_NeverCreatesFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "user.slconf")
	_, err := w_slconf.SetMissingKeys(path, "core", map[string]string{"a": "1"})
	if !os.IsNotExist(err) {
		t.Fatalf("err=%v", err)
	}
	if _, statErr := os.Stat(path); statErr == nil {
		t.Fatal("file was created")
	}
}

func TestSetMissingKeys_NewNamespace(t *testing.T) {
	dir := t.TempDir()
	path := writeConf(t, dir, "user.slconf", "[core]\nx = \"1\"\n")
	if _, err := w_slconf.SetMissingKeys(path, "example", map[string]string{"name": "n"}); err != nil {
		t.Fatal(err)
	}
	data, _, _ := w_slconf.ReadFile(path)
	if v, _ := data.LookupString("example", "name"); v != "n" {
		t.Fatalf("name=%q", v)
	}
}

func TestEnsureUserFile(t *testing.T) {
	root := filepath.Join(t.TempDir(), "proj")
	path, err := w_slconf.EnsureUserFile(root)
	if err != nil {
		t.Fatal(err)
	}
	if path != filepath.Join(root, "user.slconf") || readText(t, path) != "" {
		t.Fatalf("path=%s", path)
	}
	// An existing file is left alone.
	if err := os.WriteFile(path, []byte("[core]\nx = \"1\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := w_slconf.EnsureUserFile(root); err != nil {
		t.Fatal(err)
	}
	if readText(t, path) != "[core]\nx = \"1\"\n" {
		t.Fatal("existing file was overwritten")
	}
}

func TestEnsureUserFile_Errors(t *testing.T) {
	h := w_slconf.New(w_slconf.Options{FS: failFS{fail: map[string]error{"Stat": errBoom}}})
	if _, err := h.EnsureUserFile(t.TempDir()); !errors.Is(err, errBoom) {
		t.Fatalf("err=%v", err)
	}
	h = w_slconf.New(w_slconf.Options{FS: failFS{fail: map[string]error{"WriteFile": errBoom}}})
	if _, err := h.EnsureUserFile(t.TempDir()); !errors.Is(err, errBoom) {
		t.Fatalf("err=%v", err)
	}
}
