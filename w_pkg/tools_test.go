// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_pkg

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadToolsJson(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "tools.json")
	content := `{
  "commander": [
    {
      "version": "1.2.3",
      "path": "/opt/commander"
    }
  ],
  "slt-cli": [
    {
      "version": "0.0.1",
      "path": "/usr/bin/slt",
      "type": "system"
    }
  ]
}
`
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	tools, err := ReadToolsJson(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(tools) != 2 {
		t.Fatalf("len(tools) = %d", len(tools))
	}
	commander := tools["commander"]
	if len(commander) != 1 || commander[0].Version != "1.2.3" || commander[0].Path != "/opt/commander" {
		t.Fatalf("unexpected commander entries: %+v", commander)
	}
	slt := tools["slt-cli"]
	if len(slt) != 1 || slt[0].Type != "system" {
		t.Fatalf("unexpected slt-cli entries: %+v", slt)
	}
}

func TestReadToolsJsonMissing(t *testing.T) {
	tools, err := ReadToolsJson(filepath.Join(t.TempDir(), "missing-tools.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(tools) != 0 {
		t.Fatalf("expected empty map, got %+v", tools)
	}
}

func TestReadToolsJsonCorrupt(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tools.json")
	if err := os.WriteFile(path, []byte("{not-json"), 0644); err != nil {
		t.Fatal(err)
	}
	_, err := ReadToolsJson(path)
	if err == nil {
		t.Fatal("expected parse error")
	}
}

func TestLocateToolsPackagePath(t *testing.T) {
	// LocateToolsPackagePath only returns paths that exist on disk.
	commanderDir := filepath.Join(t.TempDir(), "commander")
	if err := os.MkdirAll(commanderDir, 0755); err != nil {
		t.Fatal(err)
	}
	tools := ToolsPackagesMap{
		"commander": {
			{Version: "1.0.0", Path: ""},
			{Version: "1.2.3", Path: commanderDir},
		},
	}
	got, err := LocateToolsPackagePath(tools, "commander")
	if err != nil {
		t.Fatal(err)
	}
	if got != commanderDir {
		t.Fatalf("got %q", got)
	}
	_, err = LocateToolsPackagePath(tools, "missing")
	if err == nil {
		t.Fatal("expected missing package error")
	}
	_, err = LocateToolsPackagePath(ToolsPackagesMap{"empty": {{Version: "1"}}}, "empty")
	if err == nil {
		t.Fatal("expected empty path error")
	}
}

func TestToolsPackageEqual(t *testing.T) {
	a := ToolsPackage{Id: "x", Version: "1", Path: "/p", Type: "system"}
	b := ToolsPackage{Id: "x", Version: "1", Path: "/p", Type: "system"}
	if !a.Equal(b) {
		t.Fatal("expected equal")
	}
	b.Path = "/other"
	if a.Equal(b) {
		t.Fatal("expected not equal")
	}
}

func TestPrintToolsJson(t *testing.T) {
	tools := ToolsPackagesMap{
		"zebra": {{Version: "9.0.0", Path: "/z"}},
		"alpha": {{Version: "1.0.0", Path: "/a", Type: "system"}},
	}
	path := "/tmp/example/tools.json"

	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w
	printErr := PrintToolsJson(tools, path, true)
	w.Close()
	os.Stdout = old
	if printErr != nil {
		t.Fatal(printErr)
	}
	var buf bytes.Buffer
	if _, err := io.Copy(&buf, r); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if !strings.Contains(out, "Locally installed tools.json: "+path+", contains 2 packages") {
		t.Fatalf("missing header:\n%s", out)
	}
	alphaAt := strings.Index(out, "alpha 1.0.0 [system]")
	zebraAt := strings.Index(out, "zebra 9.0.0")
	if alphaAt < 0 || zebraAt < 0 || alphaAt > zebraAt {
		t.Fatalf("expected sorted package lines:\n%s", out)
	}
	if !strings.Contains(out, "/a") || !strings.Contains(out, "/z") {
		t.Fatalf("missing paths in output:\n%s", out)
	}
}

func TestPrintToolsJsonJSON(t *testing.T) {
	tools := ToolsPackagesMap{
		"zebra": {{Version: "9.0.0", Path: "/z"}},
		"alpha": {{Version: "1.0.0", Path: "/a", Type: "system"}},
	}

	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w
	printErr := PrintToolsJsonJSON(tools)
	w.Close()
	os.Stdout = old
	if printErr != nil {
		t.Fatal(printErr)
	}
	var buf bytes.Buffer
	if _, err := io.Copy(&buf, r); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	alphaAt := strings.Index(out, `"alpha"`)
	zebraAt := strings.Index(out, `"zebra"`)
	if alphaAt < 0 || zebraAt < 0 || alphaAt > zebraAt {
		t.Fatalf("expected sorted keys in output:\n%s", out)
	}
	if !strings.Contains(out, `"version": "1.0.0"`) {
		t.Fatalf("missing version in output:\n%s", out)
	}
}

func TestDefaultToolsJsonFile(t *testing.T) {
	path := DefaultToolsJsonFile()
	if !strings.HasSuffix(path, filepath.Join(".silabs", "tools.json")) {
		t.Fatalf("unexpected default path: %q", path)
	}
}
