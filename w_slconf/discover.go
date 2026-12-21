// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_slconf

import (
	"fmt"
	"path/filepath"
	"strings"
)

// Discover finds the slconf file to use: explicitPath when set, otherwise the
// single *.slconf file in dir. When explicitPath is a directory it is searched
// in place of dir. Zero or several files in the searched directory is an error
// (ErrNoSlconf, ErrMultipleSlconf).
//
// skip reports that the caller was asked to ignore slconf files (a
// "--no-slconf" style option). Discover requires a file, so skip is an error
// (ErrNoSlconf).
func Discover(dir, explicitPath string, skip bool) (string, error) {
	return defaultHandler.Discover(dir, explicitPath, skip)
}

// Discover is the Handler form of Discover.
func (h *Handler) Discover(dir, explicitPath string, skip bool) (string, error) {
	if skip {
		return "", fmt.Errorf("%w: an slconf is required but discovery was skipped", ErrNoSlconf)
	}
	return h.discover(dir, explicitPath, false)
}

// DiscoverOptional is like Discover but returns ("", nil) when no .slconf file
// is found. Several files without an explicit choice still fail. skip ignores
// any .slconf in dir; skip together with explicitPath fails with
// ErrConflictingOptions.
func DiscoverOptional(dir, explicitPath string, skip bool) (string, error) {
	return defaultHandler.DiscoverOptional(dir, explicitPath, skip)
}

// DiscoverOptional is the Handler form of DiscoverOptional.
func (h *Handler) DiscoverOptional(dir, explicitPath string, skip bool) (string, error) {
	if skip && explicitPath != "" {
		return "", fmt.Errorf("%w: skipping slconf discovery and naming an explicit file cannot be combined", ErrConflictingOptions)
	}
	if skip {
		return "", nil
	}
	return h.discover(dir, explicitPath, true)
}

func (h *Handler) discover(dir, explicitPath string, optional bool) (string, error) {
	if explicitPath == "" {
		return h.findInDir(dir, optional)
	}
	abs, err := filepath.Abs(explicitPath)
	if err != nil {
		return "", err
	}
	info, err := h.fs.Stat(abs)
	if err != nil {
		return "", fmt.Errorf("slconf %s: %w", abs, err)
	}
	if info.IsDir() {
		return h.findInDir(abs, optional)
	}
	return abs, nil
}

func (h *Handler) findInDir(dir string, optional bool) (string, error) {
	entries, err := h.fs.ReadDir(dir)
	if err != nil {
		return "", err
	}
	var found []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		if strings.HasSuffix(strings.ToLower(e.Name()), Extension) {
			found = append(found, filepath.Join(dir, e.Name()))
		}
	}
	switch len(found) {
	case 0:
		if optional {
			return "", nil
		}
		return "", fmt.Errorf("%w in %s", ErrNoSlconf, dir)
	case 1:
		return found[0], nil
	default:
		return "", fmt.Errorf("%w in %s; specify one explicitly", ErrMultipleSlconf, dir)
	}
}
