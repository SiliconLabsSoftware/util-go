// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_pkg

import (
	"testing"
)

func TestInitConfiguration(t *testing.T) {
	t.Cleanup(func() { InitPaths(nil) })

	err := InitConfiguration([]byte(`{"paths":{"wingDistroUrl":"https://example.test/distro.json"},"llm_hosts":[]}`))
	if err != nil {
		t.Fatal(err)
	}
	if got := GetRootDistroUrl(); got != "https://example.test/distro.json" {
		t.Fatalf("GetRootDistroUrl() = %q", got)
	}
}

func TestInitConfigurationEmpty(t *testing.T) {
	t.Cleanup(func() { InitPaths(nil) })
	InitPaths(map[string]string{"wingDistroUrl": "https://example.test/stale.json"})

	if err := InitConfiguration(nil); err != nil {
		t.Fatal(err)
	}
	if got := GetRootDistroUrl(); got != "" {
		t.Fatalf("GetRootDistroUrl() = %q, want empty", got)
	}
}

func TestInitRawConfiguration(t *testing.T) {
	t.Cleanup(func() { InitPaths(nil) })

	if err := InitRawConfiguration([]byte(`{"wingDistroUrl":"https://example.test/raw.json"}`)); err != nil {
		t.Fatal(err)
	}
	if got := GetRootDistroUrl(); got != "https://example.test/raw.json" {
		t.Fatalf("GetRootDistroUrl() = %q", got)
	}
}
