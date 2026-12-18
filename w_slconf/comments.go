// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_slconf

import (
	"sort"
	"strconv"
	"strings"
)

// Comments maps a string value to the trailing comment written after it in a
// file. It covers `key = "value" # comment` lines and `"value", # comment`
// array item lines.
//
// Each entry belongs to one key: the map key is built by CommentKey from the
// namespace, the option name and the string value, so equal strings in
// different keys keep their own comments. Within a list, an item's comment
// follows the item when the list is reordered, and a value that appears more
// than once in one list keeps the last comment. Comments of values that are
// no longer in the tree are dropped when the tree is written again with
// WriteFileWithComments.
type Comments map[string]string

const commentSep = "\x00"

// CommentKey returns the Comments key for the string value (or list item)
// value of the option key in namespace. Namespace names are case insensitive;
// use "" for an option at the top level of the file. A dotted namespace such
// as "mytool.other" names a nested table.
func CommentKey(namespace, key, value string) string {
	namespace = strings.ToLower(namespace)
	if namespace == "" {
		key = strings.ToLower(key)
	}
	return namespace + commentSep + key + commentSep + value
}

// Merge copies other into c, replacing existing entries, and returns the
// keys that were present in both with a different comment (sorted). c must
// not be nil.
func (c Comments) Merge(other Comments) (conflicts []string) {
	for k, v := range other {
		if old, ok := c[k]; ok && old != v {
			conflicts = append(conflicts, k)
		}
		c[k] = v
	}
	sort.Strings(conflicts)
	return conflicts
}

// Transform returns a copy of c with the string value of every entry
// rewritten by fn; the namespace and option name of each entry are kept. Use
// it to keep comments in step with a Data.WalkStrings rewrite, for example
// when normalizing paths. Entries that collapse onto one key keep an
// arbitrary one of the comments.
func (c Comments) Transform(fn func(string) string) Comments {
	out := make(Comments, len(c))
	for k, v := range c {
		parts := strings.SplitN(k, commentSep, 3)
		if len(parts) != 3 {
			out[k] = v
			continue
		}
		out[parts[0]+commentSep+parts[1]+commentSep+fn(parts[2])] = v
	}
	return out
}

// collectComments records the trailing comment of every string value and
// string list item in text.
func collectComments(data []byte, logf func(string, ...any)) Comments {
	out := Comments{}
	text := string(data)
	entries, err := scanDocument(text)
	if err != nil {
		logf("comment scan stopped early: %v", err)
	}
	add := func(namespace, key, value, comment string) {
		ck := CommentKey(namespace, key, value)
		if old, dup := out[ck]; dup {
			logf("duplicate comment key %q (existing: %q, new: %q)", value, old, comment)
		}
		out[ck] = comment
	}
	for _, e := range entries {
		if e.kind != entryKey || e.inArrayTable || len(e.path) == 0 {
			continue
		}
		namespace := strings.Join(append(append([]string(nil), e.table...), e.path[:len(e.path)-1]...), ".")
		key := e.path[len(e.path)-1]
		switch {
		case e.isStr && e.comment.ok():
			add(namespace, key, e.str, commentText(text, e.comment))
		case e.isArray:
			for _, item := range e.items {
				if item.isStr && item.comment.ok() {
					add(namespace, key, item.str, commentText(text, item.comment))
				}
			}
		}
	}
	return out
}

// unquoteBasic decodes the body of a TOML basic string.
func unquoteBasic(s string) (string, bool) {
	if !strings.Contains(s, `\`) {
		return s, true
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c != '\\' {
			b.WriteByte(c)
			continue
		}
		i++
		if i >= len(s) {
			return "", false
		}
		switch s[i] {
		case 'b':
			b.WriteByte('\b')
		case 't':
			b.WriteByte('\t')
		case 'n':
			b.WriteByte('\n')
		case 'f':
			b.WriteByte('\f')
		case 'r':
			b.WriteByte('\r')
		case '"':
			b.WriteByte('"')
		case '\\':
			b.WriteByte('\\')
		case 'u', 'U':
			n := 4
			if s[i] == 'U' {
				n = 8
			}
			if i+1+n > len(s) {
				return "", false
			}
			code, err := strconv.ParseUint(s[i+1:i+1+n], 16, 32)
			if err != nil {
				return "", false
			}
			b.WriteRune(rune(code))
			i += n
		default:
			return "", false
		}
	}
	return b.String(), true
}
