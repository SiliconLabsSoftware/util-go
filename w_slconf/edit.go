// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_slconf

import (
	"errors"
	"fmt"
	"io/fs"
	"reflect"
	"slices"
	"strings"

	toml "github.com/pelletier/go-toml/v2"
)

// This file edits a user file as text. A requested key that exists has only
// its value replaced; a key that does not exist is added at the end of its
// table (or in a new table at the end of the file). Every other byte of the
// file, including all comments, is left alone, and a comment that sat on text
// being replaced or removed is kept as a full-line comment.

// keyEdit is one requested change: namespace.key becomes value.
type keyEdit struct {
	namespace string
	key       string
	value     any
}

// editUser loads the user file at path (a missing file reads as empty),
// asks plan for the edits to make given its current contents, and applies
// them as text edits. plan may return no edits. It reports whether the file
// was written. Nothing is written when the edits change nothing, or when an
// error occurs.
func (h *Handler) editUser(path string, plan func(cur Data) ([]keyEdit, error)) (bool, error) {
	var text string
	exists := true
	if _, err := h.fs.Stat(path); err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			return false, err
		}
		exists = false
	} else {
		content, err := h.fs.ReadFile(path)
		if err != nil {
			return false, fmt.Errorf("read %s: %w", path, err)
		}
		text = string(content)
	}

	cur, err := parseData(path, []byte(text))
	if err != nil {
		return false, err
	}
	edits, err := plan(cur.Clone())
	if err != nil {
		return false, err
	}
	if len(edits) == 0 {
		return false, nil
	}

	if !exists {
		fresh := Data{}
		for _, ed := range edits {
			ns, err := ensureNamespaceParts(fresh, ed.namespace)
			if err != nil {
				return false, err
			}
			ns[ed.key] = deepCopy(ed.value)
		}
		content, err := Marshal(fresh, nil, WriteOptions{})
		if err != nil {
			return false, err
		}
		return true, h.writeBytes(path, content)
	}

	out := text
	expected := cur.Clone()
	for _, ed := range edits {
		canon, err := canonicalValue(ed.value)
		if err != nil {
			return false, fmt.Errorf("%s.%s: %w", ed.namespace, ed.key, err)
		}
		if out, err = setKeyInText(out, ed.namespace, ed.key, canon); err != nil {
			return false, fmt.Errorf("%w: %s: %w", ErrCorrupted, path, err)
		}
		ns, err := ensureNamespaceParts(expected, ed.namespace)
		if err != nil {
			return false, err
		}
		ns[ed.key] = canon
	}
	if out == text {
		return false, nil
	}

	// The edited text must read back as the original plus exactly the
	// requested values.
	after, err := parseData(path, []byte(out))
	if err != nil {
		return false, fmt.Errorf("%w: %s: the edit would make the file invalid: %w", ErrCorrupted, path, err)
	}
	if !reflect.DeepEqual(after, expected) {
		return false, fmt.Errorf("%w: %s: the edit would change content other than the requested keys", ErrCorrupted, path)
	}
	return true, h.writeBytes(path, []byte(out))
}

// ensureNamespaceParts is ensureNamespace that rejects an empty namespace.
func ensureNamespaceParts(d Data, namespace string) (Data, error) {
	if _, err := splitNamespace(namespace); err != nil {
		return nil, err
	}
	return d.ensureNamespace(namespace)
}

func splitNamespace(namespace string) ([]string, error) {
	parts := strings.Split(namespace, ".")
	for _, p := range parts {
		if p == "" {
			return nil, fmt.Errorf("invalid slconf namespace %q", namespace)
		}
	}
	return parts, nil
}

// canonicalValue renders v as TOML and reads it back, which gives the form
// parsing the written file will produce (int64, []any, Data, ...).
func canonicalValue(v any) (any, error) {
	text, err := inlineValue(deepCopy(v))
	if err != nil {
		return nil, err
	}
	var out map[string]any
	if err := toml.Unmarshal([]byte("x = "+text), &out); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnsupportedValue, err)
	}
	return deepCopy(out["x"]), nil
}

func eolOf(text string) string {
	if strings.Contains(text, "\r\n") {
		return "\r\n"
	}
	return "\n"
}

func foldEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if !strings.EqualFold(a[i], b[i]) {
			return false
		}
	}
	return true
}

// foldPrefix reports whether prefix is a leading part of p (or equal to it).
func foldPrefix(p, prefix []string) bool {
	return len(p) >= len(prefix) && foldEqual(p[:len(prefix)], prefix)
}

// setKeyInText returns text with namespace.key set to canon (a canonical
// value, see canonicalValue).
func setKeyInText(text, namespace, key string, canon any) (string, error) {
	nsParts, err := splitNamespace(namespace)
	if err != nil {
		return "", err
	}
	data, err := parseData("edit", []byte(text))
	if err != nil {
		return "", err
	}
	if old, has := data.Lookup(namespace, key); has && reflect.DeepEqual(old, canon) {
		return text, nil
	}
	entries, err := scanDocument(text)
	if err != nil {
		return "", err
	}

	header := -1
	keyIdx := -1
	lastKey := -1
	for i := range entries {
		e := &entries[i]
		switch e.kind {
		case entryArrayTable:
			if foldPrefix(nsParts, e.path) {
				return "", fmt.Errorf("namespace %q is inside an array of tables, which cannot be edited in place", namespace)
			}
		case entryTable:
			if foldEqual(e.path, nsParts) {
				header = i
			}
		case entryKey:
			if e.inArrayTable {
				continue
			}
			combined := append(append([]string(nil), e.table...), e.path...)
			if foldEqual(e.table, nsParts) {
				lastKey = i
				if len(e.path) == 1 && e.path[0] == key {
					keyIdx = i
				} else if len(e.path) > 1 && e.path[0] == key {
					return "", fmt.Errorf("%s.%s is defined with a dotted key, which cannot be edited in place", namespace, key)
				}
				continue
			}
			switch {
			case foldPrefix(e.table, nsParts):
				// A key of a sub-table of the namespace: not our concern.
			case foldPrefix(combined, nsParts):
				return "", fmt.Errorf("namespace %q is defined with a dotted key (%s), which cannot be edited in place", namespace, strings.Join(combined, "."))
			case foldPrefix(nsParts, combined) && e.isInline:
				return "", fmt.Errorf("namespace %q is defined by an inline table, which cannot be edited in place", namespace)
			}
		}
	}

	eol := eolOf(text)
	if keyIdx >= 0 {
		return replaceKeyValue(text, entries[keyIdx], canon, eol)
	}
	if v, has := data.Lookup(namespace, key); has {
		if _, isTable := AsMap(v); isTable {
			return "", fmt.Errorf("%s.%s is a table, which cannot be replaced by a value", namespace, key)
		}
	}

	rendered, err := renderNewKey(key, canon)
	if err != nil {
		return "", err
	}
	rendered = strings.ReplaceAll(rendered, "\n", eol)

	if header >= 0 {
		at := entries[header].end
		if lastKey >= 0 && lastKey > header {
			at = entries[lastKey].end
		}
		if at > 0 && at <= len(text) && text[at-1] == '\r' {
			at--
		}
		ins := eol + rendered
		if at >= len(text) {
			ins += eol
		}
		return text[:at] + ins + text[at:], nil
	}

	lower := make([]string, len(nsParts))
	for i, p := range nsParts {
		lower[i] = strings.ToLower(p)
	}
	out := text
	if out != "" && !strings.HasSuffix(out, "\n") {
		out += eol
	}
	if strings.TrimSpace(out) != "" && !endsWithBlankLine(out) {
		out += eol
	}
	return out + "[" + joinKeys(lower) + "]" + eol + rendered + eol, nil
}

func endsWithBlankLine(s string) bool {
	s = strings.TrimRight(s, " \t")
	return strings.HasSuffix(s, "\n\n") || strings.HasSuffix(s, "\n\r\n")
}

// renderNewKey renders `key = value` (without a final newline) in the same
// layout Marshal uses.
func renderNewKey(key string, v any) (string, error) {
	e := &emitter{}
	if err := e.keyValue(nil, key, v); err != nil {
		return "", err
	}
	return strings.TrimSuffix(e.b.String(), "\n"), nil
}

// replaceKeyValue replaces the value of key entry e with canon, keeping the
// trailing comment and every comment that was inside the old value.
func replaceKeyValue(text string, e docEntry, canon any, eol string) (string, error) {
	if e.isArray {
		if out, ok := editStringArray(text, e, canon, eol); ok {
			return out, nil
		}
	}

	oldSpan := text[e.valStart:e.valEnd]
	var rendered string
	if list, ok := canon.([]any); ok && len(list) > 0 && strings.Contains(oldSpan, "\n") {
		keyIndent := leadingSpace(text[e.start:])
		itemIndent := keyIndent + "  "
		if len(e.items) > 0 {
			if ls := strings.LastIndex(text[:e.items[0].start], "\n"); ls >= 0 && strings.TrimSpace(text[ls+1:e.items[0].start]) == "" {
				itemIndent = text[ls+1 : e.items[0].start]
			}
		}
		var b strings.Builder
		b.WriteString("[" + eol)
		for _, item := range list {
			s, err := inlineValue(item)
			if err != nil {
				return "", err
			}
			b.WriteString(itemIndent + s + "," + eol)
		}
		b.WriteString(keyIndent + "]")
		rendered = b.String()
	} else {
		s, err := inlineValue(canon)
		if err != nil {
			return "", err
		}
		rendered = s
	}

	out := text[:e.valStart] + rendered + text[e.valEnd:]
	if comments := commentsInSpan(oldSpan); len(comments) > 0 {
		indent := leadingSpace(text[e.start:])
		var b strings.Builder
		for _, c := range comments {
			b.WriteString(indent + c + eol)
		}
		out = out[:e.start] + b.String() + out[e.start:]
	}
	return out, nil
}

func leadingSpace(s string) string {
	return s[:len(s)-len(strings.TrimLeft(s, " \t"))]
}

// commentsInSpan returns the comments (from '#' to the end of the line, right
// trimmed) found outside strings in span.
func commentsInSpan(span string) []string {
	var out []string
	for i := 0; i < len(span); {
		switch span[i] {
		case '"', '\'':
			i = skipString(span, i)
		case '#':
			end := skipComment(span, i)
			out = append(out, strings.TrimRight(span[i:end], " \t\r"))
			i = end
		default:
			i++
		}
	}
	return out
}

// editStringArray edits the string array of e in place when canon differs
// from it only by items added at the end or the start, or by items removed.
// It reports false when a whole-value replacement is needed instead.
func editStringArray(text string, e docEntry, canon any, eol string) (string, bool) {
	newList, ok := canon.([]any)
	if !ok {
		return "", false
	}
	newStrs, ok := anyStrings2(newList)
	if !ok {
		return "", false
	}
	oldStrs := make([]string, len(e.items))
	for i, it := range e.items {
		if !it.isStr {
			return "", false
		}
		oldStrs[i] = it.str
	}

	quote := func(ss []string) []string {
		out := make([]string, len(ss))
		for i, s := range ss {
			out[i] = quoteString(s)
		}
		return out
	}
	switch {
	case len(newStrs) > len(oldStrs) && slices.Equal(newStrs[:len(oldStrs)], oldStrs):
		return addToArray(text, e, quote(newStrs[len(oldStrs):]), eol), true
	case len(oldStrs) > 0 && len(newStrs) > len(oldStrs) && slices.Equal(newStrs[len(newStrs)-len(oldStrs):], oldStrs):
		return prependToArray(text, e, quote(newStrs[:len(newStrs)-len(oldStrs)]), eol), true
	case len(newStrs) < len(oldStrs):
		var remove []int
		j := 0
		for i, s := range oldStrs {
			if j < len(newStrs) && newStrs[j] == s {
				j++
			} else {
				remove = append(remove, i)
			}
		}
		if j != len(newStrs) {
			return "", false
		}
		return removeArrayItems(text, e, remove, eol), true
	}
	return "", false
}

func anyStrings2(items []any) ([]string, bool) {
	out := make([]string, len(items))
	for i, item := range items {
		s, ok := item.(string)
		if !ok {
			return nil, false
		}
		out[i] = s
	}
	return out, true
}

// addToArray appends the quoted items to the array value of e, keeping the
// array's layout and every comment in it.
func addToArray(text string, e docEntry, quoted []string, eol string) string {
	open, close := e.valStart, e.valEnd-1
	inner := text[open+1 : close]
	if !strings.Contains(inner, "\n") {
		trimmed := strings.TrimSpace(inner)
		lead := inner[:len(inner)-len(strings.TrimLeft(inner, " \t"))]
		trail := inner[len(strings.TrimRight(inner, " \t")):]
		add := strings.Join(quoted, ", ")
		var body string
		switch {
		case trimmed == "":
			body = add
		case strings.HasSuffix(trimmed, ","):
			body = trimmed + " " + add
		default:
			body = trimmed + ", " + add
		}
		return text[:open+1] + lead + body + trail + text[close:]
	}

	lastEnd, commaAfter := -1, false
	if n := len(e.items); n > 0 {
		lastEnd = e.items[n-1].end
		for k := lastEnd; k < close; {
			switch text[k] {
			case '#':
				k = skipComment(text, k)
			case ',':
				commaAfter = true
				k = close
			default:
				k++
			}
		}
	}
	indent := "  "
	if lastEnd >= 0 {
		if nl := strings.LastIndex(text[:lastEnd], "\n"); nl >= 0 {
			indent = leadingSpace(text[nl+1:])
		}
	}
	lines := make([]string, len(quoted))
	for i, q := range quoted {
		lines[i] = indent + q + ","
	}
	block := strings.Join(lines, eol)

	// Insert the new items first: their position is after the comma fix-up.
	var out string
	nl := strings.LastIndex(text[:close], "\n")
	if nl >= open && strings.TrimSpace(text[nl+1:close]) == "" {
		out = text[:nl+1] + block + eol + text[nl+1:]
	} else {
		out = text[:close] + eol + block + eol + text[close:]
	}
	if lastEnd >= 0 && !commaAfter {
		out = out[:lastEnd] + "," + out[lastEnd:]
	}
	return out
}

// prependToArray inserts the quoted items before the first item of the
// non-empty array value of e.
func prependToArray(text string, e docEntry, quoted []string, eol string) string {
	first := e.items[0]
	open, close := e.valStart, e.valEnd-1
	if !strings.Contains(text[open+1:close], "\n") {
		return text[:first.start] + strings.Join(quoted, ", ") + ", " + text[first.start:]
	}
	lineStart := strings.LastIndex(text[:first.start], "\n") + 1
	if lineStart > open && strings.TrimSpace(text[lineStart:first.start]) == "" {
		indent := text[lineStart:first.start]
		var b strings.Builder
		for _, q := range quoted {
			b.WriteString(indent + q + "," + eol)
		}
		return text[:lineStart] + b.String() + text[lineStart:]
	}
	return text[:first.start] + strings.Join(quoted, ", ") + ", " + text[first.start:]
}

// removeArrayItems deletes the items at the given indexes (ascending) from the
// array value of e. A comment on a removed item stays as a full-line comment.
func removeArrayItems(text string, e docEntry, remove []int, eol string) string {
	for k := len(remove) - 1; k >= 0; k-- {
		it := e.items[remove[k]]
		lineStart := strings.LastIndex(text[:it.start], "\n") + 1
		lnEnd := lineEnd(text, it.end)
		aloneBefore := strings.TrimSpace(text[lineStart:it.start]) == ""
		rest := text[it.end:lnEnd]
		if it.comment.ok() {
			rest = text[it.end:it.comment.start]
		}
		aloneAfter := strings.Trim(rest, " \t\r,") == ""
		if aloneBefore && aloneAfter && lineStart > e.valStart {
			if it.comment.ok() {
				// Keep the comment, dropping only the item and its comma.
				text = text[:it.start] + text[it.comment.start:]
			} else if lnEnd < len(text) {
				text = text[:lineStart] + text[lnEnd+1:]
			} else {
				text = text[:lineStart]
			}
			continue
		}
		// The item shares its line: remove it with one adjacent comma.
		start, end := it.start, it.end
		after := skipSpaceTab(text, end)
		if after < len(text) && text[after] == ',' {
			end = skipSpaceTab(text, after+1)
		} else {
			back := start
			for back > 0 && (text[back-1] == ' ' || text[back-1] == '\t') {
				back--
			}
			if back > 0 && text[back-1] == ',' {
				start = back - 1
			}
		}
		text = text[:start] + text[end:]
	}
	return text
}
