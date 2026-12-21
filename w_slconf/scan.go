// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_slconf

import (
	"errors"
	"fmt"
	"strings"

	toml "github.com/pelletier/go-toml/v2"
)

// This file holds a small TOML scanner that records where things are in the
// text (table headers, keys, values, array items and trailing comments)
// without building a value tree. It exists so that files can be edited in
// place and so that comments can be tied to the key they follow. It assumes
// the text is valid TOML in the shapes slconf uses; callers parse the text
// with a real TOML parser first.

// span is a half-open byte range [start, end). A negative start means none.
type span struct{ start, end int }

var noSpan = span{-1, -1}

func (s span) ok() bool { return s.start >= 0 }

type docKind int

const (
	entryTable      docKind = iota // [a.b]
	entryArrayTable                // [[a.b]]
	entryKey                       // key = value
)

// docItem is one element of an array value.
type docItem struct {
	start, end int  // the item's text
	comment    span // trailing comment on the item's line (from the '#')
	isStr      bool
	str        string // decoded value when isStr
}

// docEntry is a table header or a key/value line (possibly spanning lines).
type docEntry struct {
	kind  docKind
	start int // first byte of the entry's first line
	end   int // end of its last line, before the newline
	// path is the table path for headers and the (possibly dotted) key parts
	// for keys, as written.
	path []string
	// table is the path of the enclosing table for keys.
	table        []string
	inArrayTable bool

	valStart, valEnd int
	isArray          bool
	isInline         bool // inline table value
	items            []docItem
	isStr            bool
	str              string
	comment          span // trailing comment after the value or header
}

// scanDocument indexes text. On a malformed document it returns the entries
// found before the problem along with the error.
func scanDocument(text string) ([]docEntry, error) {
	var entries []docEntry
	var table []string
	inArrayTable := false
	i := 0
	for {
		i = skipSpaceNewline(text, i)
		if i >= len(text) {
			return entries, nil
		}
		lineStart := strings.LastIndexByte(text[:i], '\n') + 1
		switch text[i] {
		case '#':
			i = skipComment(text, i)
		case '[':
			e, err := scanHeader(text, i, lineStart)
			if err != nil {
				return entries, err
			}
			table, inArrayTable = e.path, e.kind == entryArrayTable
			entries = append(entries, e)
			i = e.end
		default:
			e, err := scanKeyValue(text, i, lineStart)
			if err != nil {
				return entries, err
			}
			e.table = table
			e.inArrayTable = inArrayTable
			entries = append(entries, e)
			i = e.end
		}
	}
}

func scanHeader(text string, i, lineStart int) (docEntry, error) {
	e := docEntry{kind: entryTable, start: lineStart, comment: noSpan}
	j := i + 1
	if j < len(text) && text[j] == '[' {
		e.kind = entryArrayTable
		j++
	}
	path, j, err := parseKeyPath(text, j)
	if err != nil {
		return e, err
	}
	e.path = path
	if j >= len(text) || text[j] != ']' {
		return e, fmt.Errorf("table header at byte %d is not closed", i)
	}
	j++
	if e.kind == entryArrayTable {
		if j >= len(text) || text[j] != ']' {
			return e, fmt.Errorf("array table header at byte %d is not closed", i)
		}
		j++
	}
	return finishLine(text, j, &e)
}

func scanKeyValue(text string, i, lineStart int) (docEntry, error) {
	e := docEntry{kind: entryKey, start: lineStart, comment: noSpan}
	path, j, err := parseKeyPath(text, i)
	if err != nil {
		return e, err
	}
	e.path = path
	j = skipSpaceTab(text, j)
	if j >= len(text) || text[j] != '=' {
		return e, fmt.Errorf("key at byte %d has no value", i)
	}
	j = skipSpaceTab(text, j+1)
	if j >= len(text) {
		return e, fmt.Errorf("key at byte %d has no value", i)
	}
	v, err := scanValue(text, j)
	if err != nil {
		return e, err
	}
	e.valStart, e.valEnd = j, v.end
	e.isArray, e.isInline, e.items, e.isStr, e.str = v.isArray, v.isInline, v.items, v.isStr, v.str
	return finishLine(text, v.end, &e)
}

// finishLine accepts spaces and an optional comment after an entry and sets
// the entry's end to the end of that line.
func finishLine(text string, j int, e *docEntry) (docEntry, error) {
	j = skipSpaceTab(text, j)
	if j < len(text) && text[j] == '#' {
		end := lineEnd(text, j)
		e.comment = span{j, end}
		j = end
	}
	// The entry ends on the line where its value finished, which for
	// multi-line values is later than the line it started on.
	e.end = lineEnd(text, j)
	if rest := strings.TrimSpace(text[j:e.end]); rest != "" {
		return *e, fmt.Errorf("unexpected text %q after entry at byte %d", rest, j)
	}
	return *e, nil
}

type valueInfo struct {
	end      int
	isArray  bool
	isInline bool
	items    []docItem
	isStr    bool
	str      string
}

func scanValue(text string, i int) (valueInfo, error) {
	if i >= len(text) {
		return valueInfo{}, errors.New("missing value")
	}
	switch c := text[i]; c {
	case '"', '\'':
		end := skipString(text, i)
		lit := text[i:end]
		delim := strings.Repeat(string(c), 3)
		if strings.HasPrefix(lit, delim) {
			if len(lit) < 6 || !strings.HasSuffix(lit, delim) {
				return valueInfo{}, fmt.Errorf("string at byte %d is not closed", i)
			}
		} else if len(lit) < 2 || lit[len(lit)-1] != c {
			return valueInfo{}, fmt.Errorf("string at byte %d is not closed", i)
		}
		s, ok := decodeStringLiteral(lit)
		if !ok {
			return valueInfo{}, fmt.Errorf("string at byte %d cannot be decoded", i)
		}
		return valueInfo{end: end, isStr: true, str: s}, nil
	case '[':
		return scanArray(text, i)
	case '{':
		end := findArrayClose(text, i)
		if end < 0 {
			return valueInfo{}, fmt.Errorf("inline table at byte %d is not closed", i)
		}
		return valueInfo{end: end + 1, isInline: true}, nil
	}
	end := i
	for end < len(text) && !strings.ContainsRune("\n#,]}", rune(text[end])) {
		end++
	}
	for end > i && strings.ContainsRune(" \t\r", rune(text[end-1])) {
		end--
	}
	if end == i {
		return valueInfo{}, fmt.Errorf("missing value at byte %d", i)
	}
	return valueInfo{end: end}, nil
}

func scanArray(text string, i int) (valueInfo, error) {
	v := valueInfo{isArray: true}
	j := i + 1
	for {
		j = skipFiller(text, j)
		if j >= len(text) {
			return v, fmt.Errorf("array at byte %d is not closed", i)
		}
		if text[j] == ']' {
			v.end = j + 1
			return v, nil
		}
		iv, err := scanValue(text, j)
		if err != nil {
			return v, err
		}
		item := docItem{start: j, end: iv.end, comment: noSpan, isStr: iv.isStr, str: iv.str}
		k := skipSpaceTab(text, iv.end)
		if k < len(text) && text[k] == ',' {
			k = skipSpaceTab(text, k+1)
		}
		if k < len(text) && text[k] == '#' {
			ce := lineEnd(text, k)
			item.comment = span{k, ce}
			k = ce
		}
		v.items = append(v.items, item)
		j = k
	}
}

// decodeStringLiteral decodes a complete TOML string literal.
func decodeStringLiteral(lit string) (string, bool) {
	switch {
	case strings.HasPrefix(lit, `"""`), strings.HasPrefix(lit, `'''`):
		var out struct {
			X string `toml:"x"`
		}
		if err := toml.Unmarshal([]byte("x = "+lit), &out); err != nil {
			return "", false
		}
		return out.X, true
	case lit[0] == '"':
		return unquoteBasic(lit[1 : len(lit)-1])
	default:
		return lit[1 : len(lit)-1], true
	}
}

// parseKeyPath reads a possibly dotted key (bare or quoted parts) starting at
// i and returns the parts and the index after the key.
func parseKeyPath(text string, i int) ([]string, int, error) {
	var parts []string
	for {
		i = skipSpaceTab(text, i)
		if i >= len(text) {
			return nil, i, errors.New("missing key")
		}
		switch c := text[i]; {
		case c == '"' || c == '\'':
			end := skipString(text, i)
			if end-i < 2 || text[end-1] != c {
				return nil, i, fmt.Errorf("quoted key at byte %d is not closed", i)
			}
			part, ok := decodeStringLiteral(text[i:end])
			if !ok {
				return nil, i, fmt.Errorf("quoted key at byte %d cannot be decoded", i)
			}
			parts = append(parts, part)
			i = end
		default:
			start := i
			for i < len(text) && isBareKeyChar(text[i]) {
				i++
			}
			if i == start {
				return nil, i, fmt.Errorf("unexpected %q at byte %d, expected a key", text[i], i)
			}
			parts = append(parts, text[start:i])
		}
		i = skipSpaceTab(text, i)
		if i < len(text) && text[i] == '.' {
			i++
			continue
		}
		return parts, i, nil
	}
}

func isBareKeyChar(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '-'
}

func skipSpaceTab(s string, i int) int {
	for i < len(s) && (s[i] == ' ' || s[i] == '\t') {
		i++
	}
	return i
}

// skipSpaceNewline skips blank space and line breaks (not comments).
func skipSpaceNewline(s string, i int) int {
	for i < len(s) && (s[i] == ' ' || s[i] == '\t' || s[i] == '\r' || s[i] == '\n') {
		i++
	}
	return i
}

// skipFiller skips whitespace, comments and commas between array items.
func skipFiller(s string, i int) int {
	for i < len(s) {
		switch s[i] {
		case ' ', '\t', '\r', '\n', ',':
			i++
		case '#':
			i = skipComment(s, i)
		default:
			return i
		}
	}
	return i
}

// lineEnd returns the index of the newline at or after i, or len(s).
func lineEnd(s string, i int) int {
	if nl := strings.IndexByte(s[i:], '\n'); nl >= 0 {
		return i + nl
	}
	return len(s)
}

// commentText returns the text of a comment span without the leading '#' and
// surrounding space.
func commentText(text string, s span) string {
	return strings.TrimSpace(text[s.start+1 : s.end])
}
