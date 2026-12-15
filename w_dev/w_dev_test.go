// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_dev

import (
	"archive/zip"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SiliconLabsSoftware/util-go/w_pkg"
)

func TestGetLocalPath(t *testing.T) {
	got, err := GetLocalPath("rel/file")
	if err != nil {
		t.Fatal(err)
	}
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if got != path.Join(wd, "rel/file") {
		t.Fatalf("GetLocalPath() = %q", got)
	}
}

func TestCreateZipFileOutOfExecutable(t *testing.T) {
	dir := t.TempDir()
	binPath := filepath.Join(dir, "tool")
	if err := os.WriteFile(binPath, []byte("binary-bytes"), 0755); err != nil {
		t.Fatal(err)
	}

	zipPath, err := CreateZipFileOutOfExecutable(Executable{
		Os:         "linux",
		Arch:       "amd64",
		BinaryFile: binPath,
	}, "tool", "1.2.3")
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(zipPath) != "tool-1.2.3-linux-amd64.zip" {
		t.Fatalf("zip = %s", zipPath)
	}
	assertZipEntry(t, zipPath, "tool", "binary-bytes")

	winZip, err := CreateZipFileOutOfExecutable(Executable{
		Os:         "windows",
		Arch:       "arm64",
		BinaryFile: binPath,
	}, "tool", "1.2.3")
	if err != nil {
		t.Fatal(err)
	}
	assertZipEntry(t, winZip, "tool.exe", "binary-bytes")
}

func TestCreateZipFileOutOfExecutableMissingBinary(t *testing.T) {
	_, err := CreateZipFileOutOfExecutable(Executable{
		Os:         "linux",
		Arch:       "amd64",
		BinaryFile: filepath.Join(t.TempDir(), "missing"),
	}, "tool", "1.0.0")
	if err == nil {
		t.Fatal("expected error for a missing binary")
	}
}

func TestSltRecipes(t *testing.T) {
	dir := t.TempDir()
	recipes := filepath.Join(dir, "gui", "recipes")
	if err := os.MkdirAll(filepath.Join(recipes, "skipped-dir"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(recipes, "full-install.toml"), []byte("full\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(recipes, "other.toml"), []byte("other\n"), 0644); err != nil {
		t.Fatal(err)
	}
	ctx := &SltContext{sltBinaryLocation: filepath.Join(dir, "slt")}

	names, err := ctx.ListRecipeFileNames()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(names, ",") != "full-install.toml,other.toml" {
		t.Fatalf("names = %#v", names)
	}
	body, err := ctx.FetchFullInstallRecipe()
	if err != nil {
		t.Fatal(err)
	}
	if body != "full\n" {
		t.Fatalf("full-install = %q", body)
	}
	if _, err := ctx.FetchRecipe("missing"); err == nil {
		t.Fatal("expected error for a missing recipe")
	}
}

func TestSltRecipesMissingDirectory(t *testing.T) {
	ctx := &SltContext{sltBinaryLocation: filepath.Join(t.TempDir(), "slt")}
	if _, err := ctx.ListRecipeFileNames(); err == nil {
		t.Fatal("expected error for a missing recipes directory")
	}
}

func TestReadInstallInfo(t *testing.T) {
	dir := t.TempDir()
	binary := filepath.Join(dir, "slt")
	if err := os.WriteFile(binary, []byte("slt"), 0755); err != nil {
		t.Fatal(err)
	}
	ctx := &SltContext{sltBinaryLocation: binary}
	if ctx.BinaryLocation() != binary {
		t.Fatalf("BinaryLocation() = %q", ctx.BinaryLocation())
	}
	if _, err := ctx.ReadInstallInfo(); err == nil {
		t.Fatal("expected error when slt-info.json is missing")
	}

	want := SltInstallInfo{SourceURL: "https://example.test/slt.zip", UpdateSite: "daily"}
	if err := writeSltInstallInfo(dir, want); err != nil {
		t.Fatal(err)
	}
	got, err := ctx.ReadInstallInfo()
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("info = %+v", got)
	}

	if err := os.WriteFile(ctx.sltInfoFilePath(), []byte("{"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := ctx.ReadInstallInfo(); err == nil {
		t.Fatal("expected error for invalid install info JSON")
	}
}

func TestSltConfigureWritesIni(t *testing.T) {
	dir := t.TempDir()
	ctx := &SltContext{sltBinaryLocation: filepath.Join(dir, "slt")}
	if err := ctx.SltConfigure(w_pkg.SltSiteDaily); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "slt_default.ini"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "daily/update_site") {
		t.Fatalf("ini = %s", raw)
	}
}

func TestUploadDirectoryValidatesPaths(t *testing.T) {
	if err := UploadDirectory("", "repo/path"); err == nil || !strings.Contains(err.Error(), "source directory is empty") {
		t.Fatalf("empty source error = %v", err)
	}
	if err := UploadDirectory("src", ""); err == nil || !strings.Contains(err.Error(), "target directory is empty") {
		t.Fatalf("empty target error = %v", err)
	}

	dir := t.TempDir()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(wd) })

	if err := UploadDirectory("missing", "repo/path"); err == nil || !strings.Contains(err.Error(), "source directory") {
		t.Fatalf("missing source error = %v", err)
	}
	if err := os.WriteFile("file.txt", []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := UploadDirectory("file.txt", "repo/path"); err == nil || !strings.Contains(err.Error(), "not a directory") {
		t.Fatalf("file source error = %v", err)
	}
}

func assertZipEntry(t *testing.T, zipPath, name, content string) {
	t.Helper()
	r, err := zip.OpenReader(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if len(r.File) != 1 || r.File[0].Name != name {
		t.Fatalf("entries = %#v", r.File)
	}
	rc, err := r.File[0].Open()
	if err != nil {
		t.Fatal(err)
	}
	defer rc.Close()
	buf := make([]byte, len(content)+1)
	n, err := rc.Read(buf)
	if err != nil && n == 0 {
		t.Fatal(err)
	}
	if string(buf[:n]) != content {
		t.Fatalf("entry %s = %q", name, buf[:n])
	}
}
