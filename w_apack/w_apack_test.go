// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_apack

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// Tests ported from wing-daemon test/adapter-pack.test.js:
//   - parserTests table (parseCommandLine expectations on args)
//   - "Negative groupings" test expecting an error

func TestParseCommandLine_parserTests(t *testing.T) {
	tests := []struct {
		input    string
		args     ArgMap
		opts     Options
		expected []string
	}{
		{
			input: `$(exe) b1 b2 ${x} ${y ? 1 : 2} ( --a ${a} | --b ${b} ) middle [ c:${c} | d:${d} | e:${e} ]`,
			args: ArgMap{
				"x": "vX",
				"y": false,
				"a": "valA",
				"d": "valD",
				"e": "valE",
			},
			expected: []string{"b1", "b2", "vX", "2", "--a", "valA", "middle", "d:valD"},
		},
		{
			input: `$(exe) abc ( --a ${a} | --b ${b} ) ${blip}`,
			args: ArgMap{
				"b":    "x",
				"blip": "blop",
			},
			expected: []string{"abc", "--b", "x", "blop"},
		},
		{
			input:    `$(exe) [ ${a} | ${b} ]`,
			args:     ArgMap{},
			expected: nil,
		},
		{
			input: `$(x) ${a}${b} ${c d}`,
			args: ArgMap{
				"a":   "1",
				"b":   "2",
				"c d": "3",
			},
			expected: []string{"12", "3"},
		},
		{
			input: `$(x) ${...a}${b}`,
			args: ArgMap{
				"a": []string{"1", "2", "3"},
				"b": "x",
			},
			expected: []string{"1x", "2x", "3x"},
		},
		{
			input: `$(x) ${...a}${b}`,
			args: ArgMap{
				"a": "1",
				"b": "x",
			},
			expected: []string{"1x"},
		},
		{
			input: `$(x) ${array:a}${...b}`,
			args: ArgMap{
				"a": []string{"1", "2", "3"},
				"b": []string{"x", "y", "z"},
			},
			expected: []string{"1x", "1y", "1z", "2x", "2y", "2z", "3x", "3y", "3z"},
		},
		{
			input: `$(x) a:${a} b:${b} c:${option:c}`,
			args: ArgMap{
				"a": 1,
				"b": 2,
			},
			opts:     Options{"c": {Default: "3"}},
			expected: []string{"a:1", "b:2", "c:3"},
		},
		{
			input:    `$(x) ${array:arg}`,
			args:     ArgMap{"arg": "1"},
			expected: []string{"1"},
		},
		{
			input:    `$(x) ${array:arg}`,
			args:     ArgMap{"arg": []string{"1", "2", "3"}},
			expected: []string{"1", "2", "3"},
		},
		{
			input: `$(x) ${array:a} ${...b}`,
			args: ArgMap{
				"a": []string{"1", "2", "3"},
				"b": []string{"x", "y", "z"},
			},
			expected: []string{"1", "2", "3", "x", "y", "z"},
		},
		{
			input: `$(x) ${a} ${b}`,
			args: ArgMap{
				"a": []string{"1", "2", "3"},
				"b": []string{"x", "y", "z"},
			},
			expected: []string{"1,2,3", "x,y,z"},
		},
		{
			input: `$(x) [ --as ${...a} | --bs ${...b} ]`,
			args: ArgMap{
				"a": []string{"1", "2", "3"},
				"b": []string{"x", "y", "z"},
			},
			expected: []string{"--as", "1", "2", "3"},
		},
		{
			input: `$(x) [ --as ${...a} | --bs ${...b} ]`,
			args: ArgMap{
				"b": []string{"x", "y", "z"},
			},
			expected: []string{"--bs", "x", "y", "z"},
		},
		{
			input:    `$(x) arg${a}ment`,
			args:     ArgMap{"a": "u"},
			expected: []string{"argument"},
		},
		{
			input: `$(x) arg${...a}ment`,
			args: ArgMap{
				"a": []string{"u", "a", "e"},
			},
			expected: []string{"argument", "argament", "argement"},
		},
		{
			input:    `$(x) ${ x ? haveX : notHaveX }`,
			args:     ArgMap{"x": true},
			expected: []string{"haveX"},
		},
		{
			input:    `$(x) ${ x ? haveX : notHaveX }`,
			args:     ArgMap{"y": true},
			expected: []string{"notHaveX"},
		},
		{
			input:    `$(x) ${ arg == yay ? itsAYay : notAYay }`,
			args:     ArgMap{"arg": "not yay at all!"},
			expected: []string{"notAYay"},
		},
		{
			input:    `$(x) ${ arg == yay ? itsAYay : notAYay }`,
			args:     ArgMap{"arg": "yay"},
			expected: []string{"itsAYay"},
		},
		{
			input:    `$(x) ${ arg != 2 ? notATwo : two }`,
			args:     ArgMap{"arg": "2"},
			expected: []string{"two"},
		},
		{
			input:    `$(x) ${ arg != 2 ? notATwo : two }`,
			args:     ArgMap{"arg": "1"},
			expected: []string{"notATwo"},
		},
		{
			input:    `$(x) ${json?:--json}`,
			args:     ArgMap{"json": false},
			expected: []string{"--json"},
		},
		{
			input:    `$(x) ${json?--json:}`,
			args:     ArgMap{"json": false},
			expected: nil,
		},
		{
			input:    `$(commander) adapter list [ ${json?--json:} ] more args`,
			args:     ArgMap{"json": true},
			expected: []string{"adapter", "list", "--json", "more", "args"},
		},
		{
			input:    `$(commander) adapter list [ ${json?:--json} ] more args`,
			args:     ArgMap{"json": false},
			expected: []string{"adapter", "list", "--json", "more", "args"},
		},
		{
			input:    `$(commander) adapter list [ ${json?:--json} ] more args`,
			args:     ArgMap{"json": true},
			expected: []string{"adapter", "list", "more", "args"},
		},
		{
			input:    `$(commander) adapter list ${json?:--json} more args`,
			args:     ArgMap{"json": true},
			expected: []string{"adapter", "list", "more", "args"},
		},
		{
			input:    `$(commander) adapter list ${json?:--json} more args`,
			args:     ArgMap{"json": false},
			expected: []string{"adapter", "list", "--json", "more", "args"},
		},
	}

	for i, tt := range tests {
		name := fmt.Sprintf("%03d_%s", i, shortTestName(tt.input))
		t.Run(name, func(t *testing.T) {
			_, got, err := ParseCommandLine(tt.input, tt.args, tt.opts)
			if err != nil {
				t.Fatalf("ParseCommandLine: %v", err)
			}
			if !reflect.DeepEqual(got, tt.expected) {
				t.Fatalf("args mismatch\ngot:  %#v\nwant: %#v", got, tt.expected)
			}
		})
	}
}

func TestParseCommandLine_negativeGroupings(t *testing.T) {
	_, _, err := ParseCommandLine(`$(exe) ( ${a} | ${b} )`, ArgMap{}, nil)
	if err == nil {
		t.Fatal("expected error for empty grouping choice")
	}
}

// shortTestName keeps subtest names readable (full command is still in failure output via t.Run name).
func shortTestName(input string) string {
	const max = 80
	if len(input) <= max {
		return input
	}
	return input[:max] + "…"
}

func writeMinimalApackJSON(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	content := `{"id":"test.pack","label":"Test Pack","featureLevel":"2"}`
	if err := os.WriteFile(filepath.Join(dir, apackJSONFilename), []byte(content), 0o644); err != nil {
		t.Fatalf("write apack.json: %v", err)
	}
}

func TestLoadRegisteredDirectory_success(t *testing.T) {
	dir := t.TempDir()
	writeMinimalApackJSON(t, dir)

	got := LoadRegisteredDirectory(dir)
	if got.directory != dir {
		t.Fatalf("directory: got %q want %q", got.directory, dir)
	}
	if got.state != AdapterPackLoadStateLoadSuccess {
		t.Fatalf("state: got %v want load_success", got.state)
	}
	if got.loadError != nil {
		t.Fatalf("loadError: got %v want nil", got.loadError)
	}
	if got.adapterPack == nil {
		t.Fatal("adapterPack: got nil want non-nil")
	}
	if got.adapterPack.apackId != "test.pack" {
		t.Fatalf("apackId: got %q want test.pack", got.adapterPack.apackId)
	}
}

func TestLoadRegisteredDirectory_failure(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "missing-pack")

	got := LoadRegisteredDirectory(dir)
	if got.directory != dir {
		t.Fatalf("directory: got %q want %q", got.directory, dir)
	}
	if got.state != AdapterPackLoadStateLoadFailure {
		t.Fatalf("state: got %v want load_failure", got.state)
	}
	if got.loadError == nil {
		t.Fatal("loadError: got nil want error")
	}
	if got.adapterPack != nil {
		t.Fatalf("adapterPack: got %#v want nil", got.adapterPack)
	}
}

func TestLoadRegistryFromFile_emptyAndMixed(t *testing.T) {
	tmp := t.TempDir()
	good := filepath.Join(tmp, "good")
	bad := filepath.Join(tmp, "bad")
	writeMinimalApackJSON(t, good)

	registryPath := filepath.Join(tmp, "registry.json")
	content := `[]`
	if err := os.WriteFile(registryPath, []byte(content), 0o644); err != nil {
		t.Fatalf("write empty registry: %v", err)
	}
	empty, err := loadRegistryFromFile(registryPath)
	if err != nil {
		t.Fatalf("empty registry: %v", err)
	}
	if len(empty.packs) != 0 {
		t.Fatalf("empty packs: got %d want 0", len(empty.packs))
	}

	mixed, err := json.Marshal([]string{good, bad})
	if err != nil {
		t.Fatalf("marshal mixed registry: %v", err)
	}
	if err := os.WriteFile(registryPath, mixed, 0o644); err != nil {
		t.Fatalf("write mixed registry: %v", err)
	}
	loaded, err := loadRegistryFromFile(registryPath)
	if err != nil {
		t.Fatalf("mixed registry: %v", err)
	}
	if len(loaded.packs) != 2 {
		t.Fatalf("packs: got %d want 2", len(loaded.packs))
	}
	if loaded.packs[0].state != AdapterPackLoadStateLoadSuccess {
		t.Fatalf("packs[0].state: got %v want load_success", loaded.packs[0].state)
	}
	if loaded.packs[1].state != AdapterPackLoadStateLoadFailure {
		t.Fatalf("packs[1].state: got %v want load_failure", loaded.packs[1].state)
	}
}

func TestLoadRegistryFromFile_missingAndInvalid(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "no-such-registry.json")
	loaded, err := loadRegistryFromFile(missing)
	if err != nil {
		t.Fatalf("missing file: %v", err)
	}
	if len(loaded.packs) != 0 {
		t.Fatalf("missing packs: got %d want 0", len(loaded.packs))
	}

	invalidPath := filepath.Join(t.TempDir(), "bad.json")
	if err := os.WriteFile(invalidPath, []byte(`{"not":"an array"}`), 0o644); err != nil {
		t.Fatalf("write invalid registry: %v", err)
	}
	if _, err := loadRegistryFromFile(invalidPath); err == nil {
		t.Fatal("invalid JSON: got nil error want non-nil")
	}
}

func TestRegistryDirectoryMutations(t *testing.T) {
	registryPath := filepath.Join(t.TempDir(), "registry.json")
	a := "/tmp/apack-a"
	b := "/tmp/apack-b"

	dirs, err := readRegistryDirectories(registryPath)
	if err != nil {
		t.Fatalf("list missing: %v", err)
	}
	if len(dirs) != 0 {
		t.Fatalf("list missing: got %v want []", dirs)
	}

	added, err := addRegistryDirectory(registryPath, a)
	if err != nil || !added {
		t.Fatalf("add a: added=%v err=%v want true, nil", added, err)
	}
	added, err = addRegistryDirectory(registryPath, a)
	if err != nil || added {
		t.Fatalf("add a again: added=%v err=%v want false, nil", added, err)
	}
	added, err = addRegistryDirectory(registryPath, b)
	if err != nil || !added {
		t.Fatalf("add b: added=%v err=%v want true, nil", added, err)
	}

	dirs, err = readRegistryDirectories(registryPath)
	if err != nil {
		t.Fatalf("list after adds: %v", err)
	}
	if len(dirs) != 2 || dirs[0] != a || dirs[1] != b {
		t.Fatalf("list after adds: got %v want [%q %q]", dirs, a, b)
	}

	removed, err := removeRegistryDirectory(registryPath, a)
	if err != nil || !removed {
		t.Fatalf("remove a: removed=%v err=%v want true, nil", removed, err)
	}
	removed, err = removeRegistryDirectory(registryPath, a)
	if err != nil || removed {
		t.Fatalf("remove a again: removed=%v err=%v want false, nil", removed, err)
	}

	dirs, err = readRegistryDirectories(registryPath)
	if err != nil {
		t.Fatalf("list after remove: %v", err)
	}
	if len(dirs) != 1 || dirs[0] != b {
		t.Fatalf("list after remove: got %v want [%q]", dirs, b)
	}
}

func TestWriteRegistryDirectories_createsParentDir(t *testing.T) {
	registryPath := filepath.Join(t.TempDir(), "nested", "silabs", "apack-registry.json")
	if err := writeRegistryDirectories(registryPath, []string{"/tmp/apack"}); err != nil {
		t.Fatalf("write: %v", err)
	}
	if _, err := os.Stat(filepath.Dir(registryPath)); err != nil {
		t.Fatalf("parent dir missing: %v", err)
	}
	dirs, err := readRegistryDirectories(registryPath)
	if err != nil {
		t.Fatalf("read back: %v", err)
	}
	if len(dirs) != 1 || dirs[0] != "/tmp/apack" {
		t.Fatalf("dirs: got %v want [/tmp/apack]", dirs)
	}
}

func TestRegistryFilePath(t *testing.T) {
	path, err := registryFilePath()
	if err != nil {
		t.Fatalf("registryFilePath: %v", err)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatalf("UserHomeDir: %v", err)
	}
	want := filepath.Join(home, ".silabs", "apack-registry.json")
	if path != want {
		t.Fatalf("registryFilePath: got %q want %q", path, want)
	}
}

func TestMissingRegistryDirectories_defaultForRealPath(t *testing.T) {
	path, err := registryFilePath()
	if err != nil {
		t.Fatalf("registryFilePath: %v", err)
	}
	dirs, err := missingRegistryDirectories(path)
	if err != nil {
		t.Fatalf("missingRegistryDirectories: %v", err)
	}
	want, err := defaultRegistryDirectory()
	if err != nil {
		t.Fatalf("defaultRegistryDirectory: %v", err)
	}
	if len(dirs) != 1 || dirs[0] != want {
		t.Fatalf("dirs: got %v want [%q]", dirs, want)
	}

	other := filepath.Join(t.TempDir(), "other.json")
	dirs, err = missingRegistryDirectories(other)
	if err != nil {
		t.Fatalf("missing other: %v", err)
	}
	if len(dirs) != 0 {
		t.Fatalf("other dirs: got %v want []", dirs)
	}
}

func TestMaterializeRegistryFileIfMissing(t *testing.T) {
	tmp := filepath.Join(t.TempDir(), "nested", "apack-registry.json")
	dirs := []string{"/tmp/default-archive"}

	// Non-real registry path: do not create.
	if err := materializeRegistryFileIfMissing(tmp, dirs); err != nil {
		t.Fatalf("materialize non-real: %v", err)
	}
	if _, err := os.Stat(tmp); !os.IsNotExist(err) {
		t.Fatalf("non-real path should stay missing, stat err=%v", err)
	}

	// Direct create helper behavior via write path used by materialize for real files.
	if err := writeRegistryDirectories(tmp, dirs); err != nil {
		t.Fatalf("write: %v", err)
	}
	got, err := readRegistryDirectories(tmp)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if len(got) != 1 || got[0] != dirs[0] {
		t.Fatalf("got %v want %v", got, dirs)
	}
}
