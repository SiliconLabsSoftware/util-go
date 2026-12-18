// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_slconf

import (
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strings"
)

// Path values in an slconf file are written by people on any operating
// system, so this package treats a backslash as a path separator everywhere.
// Whether a path is absolute is still decided by the host (filepath.IsAbs),
// with these exceptions that are absolute on every host: UNC paths
// (\\server\share\dir, also written //server/share/dir) and Windows verbatim
// paths (\\?\C:\dir, \\.\device).

// isVerbatimPath reports a Windows verbatim or device path. These are never
// rewritten: Windows does no normalization of them.
func isVerbatimPath(p string) bool {
	return strings.HasPrefix(p, `\\?\`) || strings.HasPrefix(p, `\\.\`)
}

// isUNCSlash reports a UNC path in forward slash form: exactly two slashes
// followed by a server name.
func isUNCSlash(p string) bool {
	return len(p) > 2 && p[0] == '/' && p[1] == '/' && p[2] != '/'
}

// isAbsLike reports a path that must not be joined to a directory or made
// absolute against the working directory.
func isAbsLike(p string) bool {
	return isVerbatimPath(p) || isUNCSlash(strings.ReplaceAll(p, `\`, "/")) || filepath.IsAbs(p)
}

// cleanSlashPath is path.Clean that keeps the //server/share prefix of a UNC
// path (path.Clean would collapse the leading double slash) and never lets
// ".." climb above the share.
func cleanSlashPath(p string) string {
	if !isUNCSlash(p) {
		return path.Clean(p)
	}
	parts := strings.SplitN(p[2:], "/", 3)
	prefix := "//" + parts[0]
	if len(parts) == 1 {
		return prefix
	}
	prefix += "/" + parts[1]
	if len(parts) == 2 {
		return prefix
	}
	if rest := path.Clean("/" + parts[2]); rest != "/" {
		return prefix + rest
	}
	return prefix
}

// expandTilde replaces a leading ~, ~/ or ~\ with the user's home directory.
// Other forms (~user) and a missing home directory leave p unchanged.
func expandTilde(p string) string {
	if p != "~" && !strings.HasPrefix(p, "~/") && !strings.HasPrefix(p, `~\`) {
		return p
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return p
	}
	return home + p[1:]
}

// resolvePath resolves p, a path read from a file in dir. The steps are: expand
// a leading ~; treat backslashes as separators; join a path that is not
// absolute on this host to dir; clean the result (collapsing . and ..).
// Verbatim paths come back unchanged. UNC paths keep their //server/share
// prefix on every host.
func resolvePath(dir, p string) string {
	if isVerbatimPath(p) {
		return p
	}
	p = strings.ReplaceAll(expandTilde(p), `\`, "/")
	if isUNCSlash(p) {
		p = cleanSlashPath(p)
		if runtime.GOOS == "windows" {
			p = filepath.FromSlash(p)
		}
		return p
	}
	if !filepath.IsAbs(p) && dir != "" {
		if isUNCSlash(dir) {
			// filepath.Join would collapse the leading double slash.
			return cleanSlashPath(dir + "/" + p)
		}
		p = filepath.Join(dir, p)
	}
	return filepath.Clean(p)
}

// fileDir returns the directory of the file at p, keeping the //server/share
// prefix of a UNC path that filepath.Dir would collapse.
func fileDir(p string) string {
	if isUNCSlash(p) {
		rest := p[2:]
		i := strings.LastIndex(p, "/")
		if strings.Count(rest, "/") < 2 || i <= 1 {
			return p
		}
		return cleanSlashPath(p[:i])
	}
	return filepath.Dir(p)
}
