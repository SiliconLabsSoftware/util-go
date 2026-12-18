// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_slconf

import (
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"io/fs"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"time"
)

// UserFileName is the name of the per-project user configuration file.
const UserFileName = "user" + Extension

// WriteFile writes d to path as slconf text, creating parent directories. The
// file is replaced atomically. Comments in any previous file are not kept; see
// WriteFileWithComments.
func WriteFile(path string, d Data) error { return defaultHandler.WriteFile(path, d) }

// WriteFile is the Handler form of WriteFile.
func (h *Handler) WriteFile(path string, d Data) error {
	return h.WriteFileWithComments(path, d, nil, WriteOptions{})
}

// WriteFileWithComments writes d to path and re-emits the trailing comment of
// every string value that has an entry in comments (as returned by ReadFile).
// Parent directories are created and the file is replaced atomically.
func WriteFileWithComments(path string, d Data, comments Comments, opts WriteOptions) error {
	return defaultHandler.WriteFileWithComments(path, d, comments, opts)
}

// WriteFileWithComments is the Handler form of WriteFileWithComments.
func (h *Handler) WriteFileWithComments(path string, d Data, comments Comments, opts WriteOptions) error {
	content, err := Marshal(d, comments, opts)
	if err != nil {
		return err
	}
	return h.writeBytes(path, content)
}

// symlinkResolver is implemented by file systems that can resolve symbolic
// links (OSFS does). It is optional so custom FS implementations keep working.
type symlinkResolver interface {
	EvalSymlinks(path string) (string, error)
}

// writeBytes replaces path via a temporary sibling file so a failed write
// never leaves a truncated file behind. The temporary name is unique per
// call, a symbolic link at path is written through (the link is kept), and
// the permissions of an existing file are preserved.
func (h *Handler) writeBytes(path string, content []byte) error {
	target := path
	if r, ok := h.fs.(symlinkResolver); ok {
		if resolved, err := r.EvalSymlinks(path); err == nil {
			target = resolved
		}
	}
	if err := h.fs.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	perm := fs.FileMode(0o644)
	if info, err := h.fs.Stat(target); err == nil {
		perm = info.Mode().Perm()
	}
	tmp := tempName(target)
	if err := h.fs.WriteFile(tmp, content, perm); err != nil {
		_ = h.fs.Remove(tmp)
		return err
	}
	if err := h.fs.Rename(tmp, target); err != nil {
		_ = h.fs.Remove(tmp)
		return err
	}
	return nil
}

// tempName returns a unique sibling name for path. It ends in .tmp so it is
// never mistaken for an slconf file.
func tempName(path string) string {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		// Fall back to the clock; uniqueness is best effort in that case.
		binary.LittleEndian.PutUint64(b[:], uint64(time.Now().UnixNano()))
	}
	return path + "." + hex.EncodeToString(b[:]) + ".tmp"
}

// UpdateUserKey sets a string key in the leaf file at userPath. See
// UpdateUserValue.
func UpdateUserKey(userPath, namespace, key, value string) error {
	return defaultHandler.UpdateUserValue(userPath, namespace, key, value)
}

// UpdateUserKey is the Handler form of UpdateUserKey.
func (h *Handler) UpdateUserKey(userPath, namespace, key, value string) error {
	return h.UpdateUserValue(userPath, namespace, key, value)
}

// UpdateUserValue sets namespace.key to value in the leaf file at userPath,
// creating the file when missing. Includes are not followed.
//
// An existing file is edited as text: only the value of the requested key is
// replaced (or the key is added at the end of its table, or in a new table at
// the end of the file), and every comment and every other byte of the file is
// kept. A comment that sat inside a replaced multi-line value is kept as a
// full-line comment above the key. A new namespace is written in lower case;
// an existing one is matched ignoring case and keeps its spelling. When the
// key already has the value, the file is not touched.
//
// A namespace that is written with dotted keys or an inline table, or that is
// part of an array of tables, cannot be edited in place and returns
// ErrCorrupted, as does a namespace that is empty.
func UpdateUserValue(userPath, namespace, key string, value any) error {
	return defaultHandler.UpdateUserValue(userPath, namespace, key, value)
}

// UpdateUserValue is the Handler form of UpdateUserValue.
func (h *Handler) UpdateUserValue(userPath, namespace, key string, value any) error {
	_, err := h.editUser(userPath, func(Data) ([]keyEdit, error) {
		if _, err := splitNamespace(namespace); err != nil {
			return nil, err
		}
		return []keyEdit{{namespace, key, value}}, nil
	})
	return err
}

// UpdateUserList applies a list operation to namespace.key in the leaf file
// at userPath, creating the file when missing. See Data.ApplyListOp. The file
// is edited as text, as described for UpdateUserValue; where possible only the
// added or removed list items are touched.
func UpdateUserList(userPath, namespace, key string, op ListOp, values ...string) error {
	return defaultHandler.UpdateUserList(userPath, namespace, key, op, values...)
}

// UpdateUserList is the Handler form of UpdateUserList.
func (h *Handler) UpdateUserList(userPath, namespace, key string, op ListOp, values ...string) error {
	_, err := h.editUser(userPath, func(cur Data) ([]keyEdit, error) {
		if _, err := splitNamespace(namespace); err != nil {
			return nil, err
		}
		before, hadBefore := cur.Lookup(namespace, key)
		if err := cur.ApplyListOp(namespace, key, op, values...); err != nil {
			return nil, err
		}
		after, hasAfter := cur.Lookup(namespace, key)
		if !hasAfter || (hadBefore && reflect.DeepEqual(before, after)) {
			return nil, nil
		}
		return []keyEdit{{namespace, key, after}}, nil
	})
	return err
}

// SetMissingKeys writes each non-empty entry of values into namespace of the
// existing leaf file at path, skipping keys that are already set. It never
// creates the file: a missing path returns the filesystem's not-exist error.
// The file is edited as text, as described for UpdateUserValue. It returns the
// keys that were written, sorted.
func SetMissingKeys(path, namespace string, values map[string]string) ([]string, error) {
	return defaultHandler.SetMissingKeys(path, namespace, values)
}

// SetMissingKeys is the Handler form of SetMissingKeys.
func (h *Handler) SetMissingKeys(path, namespace string, values map[string]string) ([]string, error) {
	if _, err := h.fs.Stat(path); err != nil {
		return nil, err
	}
	keys := make([]string, 0, len(values))
	for k := range values {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var written []string
	_, err := h.editUser(path, func(cur Data) ([]keyEdit, error) {
		var edits []keyEdit
		for _, key := range keys {
			value := values[key]
			if value == "" {
				continue
			}
			if existing, ok := cur.Lookup(namespace, key); ok && existing != nil {
				continue
			}
			edits = append(edits, keyEdit{namespace, key, value})
		}
		if len(edits) > 0 {
			if _, err := splitNamespace(namespace); err != nil {
				return nil, err
			}
		}
		for _, ed := range edits {
			written = append(written, ed.key)
		}
		return edits, nil
	})
	if err != nil {
		return nil, err
	}
	return written, nil
}

// EnsureUserFile creates an empty user.slconf in projectRoot when missing and
// returns its path.
func EnsureUserFile(projectRoot string) (string, error) {
	return defaultHandler.EnsureUserFile(projectRoot)
}

// EnsureUserFile is the Handler form of EnsureUserFile.
func (h *Handler) EnsureUserFile(projectRoot string) (string, error) {
	path := filepath.Join(projectRoot, UserFileName)
	if _, err := h.fs.Stat(path); err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			return "", err
		}
		if err := h.WriteFile(path, Data{}); err != nil {
			return "", err
		}
	}
	return path, nil
}

// commentHeader renders header as comment lines, each ending in a newline.
func commentHeader(header string) string {
	if header == "" {
		return ""
	}
	var b strings.Builder
	for _, line := range strings.Split(strings.TrimRight(header, "\n"), "\n") {
		if !strings.HasPrefix(line, "#") {
			line = "# " + line
		}
		b.WriteString(line + "\n")
	}
	return b.String()
}
