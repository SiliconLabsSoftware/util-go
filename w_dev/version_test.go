// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_dev

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadVersionFromDirectory(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "VERSION"), []byte("1.2.3\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	ver, err := ReadVersion(dir)
	if err != nil {
		t.Fatal(err)
	}
	if ver.String() != "1.2.3" {
		t.Fatalf("got %q", ver.String())
	}
}

func TestReadVersionFromFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "my-version.txt")
	if err := os.WriteFile(path, []byte("v9.8.7\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	ver, err := ReadVersion(path)
	if err != nil {
		t.Fatal(err)
	}
	if ver.String() != "9.8.7" {
		t.Fatalf("got %q", ver.String())
	}
}

func TestReadVersionMissing(t *testing.T) {
	if _, err := ReadVersion(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Fatal("expected error")
	}
	dir := t.TempDir()
	if _, err := ReadVersion(dir); err == nil {
		t.Fatal("expected error for directory without VERSION")
	}
}

func TestReadVersionNotSemver(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "VERSION"), []byte("not-a-version\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadVersion(dir); err == nil {
		t.Fatal("expected error")
	}
}

func TestMatchesVersion(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "VERSION"), []byte("1.2.3\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	ok, err := MatchesVersion("v1.2.3", dir)
	if err != nil || !ok {
		t.Fatalf("v1.2.3 vs 1.2.3: ok=%v err=%v", ok, err)
	}
	ok, err = MatchesVersion("1.2.3", dir)
	if err != nil || !ok {
		t.Fatalf("1.2.3 vs 1.2.3: ok=%v err=%v", ok, err)
	}
	ok, err = MatchesVersion("v9.9.9", dir)
	if err != nil || ok {
		t.Fatalf("mismatch: ok=%v err=%v", ok, err)
	}
}

func TestMatchesVersionVPrefixedFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "VERSION"), []byte("v1.2.3\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	ok, err := MatchesVersion("1.2.3", dir)
	if err != nil || !ok {
		t.Fatalf("1.2.3 vs v1.2.3: ok=%v err=%v", ok, err)
	}
}

func TestMatchesVersionBadInput(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "VERSION"), []byte("1.0.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := MatchesVersion("nope", dir); err == nil {
		t.Fatal("expected error for bad version string")
	}
	if _, err := MatchesVersion("1.0.0", t.TempDir()); err == nil {
		t.Fatal("expected error for missing VERSION")
	}
}
