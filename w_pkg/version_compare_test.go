// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_pkg

import "testing"

func TestCompareVersionStrings(t *testing.T) {
	// Each case: a compared with b gives want.
	tests := []struct {
		name string
		a, b string
		want int
	}{
		// SemVer chain, adjacent pairs.
		{"alpha<alpha.1", "1.0.0-alpha", "1.0.0-alpha.1", -1},
		{"alpha.1<alpha.beta", "1.0.0-alpha.1", "1.0.0-alpha.beta", -1},
		{"alpha.beta<beta", "1.0.0-alpha.beta", "1.0.0-beta", -1},
		{"beta<beta.2", "1.0.0-beta", "1.0.0-beta.2", -1},
		{"beta.2<beta.11", "1.0.0-beta.2", "1.0.0-beta.11", -1},
		{"beta.11<rc.1", "1.0.0-beta.11", "1.0.0-rc.1", -1},
		{"rc.1<release", "1.0.0-rc.1", "1.0.0", -1},

		// Build metadata ignored.
		{"build 456 == plain", "1.2.3+456", "1.2.3", 0},
		{"plain == build 789", "1.2.3", "1.2.3+789", 0},
		{"build 456 == build 789", "1.2.3+456", "1.2.3+789", 0},
		{"build with dash ignored", "1.2.3+a-b", "1.2.3", 0},
		{"release+build > rc+build", "1.0.0+build", "1.0.0-rc.1+build", 1},
		{"prerelease dash after plus is metadata", "1.0.0+x-rc", "1.0.0", 0},

		// Numeric comparison.
		{"0.9.0<0.10.0", "0.9.0", "0.10.0", -1},
		{"0.104.9<0.104.10", "0.104.9", "0.104.10", -1},
		{"major", "2.0.0", "10.0.0", -1},

		// Non-SemVer.
		{"12.2.rel1<14.2.rel1", "12.2.rel1", "14.2.rel1", -1},
		{"12.2.33<12.2.rel1", "12.2.33", "12.2.rel1", -1},
		{"12.2.0<12.2.rel1", "12.2.0", "12.2.rel1", -1},
		{"5.8.0<5.8.0.1", "5.8.0", "5.8.0.1", -1},
		{"1.2<1.2.0", "1.2", "1.2.0", -1},
		{"1.2.rel1 vs 1.2 padded", "1.2", "1.2.rel1", -1},
		{"1.2.0.0 > 1.2.0", "1.2.0.0", "1.2.0", 1},
		{"1.3 > 1.2.0", "1.3", "1.2.0", 1},
		{"1.2.0.1 > 1.3? no", "1.2.0.1", "1.3", -1},
		{"rel2 > rel1", "12.2.rel2", "12.2.rel1", 1},

		// Empty handling.
		{"both empty", "", "", 0},
		{"empty < 0.0.0", "", "0.0.0", -1},
		{"empty < 0", "", "0", -1},
		{"empty < prerelease", "", "1.0.0-alpha", -1},
		{"only build metadata is empty", "+build", "", 0},

		// Huge numbers and leading zeros.
		{"huge core", "99999999999999999999999", "99999999999999999999998", 1},
		{"huge core in triple", "1.99999999999999999999999.0", "1.99999999999999999999998.0", 1},
		{"huge vs small", "1.99999999999999999999999.0", "1.9.0", 1},
		{"huge prerelease", "1.0.0-rc.99999999999999999999999", "1.0.0-rc.99999999999999999999998", 1},
		{"leading zeros core", "1.02.3", "1.2.3", 0},
		{"leading zeros order", "1.010.0", "1.9.0", 1},
		{"all zeros", "0.000.0", "0.0.0", 0},
		{"leading zeros prerelease numeric", "1.0.0-rc.01", "1.0.0-rc.1", 0},
		{"leading zeros prerelease order", "1.0.0-rc.02", "1.0.0-rc.10", -1},

		// Case sensitivity (ASCII: upper < lower).
		{"case sensitive core", "1.0.REL1", "1.0.rel1", -1},
		{"case sensitive prerelease", "1.0.0-Alpha", "1.0.0-alpha", -1},
		{"case sensitive prerelease b", "1.0.0-alpha", "1.0.0-Beta", 1},

		// Prerelease specifics.
		{"alpha<alpha-1", "1.0.0-alpha", "1.0.0-alpha-1", -1},
		{"alpha<alpha.0", "1.0.0-alpha", "1.0.0-alpha.0", -1},
		{"alpha.0<alpha.1", "1.0.0-alpha.0", "1.0.0-alpha.1", -1},
		{"alpha<alpha.1", "1.0.0-alpha", "1.0.0-alpha.1", -1},
		{"rc.2<rc.10", "1.0.0-rc.2", "1.0.0-rc.10", -1},
		{"numeric<non-numeric", "1.0.0-1", "1.0.0-alpha", -1},
		{"prerelease no padding", "1.0.0-0", "1.0.0-0.0", -1},
		{"prerelease of lower core", "1.0.0", "1.0.1-alpha", -1},
		{"prerelease core dominates", "2.0.0-alpha", "1.9.9", 1},
		{"non-semver prerelease", "12.2.rel1-rc1", "12.2.rel1", -1},
		{"non-semver prerelease cmp", "12.2.rel1-rc1", "12.2.rel1-rc2", -1},
		{"prerelease dashes preserved", "1.0.0-a-b", "1.0.0-a-c", -1},
		{"empty prerelease segment vs numeric", "1.0.0-", "1.0.0-1", 1},

		// Equal.
		{"equal", "1.2.3", "1.2.3", 0},
		{"equal prerelease", "1.0.0-rc.1", "1.0.0-rc.1", 0},
		{"equal non-semver", "12.2.rel1", "12.2.rel1", 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := CompareVersionStrings(tt.a, tt.b); got != tt.want {
				t.Errorf("CompareVersionStrings(%q, %q) = %d, want %d", tt.a, tt.b, got, tt.want)
			}
			if got := CompareVersionStrings(tt.b, tt.a); got != -tt.want {
				t.Errorf("CompareVersionStrings(%q, %q) = %d, want %d (antisymmetry)", tt.b, tt.a, got, -tt.want)
			}
			if got := CompareVersionStrings(tt.a, tt.a); got != 0 {
				t.Errorf("CompareVersionStrings(%q, %q) = %d, want 0 (reflexivity)", tt.a, tt.a, got)
			}
			if got := CompareVersionStrings(tt.b, tt.b); got != 0 {
				t.Errorf("CompareVersionStrings(%q, %q) = %d, want 0 (reflexivity)", tt.b, tt.b, got)
			}
		})
	}
}

func TestCompareVersionStrings_Chains(t *testing.T) {
	chains := map[string][]string{
		"semver": {
			"1.0.0-alpha", "1.0.0-alpha.1", "1.0.0-alpha.beta", "1.0.0-beta",
			"1.0.0-beta.2", "1.0.0-beta.11", "1.0.0-rc.1", "1.0.0",
		},
		"non-semver": {
			"", "0.9.0", "0.10.0", "1.2", "1.2.0", "5.8.0", "5.8.0.1",
			"12.2.0", "12.2.33", "12.2.rel1", "14.2.rel1",
		},
		"prerelease-prefix": {
			"1.0.0-alpha", "1.0.0-alpha.0", "1.0.0-alpha.1", "1.0.0-alpha-1",
		},
	}
	for name, chain := range chains {
		t.Run(name, func(t *testing.T) {
			// Every pair (i<j) must be strictly ascending, which covers
			// transitivity as well as the adjacent ordering.
			for i := range chain {
				for j := range chain {
					want := cmpInt(i, j)
					if got := CompareVersionStrings(chain[i], chain[j]); got != want {
						t.Errorf("CompareVersionStrings(%q, %q) = %d, want %d", chain[i], chain[j], got, want)
					}
				}
			}
		})
	}
}
