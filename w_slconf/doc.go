// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

// Package w_slconf reads, resolves, queries, and writes SLT configuration
// files (*.slconf) as described by the SLT Configuration File Specification.
//
// # File format
//
// An slconf file is TOML. Top-level tables are namespaces ([core], [slc],
// [mytool.other], ...). Namespace names are case insensitive and are lower
// cased when a file is read; option names inside a namespace are left as
// written. Two structural keys are reserved at the top level:
//
//   - include: a string or string list of slconf files to inherit from.
//     Relative paths are resolved against the directory of the including file.
//   - [prepend.<namespace>]: lists that are placed in front of the effective
//     list of the same name instead of replacing it.
//
// # Resolution rules
//
//   - The including file overrides the files it includes.
//   - Among sibling includes, earlier entries win over later entries.
//   - Tables are merged recursively; any other value (including a list) in the
//     overriding file replaces the inherited value. An empty list therefore
//     clears an inherited list.
//   - [prepend] tables are collected across the whole include tree (the
//     leaf-most definition of a given list wins) and applied once, after
//     merging, to the effective list. A prepend entry whose list has no
//     effective value is ignored: the key stays absent, so a caller's default
//     still applies. The include and prepend keys do not appear in resolved
//     output.
//   - Circular includes are an error.
//
// # Reading
//
// [ResolveFile] loads a file and everything it includes. [ReadFile] loads a
// single file without following includes and also returns the trailing
// comments attached to string values, so that [WriteFileWithComments] can
// re-emit them. [Data] has typed lookups ([Data.LookupString],
// [Data.LookupStrings], [Data.LookupBool], [Data.LookupInt]).
//
// # Paths
//
// Path values are relative to the file that wrote them, which is lost once
// files are merged. [ResolveFileChain] keeps the include chain in a [Config]
// so that [Config.LookupPath] and [Config.LookupPaths] can resolve each path
// (including each prepended item) against the directory of its own file.
//
// A leading ~ is expanded to the home directory first. Both / and \ separate
// path elements on every platform, and whether a path is absolute is decided
// by the host (so C:\x is relative on Unix). Windows UNC paths
// (\\server\share\...) are kept intact, and .. never climbs out of the share.
//
// # Writing
//
// [WriteFile] and [WriteFileWithComments] write [Data] with a deterministic
// layout (sorted keys, multiline arrays, double quoted strings) using an
// atomic replace. [WriteOptions] can switch to a core-first
// category order ([CoreFirstOrder]) and inline lists. Comments are keyed by
// location, see [CommentKey].
//
// [UpdateUserValue], [UpdateUserList], [SetMissingKeys], and [EnsureInclude]
// edit an existing file as text and never remove a comment. Only the
// requested keys change: an existing key has just its value replaced, a new
// key is added at the end of its table, and a new namespace is added as a new
// table at the end of the file. Everything else in the file is kept as
// written. A comment inside a replaced or removed value is kept as a
// full-line comment. [EnsureUserFile] creates an empty user file.
//
// # Filesystem access
//
// Every function in this package is also a method on [Handler], which accepts
// a custom [FS]. This lets callers substitute their own filesystem layer (for
// example to inject failures in tests). The package level functions use the
// operating system.
//
// # Errors
//
// Errors wrap the sentinel values in this package ([ErrParse],
// [ErrCircularInclude], [ErrBadInclude], [ErrNotList], [ErrNoSlconf],
// [ErrMultipleSlconf], ...) so callers can use errors.Is. Missing files wrap
// io/fs.ErrNotExist.
package w_slconf
