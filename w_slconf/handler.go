// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_slconf

// Extension is the file extension of SLT configuration files.
const Extension = ".slconf"

// Reserved top-level keys.
const (
	// KeyInclude lists inherited slconf files.
	KeyInclude = "include"
	// KeyPrepend holds the [prepend.<namespace>] tables.
	KeyPrepend = "prepend"
)

// Options configures a Handler.
type Options struct {
	// FS is the filesystem to use. Nil means the operating system.
	FS FS
	// Logf receives non-fatal diagnostics (for example duplicate comment
	// keys). Nil discards them.
	Logf func(format string, args ...any)
}

// Handler performs slconf operations against a configurable filesystem. All
// package level functions are the same operations on a Handler that uses the
// operating system.
type Handler struct {
	fs   FS
	logf func(format string, args ...any)
}

// New returns a Handler for opts.
func New(opts Options) *Handler {
	h := &Handler{fs: opts.FS, logf: opts.Logf}
	if h.fs == nil {
		h.fs = OSFS{}
	}
	if h.logf == nil {
		h.logf = func(string, ...any) {}
	}
	return h
}

var defaultHandler = New(Options{})
