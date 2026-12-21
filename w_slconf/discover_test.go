// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_slconf_test

import (
	"errors"
	"io/fs"
	"path/filepath"
	"testing"

	"github.com/SiliconLabsSoftware/util-go/w_slconf"
)

func twoConfs(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	writeConf(t, dir, "a.slconf", "[core]\nx = \"1\"\n")
	writeConf(t, dir, "b.slconf", "[core]\nx = \"2\"\n")
	return dir
}

func TestDiscover_MultipleFails(t *testing.T) {
	dir := twoConfs(t)
	if _, err := w_slconf.Discover(dir, "", false); !errors.Is(err, w_slconf.ErrMultipleSlconf) {
		t.Fatalf("err=%v", err)
	}
	if _, err := w_slconf.Discover("", dir, false); !errors.Is(err, w_slconf.ErrMultipleSlconf) {
		t.Fatalf("explicit dir: err=%v", err)
	}
}

func TestDiscover_NoneFails(t *testing.T) {
	if _, err := w_slconf.Discover(t.TempDir(), "", false); !errors.Is(err, w_slconf.ErrNoSlconf) {
		t.Fatalf("err=%v", err)
	}
}

func TestDiscover_DirectoryWithOne(t *testing.T) {
	dir := t.TempDir()
	path := writeConf(t, dir, "user.slconf", "[core]\nx = \"1\"\n")
	writeConf(t, dir, "notes.txt", "ignored")
	writeConf(t, dir, "sub/other.slconf", "ignored")
	for _, args := range [][2]string{{dir, ""}, {"", dir}} {
		found, err := w_slconf.Discover(args[0], args[1], false)
		if err != nil {
			t.Fatal(err)
		}
		if found != path {
			t.Fatalf("discovered=%s want %s", found, path)
		}
	}
}

func TestDiscover_ExtensionIsCaseInsensitive(t *testing.T) {
	dir := t.TempDir()
	path := writeConf(t, dir, "USER.SLCONF", "")
	found, err := w_slconf.Discover(dir, "", false)
	if err != nil || found != path {
		t.Fatalf("found=%q err=%v", found, err)
	}
}

func TestDiscover_ExplicitFile(t *testing.T) {
	dir := twoConfs(t)
	path := filepath.Join(dir, "a.slconf")
	found, err := w_slconf.Discover(dir, path, false)
	if err != nil {
		t.Fatal(err)
	}
	if found != path {
		t.Fatalf("discovered=%s want %s", found, path)
	}
}

func TestDiscover_ExplicitMissing(t *testing.T) {
	_, err := w_slconf.Discover("", filepath.Join(t.TempDir(), "nope.slconf"), false)
	if !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("err=%v", err)
	}
}

func TestDiscover_SkipRequiresSlconf(t *testing.T) {
	dir := t.TempDir()
	path := writeConf(t, dir, "user.slconf", "")
	for _, explicit := range []string{"", path} {
		if _, err := w_slconf.Discover(dir, explicit, true); !errors.Is(err, w_slconf.ErrNoSlconf) {
			t.Fatalf("explicit=%q err=%v", explicit, err)
		}
	}
}

func TestDiscoverOptional(t *testing.T) {
	t.Run("none is ok", func(t *testing.T) {
		found, err := w_slconf.DiscoverOptional(t.TempDir(), "", false)
		if err != nil || found != "" {
			t.Fatalf("found=%q err=%v", found, err)
		}
	})
	t.Run("multiple fails", func(t *testing.T) {
		if _, err := w_slconf.DiscoverOptional(twoConfs(t), "", false); !errors.Is(err, w_slconf.ErrMultipleSlconf) {
			t.Fatalf("err=%v", err)
		}
	})
	t.Run("one file", func(t *testing.T) {
		dir := t.TempDir()
		path := writeConf(t, dir, "user.slconf", "")
		found, err := w_slconf.DiscoverOptional(dir, "", false)
		if err != nil || found != path {
			t.Fatalf("found=%q err=%v", found, err)
		}
	})
	t.Run("skip ignores folder", func(t *testing.T) {
		found, err := w_slconf.DiscoverOptional(twoConfs(t), "", true)
		if err != nil || found != "" {
			t.Fatalf("found=%q err=%v", found, err)
		}
	})
	t.Run("skip rejects explicit path", func(t *testing.T) {
		dir := t.TempDir()
		path := writeConf(t, dir, "user.slconf", "")
		if _, err := w_slconf.DiscoverOptional(dir, path, true); !errors.Is(err, w_slconf.ErrConflictingOptions) {
			t.Fatalf("err=%v", err)
		}
	})
}

func TestDiscover_FailingFS(t *testing.T) {
	h := w_slconf.New(w_slconf.Options{FS: failFS{fail: map[string]error{"ReadDir": errBoom}}})
	if _, err := h.Discover(t.TempDir(), "", false); !errors.Is(err, errBoom) {
		t.Fatalf("err=%v", err)
	}
}
