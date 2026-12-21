// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_slconf

import "errors"

// Sentinel errors. Returned errors wrap these (use errors.Is) and add the
// file or value involved to the message.
var (
	// ErrParse reports a file that is not valid TOML.
	ErrParse = errors.New("slconf parse error")
	// ErrCircularInclude reports an include cycle.
	ErrCircularInclude = errors.New("circular slconf include")
	// ErrBadInclude reports an include entry that is not a string or string list.
	ErrBadInclude = errors.New("invalid slconf include")
	// ErrNotList reports a list operation on a value that is not a list.
	ErrNotList = errors.New("slconf value is not a list")
	// ErrNoSlconf reports that discovery found no .slconf file, or that one was
	// required but skipped.
	ErrNoSlconf = errors.New("no .slconf file found")
	// ErrMultipleSlconf reports several .slconf files with no way to choose.
	ErrMultipleSlconf = errors.New("multiple .slconf files")
	// ErrConflictingOptions reports mutually exclusive discovery options.
	ErrConflictingOptions = errors.New("conflicting slconf options")
	// ErrUnsupportedValue reports a value that cannot be written as TOML.
	ErrUnsupportedValue = errors.New("unsupported slconf value")
	// ErrCorrupted reports an include entry in an existing file that cannot be edited.
	ErrCorrupted = errors.New("slconf file is corrupted")
)
