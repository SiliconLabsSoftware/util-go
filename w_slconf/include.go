// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_slconf

import (
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"strings"
)

// EnsureInclude makes sure the top-level include array of the file at
// filePath lists includePath. The file is edited as text, so every other line
// and comment is preserved:
//
//   - a missing file is created holding only the include array;
//   - a file without an include key gets one ahead of its first table;
//   - an existing single-line or multiline array gets the entry added, after
//     fixing up the comma of the previous last item;
//   - an entry already present (compared after normalizing slashes and ".")
//     leaves the file untouched.
//
// includePath is written as given: make it relative to the file first if that
// is what you want. header is written as comments at the top of a file this
// call creates. It reports whether the file was changed. An include key that
// is not an array, or an array this editor cannot parse, fails with
// ErrCorrupted.
func EnsureInclude(filePath, includePath, header string) (bool, error) {
	return defaultHandler.EnsureInclude(filePath, includePath, header)
}

// EnsureInclude is the Handler form of EnsureInclude.
func (h *Handler) EnsureInclude(filePath, includePath, header string) (bool, error) {
	content, err := h.fs.ReadFile(filePath)
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			return false, err
		}
		text := commentHeader(header) + "include = [\n  " + quoteString(includePath) + "\n]\n"
		return true, h.writeBytes(filePath, []byte(text))
	}
	out, added, err := addInclude(string(content), includePath)
	if err != nil {
		return false, fmt.Errorf("%w: %s: %w", ErrCorrupted, filePath, err)
	}
	if !added {
		return false, nil
	}
	return true, h.writeBytes(filePath, []byte(out))
}

func skipComment(s string, i int) int {
	for i < len(s) && s[i] != '\n' {
		i++
	}
	return i
}

// skipString returns the index just past the string that opens at s[i]. An
// unterminated single-line string stops at the end of its line.
func skipString(s string, i int) int {
	q := s[i]
	if delim := strings.Repeat(string(q), 3); strings.HasPrefix(s[i:], delim) {
		j := i + 3
		for j < len(s) {
			if q == '"' && s[j] == '\\' {
				j += 2
				continue
			}
			if strings.HasPrefix(s[j:], delim) {
				j += 3
				for j < len(s) && s[j] == q {
					j++
				}
				return j
			}
			j++
		}
		return len(s)
	}
	j := i + 1
	for j < len(s) {
		switch {
		case s[j] == '\n':
			return j
		case q == '"' && s[j] == '\\':
			j += 2
		case s[j] == q:
			return j + 1
		default:
			j++
		}
	}
	return len(s)
}

// findArrayClose returns the index of the bracket that closes the array
// opened at s[open], or -1.
func findArrayClose(s string, open int) int {
	depth := 0
	for i := open; i < len(s); {
		switch s[i] {
		case '"', '\'':
			i = skipString(s, i)
		case '#':
			i = skipComment(s, i)
		case '[', '{':
			depth++
			i++
		case ']', '}':
			depth--
			if depth == 0 {
				return i
			}
			i++
		default:
			i++
		}
	}
	return -1
}

// normalizeInclude reduces an include entry to the form used to compare
// entries: backslashes are separators, "." and ".." are collapsed, and a UNC
// prefix (\\server\share) is kept distinct from a rooted path. Verbatim
// paths compare as written.
func normalizeInclude(s string) string {
	if isVerbatimPath(s) {
		return s
	}
	return cleanSlashPath(strings.ReplaceAll(s, `\`, "/"))
}

// addInclude returns text with item added to its include array.
func addInclude(text, item string) (string, bool, error) {
	if _, err := parseData("include", []byte(text)); err != nil {
		return "", false, err
	}
	entries, err := scanDocument(text)
	if err != nil {
		return "", false, err
	}
	var inc *docEntry
	firstTable := -1
	for i := range entries {
		e := &entries[i]
		switch {
		case e.kind != entryKey:
			if firstTable < 0 {
				firstTable = e.start
			}
		case len(e.table) == 0 && len(e.path) == 1 && strings.EqualFold(e.path[0], KeyInclude):
			inc = e
		}
	}
	quoted := quoteString(item)

	var out string
	if inc == nil {
		out = insertIncludeKey(text, firstTable, "include = [\n  "+quoted+"\n]\n")
	} else {
		if !inc.isArray {
			return "", false, errors.New("include is not an array")
		}
		want := normalizeInclude(item)
		for _, it := range inc.items {
			if !it.isStr {
				return "", false, errors.New("include entries must be strings")
			}
			if normalizeInclude(it.str) == want {
				return text, false, nil
			}
		}
		out = addToIncludeArray(text, inc, quoted)
	}

	// Never write a file that does not read back with the entry in place.
	data, err := parseData("include", []byte(out))
	if err != nil {
		return "", false, fmt.Errorf("adding %q would make the file invalid: %w", item, err)
	}
	list, err := stringList(data[KeyInclude])
	if err != nil || !slices.ContainsFunc(list, func(s string) bool { return normalizeInclude(s) == normalizeInclude(item) }) {
		return "", false, fmt.Errorf("adding %q would not produce a readable include list", item)
	}
	return out, true, nil
}

// insertIncludeKey places block ahead of the first table, keeping any comment
// block directly above that table attached to it. A comment block that starts
// the file is treated as the file's header and stays first. Without a table
// the block goes at the end of the file.
func insertIncludeKey(text string, firstTable int, block string) string {
	if firstTable >= 0 {
		at := firstTable
		for at > 0 {
			prevStart := strings.LastIndexByte(text[:at-1], '\n') + 1
			if !strings.HasPrefix(strings.TrimSpace(text[prevStart:at]), "#") {
				break
			}
			at = prevStart
		}
		if at == 0 {
			// The comments run from the top of the file: a file header.
			at = firstTable
		}
		return text[:at] + block + "\n" + text[at:]
	}
	prefix := text
	if prefix != "" && !strings.HasSuffix(prefix, "\n") {
		prefix += "\n"
	}
	if prefix != "" {
		prefix += "\n"
	}
	return prefix + block
}

// addToIncludeArray appends the quoted item to the include array entry e,
// keeping the array's layout and every comment in it.
func addToIncludeArray(text string, e *docEntry, quoted string) string {
	open, close := e.valStart, e.valEnd-1
	inner := text[open+1 : close]
	if !strings.Contains(inner, "\n") {
		trimmed := strings.TrimSpace(inner)
		lead := inner[:len(inner)-len(strings.TrimLeft(inner, " \t"))]
		trail := inner[len(strings.TrimRight(inner, " \t")):]
		var body string
		switch {
		case trimmed == "":
			body = quoted
		case strings.HasSuffix(trimmed, ","):
			body = trimmed + " " + quoted
		default:
			body = trimmed + ", " + quoted
		}
		return text[:open+1] + lead + body + trail + text[close:]
	}

	lastEnd, commaAfter := -1, false
	if n := len(e.items); n > 0 {
		last := e.items[n-1]
		lastEnd = last.end
		for k := last.end; k < close; {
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
			line := text[nl+1:]
			indent = line[:len(line)-len(strings.TrimLeft(line, " \t"))]
		}
	}

	// Insert the new item first: its position is after the comma fix-up.
	var out string
	nl := strings.LastIndex(text[:close], "\n")
	if nl >= open && strings.TrimSpace(text[nl+1:close]) == "" {
		out = text[:nl+1] + indent + quoted + ",\n" + text[nl+1:]
	} else {
		out = text[:close] + "\n" + indent + quoted + ",\n" + text[close:]
	}
	if lastEnd >= 0 && !commaAfter {
		out = out[:lastEnd] + "," + out[lastEnd:]
	}
	return out
}
