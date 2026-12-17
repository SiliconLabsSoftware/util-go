// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_pkg

import "strings"

// CompareVersionStrings compares two version strings and returns -1 if a is
// older than b, 0 if they are equivalent, and 1 if a is newer than b.
//
// It follows SemVer precedence rules but tolerates non-SemVer versions such as
// "12.2.rel1" or "5.8.0.1". Only the standard library is used and numeric
// segments of arbitrary length are supported (no integer overflow).
//
// Rules, applied in order:
//
//  1. Build metadata (everything from the first '+') is ignored.
//  2. The remainder is split on the first '-' into a core and an optional
//     prerelease. A version such as "12.2.rel1" has no '-' and is all core.
//  3. Core segments (split on '.') are compared pairwise, the shorter side
//     being zero-padded. Two numeric segments compare numerically; a numeric
//     segment is older than a non-numeric one (12.2.33 < 12.2.rel1); two
//     non-numeric segments compare by case-sensitive ASCII order. If all
//     values tie but the segment counts differ, the shorter core is older
//     (1.2 < 1.2.0, 5.8.0 < 5.8.0.1).
//  4. A version without prerelease is newer than one with a prerelease
//     (1.0.0-rc.1 < 1.0.0).
//  5. Prerelease segments (split on '.', no padding) are compared pairwise:
//     numeric vs numeric numerically (rc.2 < rc.10), numeric is older than
//     non-numeric (alpha.1 < alpha.beta), non-numeric vs non-numeric by ASCII
//     order (alpha < alpha-1). A prerelease that is a prefix of another is
//     older (alpha < alpha.0 < alpha.1).
//  6. An empty version is older than any non-empty version; two empty
//     versions are equal.
func CompareVersionStrings(a, b string) int {
	a = stripBuildMetadata(a)
	b = stripBuildMetadata(b)

	switch {
	case a == "" && b == "":
		return 0
	case a == "":
		return -1
	case b == "":
		return 1
	}

	coreA, preA, hasPreA := strings.Cut(a, "-")
	coreB, preB, hasPreB := strings.Cut(b, "-")

	if c := compareCore(strings.Split(coreA, "."), strings.Split(coreB, ".")); c != 0 {
		return c
	}

	switch {
	case !hasPreA && !hasPreB:
		return 0
	case !hasPreA:
		return 1
	case !hasPreB:
		return -1
	}

	return comparePrerelease(strings.Split(preA, "."), strings.Split(preB, "."))
}

func stripBuildMetadata(v string) string {
	if i := strings.IndexByte(v, '+'); i >= 0 {
		return v[:i]
	}
	return v
}

// compareCore compares core segments with zero-padding of the shorter side,
// falling back to segment count when all values tie.
func compareCore(a, b []string) int {
	n := max(len(a), len(b))
	for i := 0; i < n; i++ {
		sa, sb := "0", "0"
		if i < len(a) {
			sa = a[i]
		}
		if i < len(b) {
			sb = b[i]
		}
		na, nb := isNumeric(sa), isNumeric(sb)
		var c int
		switch {
		case na && nb:
			c = compareNumeric(sa, sb)
		case na:
			c = -1
		case nb:
			c = 1
		default:
			c = strings.Compare(sa, sb)
		}
		if c != 0 {
			return c
		}
	}
	return cmpInt(len(a), len(b))
}

// comparePrerelease compares prerelease segments without padding.
func comparePrerelease(a, b []string) int {
	n := min(len(a), len(b))
	for i := 0; i < n; i++ {
		na, nb := isNumeric(a[i]), isNumeric(b[i])
		var c int
		switch {
		case na && nb:
			c = compareNumeric(a[i], b[i])
		case na:
			c = -1
		case nb:
			c = 1
		default:
			c = strings.Compare(a[i], b[i])
		}
		if c != 0 {
			return c
		}
	}
	return cmpInt(len(a), len(b))
}

// isNumeric reports whether s is a non-empty string of ASCII digits.
func isNumeric(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// compareNumeric compares two ASCII digit strings of arbitrary length by
// numeric value, ignoring leading zeros.
func compareNumeric(a, b string) int {
	a = strings.TrimLeft(a, "0")
	b = strings.TrimLeft(b, "0")
	if c := cmpInt(len(a), len(b)); c != 0 {
		return c
	}
	return strings.Compare(a, b)
}

func cmpInt(a, b int) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}
