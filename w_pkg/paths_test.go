/*
Copyright © 2026 Silicon Labs
*/

package w_pkg

import "testing"

func TestInitPaths(t *testing.T) {
	savedPaths := pathValues
	savedRoot := rootDistroUrl
	t.Cleanup(func() {
		pathValues = savedPaths
		rootDistroUrl = savedRoot
	})

	caller := map[string]string{
		"wingDistroUrl":  "http://example.test/wing/distro.json",
		"studioSiteRoot": "http://example.test/studio/",
	}
	InitPaths(caller)
	caller["wingDistroUrl"] = "http://example.test/mutated"

	if got := GetRootDistroUrl(); got != "http://example.test/wing/distro.json" {
		t.Fatalf("GetRootDistroUrl() = %q", got)
	}
	if got := pathValues["studioSiteRoot"]; got != "http://example.test/studio/" {
		t.Fatalf("studioSiteRoot = %q", got)
	}
	if got := pathValues["wingDistroUrl"]; got != "http://example.test/wing/distro.json" {
		t.Fatalf("wingDistroUrl = %q", got)
	}

	InitPaths(nil)
	if GetRootDistroUrl() != "" {
		t.Fatalf("GetRootDistroUrl() = %q, want empty", GetRootDistroUrl())
	}
	if got := pathValues["studioSiteRoot"]; got != "" {
		t.Fatalf("studioSiteRoot = %q, want empty", got)
	}
}
