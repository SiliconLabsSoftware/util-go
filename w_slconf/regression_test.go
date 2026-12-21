// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_slconf_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"

	"github.com/SiliconLabsSoftware/util-go/w_slconf"
)

// Item 1: lookups must not stringify tables or non-string list entries.
func TestLookup_TablesAndNumbersAreNotStrings(t *testing.T) {
	d, _, err := w_slconf.Parse("t", []byte(`
[core]
n = 3
b = true
s = "x"
l = ["a", "b"]

[core.sub]
k = "v"
`))
	if err != nil {
		t.Fatal(err)
	}
	if s, ok := d.LookupString("core", "sub"); ok {
		t.Fatalf("a table read as a string: %q", s)
	}
	if l, ok := d.LookupStrings("core", "sub"); ok {
		t.Fatalf("a table read as a string list: %q", l)
	}
	if l, ok := d.LookupStrings("core", "n"); ok {
		t.Fatalf("an integer read as a string list: %q", l)
	}
	if l, ok := d.LookupStrings("core", "b"); ok {
		t.Fatalf("a bool read as a string list: %q", l)
	}
	// Scalars still format as strings for LookupString, as documented.
	if s, ok := d.LookupString("core", "n"); !ok || s != "3" {
		t.Fatalf("n = %q, %v", s, ok)
	}
	if l, ok := d.LookupStrings("core", "s"); !ok || len(l) != 1 || l[0] != "x" {
		t.Fatalf("s = %q, %v", l, ok)
	}
}

// Item 2: a comment belongs to one key, not to every equal string.
func TestComments_DoNotBleedToOtherKeys(t *testing.T) {
	dir := t.TempDir()
	path := writeConf(t, dir, "a.slconf", "[core]\nname = \"v\" # the name\nlist = [\n  \"v\", # item\n  \"w\",\n]\n")
	data, comments, err := w_slconf.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	// A new key that happens to hold the same string value.
	if err := data.SetList("core", "other-list", "v"); err != nil {
		t.Fatal(err)
	}
	data["core"].(w_slconf.Data)["other"] = "v"
	if err := w_slconf.WriteFileWithComments(path, data, comments, w_slconf.WriteOptions{}); err != nil {
		t.Fatal(err)
	}
	text := readText(t, path)
	if !strings.Contains(text, `name = "v" # the name`) {
		t.Fatalf("lost the name comment:\n%s", text)
	}
	if !strings.Contains(text, `"v", # item`) {
		t.Fatalf("lost the item comment:\n%s", text)
	}
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(line, "other =") && strings.Contains(line, "#") {
			t.Fatalf("comment bled onto another key: %q\n%s", line, text)
		}
	}
	if strings.Count(text, "# the name") != 1 || strings.Count(text, "# item") != 1 {
		t.Fatalf("a comment was duplicated:\n%s", text)
	}
}

// recordFS records the files written, so tests can see the temporary names.
type recordFS struct {
	w_slconf.OSFS
	mu     sync.Mutex
	writes []string
}

func (r *recordFS) WriteFile(name string, data []byte, perm fs.FileMode) error {
	r.mu.Lock()
	r.writes = append(r.writes, name)
	r.mu.Unlock()
	return r.OSFS.WriteFile(name, data, perm)
}

// Item 3: temporary files are unique per write.
func TestWriteFile_TemporaryNamesAreUnique(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.slconf")
	rec := &recordFS{}
	h := w_slconf.New(w_slconf.Options{FS: rec})
	for i := 0; i < 3; i++ {
		if err := h.WriteFile(path, w_slconf.Data{"core": w_slconf.Data{"k": "v"}}); err != nil {
			t.Fatal(err)
		}
	}
	seen := map[string]bool{}
	realDir, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range rec.writes {
		if name == path+".tmp" {
			t.Fatalf("fixed temporary name %q", name)
		}
		if d := filepath.Dir(name); d != realDir && d != dir {
			t.Fatalf("temporary file %q is not beside the target", name)
		}
		if seen[name] {
			t.Fatalf("temporary name %q reused", name)
		}
		seen[name] = true
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		t.Fatalf("leftover files: %v", entries)
	}
}

func TestWriteFile_KeepsFileMode(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX permissions")
	}
	dir := t.TempDir()
	path := writeConf(t, dir, "a.slconf", "[core]\nk = \"v\"\n")
	if err := os.Chmod(path, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := w_slconf.WriteFile(path, w_slconf.Data{"core": w_slconf.Data{"k": "w"}}); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("mode = %v, want 0600", info.Mode().Perm())
	}
}

func TestWriteFile_WritesThroughSymlink(t *testing.T) {
	dir := t.TempDir()
	target := writeConf(t, dir, "real/user.slconf", "[core]\nk = \"v\"\n")
	link := filepath.Join(dir, "user.slconf")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if err := w_slconf.WriteFile(link, w_slconf.Data{"core": w_slconf.Data{"k": "w"}}); err != nil {
		t.Fatal(err)
	}
	info, err := os.Lstat(link)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode()&os.ModeSymlink == 0 {
		t.Fatal("the symlink was replaced by a regular file")
	}
	if !strings.Contains(readText(t, target), `k = "w"`) {
		t.Fatalf("target not updated:\n%s", readText(t, target))
	}
}

// Item 4: list operations.
func TestListOps_SetReplacesAnyValue(t *testing.T) {
	d := w_slconf.Data{"core": w_slconf.Data{"n": int64(3), "t": w_slconf.Data{"a": "b"}}}
	if err := d.SetList("core", "n", "x", "y"); err != nil {
		t.Fatalf("SetList over an integer: %v", err)
	}
	if err := d.SetList("core", "t", "z"); err != nil {
		t.Fatalf("SetList over a table: %v", err)
	}
	assertStrings(t, lookupList(t, d, "core", "n"), []string{"x", "y"})
	assertStrings(t, lookupList(t, d, "core", "t"), []string{"z"})
}

func TestListOps_RemoveDoesNotRetypeUnchangedValues(t *testing.T) {
	d := w_slconf.Data{"core": w_slconf.Data{"s": "a"}}
	if err := d.RemoveFromList("core", "s", "other"); err != nil {
		t.Fatal(err)
	}
	if v, _ := d.Lookup("core", "s"); v != "a" {
		t.Fatalf("string value changed to %#v", v)
	}
	if err := d.RemoveFromList("core", "s", "a"); err != nil {
		t.Fatal(err)
	}
	v, _ := d.Lookup("core", "s")
	if l, ok := v.([]any); !ok || len(l) != 0 {
		t.Fatalf("after removing the only item: %#v", v)
	}
}

func TestListOps_NoValuesDoNotCreateKeys(t *testing.T) {
	d := w_slconf.Data{}
	for name, f := range map[string]func(string, string, ...string) error{
		"append": d.AppendList, "prepend": d.PrependList, "unique": d.AddUnique,
	} {
		if err := f("core", "k", []string{}...); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
	}
	if len(d) != 0 {
		t.Fatalf("empty operations created %v", d)
	}
	// An explicit empty Set is a real request to clear the list.
	if err := d.SetList("core", "k"); err != nil {
		t.Fatal(err)
	}
	if v, ok := d.Lookup("core", "k"); !ok {
		t.Fatalf("SetList with no values must create an empty list: %v", v)
	}
}

// Item 5: EnsureInclude must not produce invalid files.
func TestEnsureInclude_QuotedKeyIsFound(t *testing.T) {
	dir := t.TempDir()
	path := writeConf(t, dir, "a.slconf", "\"include\" = [\"a.slconf\"]\n\n[core]\nk = \"v\"\n")
	changed, err := w_slconf.EnsureInclude(path, "b.slconf", "")
	if err != nil || !changed {
		t.Fatalf("changed=%v err=%v", changed, err)
	}
	d, _, err := w_slconf.ReadFile(path)
	if err != nil {
		t.Fatalf("result does not parse: %v\n%s", err, readText(t, path))
	}
	assertStrings(t, lookupList(t, w_slconf.Data{"x": d}, "x", "include"), []string{"a.slconf", "b.slconf"})
}

func TestEnsureInclude_KeepsTableCommentWithItsTable(t *testing.T) {
	dir := t.TempDir()
	path := writeConf(t, dir, "a.slconf", "name = \"x\"\n\n# core settings\n[core]\nk = \"v\"\n")
	if _, err := w_slconf.EnsureInclude(path, "b.slconf", ""); err != nil {
		t.Fatal(err)
	}
	want := "name = \"x\"\n\ninclude = [\n  \"b.slconf\"\n]\n\n# core settings\n[core]\nk = \"v\"\n"
	if got := readText(t, path); got != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}
}

func TestEnsureInclude_InvalidResultIsNotWritten(t *testing.T) {
	dir := t.TempDir()
	// "include.x" makes include a table, so adding an include array is invalid.
	body := "include.x = 1\n\n[core]\nk = \"v\"\n"
	path := writeConf(t, dir, "a.slconf", body)
	if _, err := w_slconf.EnsureInclude(path, "b.slconf", ""); err == nil {
		t.Fatal("expected an error")
	}
	if got := readText(t, path); got != body {
		t.Fatalf("file changed:\n%s", got)
	}
}
