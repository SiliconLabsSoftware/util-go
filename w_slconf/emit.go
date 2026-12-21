// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_slconf

import (
	"fmt"
	"math"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"time"
)

// WriteOptions controls how a tree is written.
type WriteOptions struct {
	// Header is written at the top of the file as comment lines. Lines that do
	// not start with # get a "# " prefix. Empty means no header.
	Header string
	// CategoryOrder lists top-level tables (namespaces) that are written first,
	// in this order, before the remaining top-level tables in alphabetical
	// order. Names that are absent from the data are skipped. Nil means all
	// top-level tables are alphabetical. Sub-tables always follow their parent
	// in alphabetical order. See CoreFirstOrder.
	CategoryOrder []string
	// InlineLists writes every non-empty list on one line as [ "a", "b" ]
	// instead of one item per line. Comments attached to list items cannot be
	// written in this form and are dropped.
	InlineLists bool
}

// CoreFirstOrder is a CategoryOrder that writes core first, then slc, then
// everything else alphabetically.
var CoreFirstOrder = []string{"core", "slc"}

// Marshal renders d as slconf text. The layout is deterministic: keys are
// sorted (include first at the top level), scalar keys precede sub-tables,
// non-empty lists are written one item per line (unless WriteOptions.InlineLists
// is set), top-level tables follow WriteOptions.CategoryOrder, and strings are
// always double quoted. When comments is not nil, the trailing comment of each string
// value found in it is written after that value.
func Marshal(d Data, comments Comments, opts WriteOptions) ([]byte, error) {
	e := &emitter{comments: comments, opts: opts}
	e.b.WriteString(commentHeader(opts.Header))
	if err := e.table(nil, d); err != nil {
		return nil, err
	}
	return []byte(e.b.String()), nil
}

type emitter struct {
	b        strings.Builder
	comments Comments
	opts     WriteOptions
}

func (e *emitter) table(path []string, m Data) error {
	var scalars, tables []string
	for k, v := range m {
		if _, isTable := AsMap(normalizeValue(v)); isTable {
			tables = append(tables, k)
		} else {
			scalars = append(scalars, k)
		}
	}
	sort.Strings(tables)
	if len(path) == 0 {
		tables = e.orderCategories(tables)
	}
	sort.Slice(scalars, func(i, j int) bool {
		if len(path) == 0 {
			if (scalars[i] == KeyInclude) != (scalars[j] == KeyInclude) {
				return scalars[i] == KeyInclude
			}
		}
		return scalars[i] < scalars[j]
	})

	if len(path) > 0 && (len(scalars) > 0 || len(tables) == 0) {
		if e.b.Len() > 0 {
			e.b.WriteByte('\n')
		}
		e.b.WriteString("[" + joinKeys(path) + "]\n")
	}
	for _, k := range scalars {
		if err := e.keyValue(path, k, m[k]); err != nil {
			return err
		}
	}
	for _, k := range tables {
		sub, _ := AsMap(normalizeValue(m[k]))
		if err := e.table(append(append([]string(nil), path...), k), sub); err != nil {
			return err
		}
	}
	return nil
}

// orderCategories moves the tables named in opts.CategoryOrder to the front,
// in that order. tables must already be sorted.
func (e *emitter) orderCategories(tables []string) []string {
	if len(e.opts.CategoryOrder) == 0 {
		return tables
	}
	present := make(map[string]bool, len(tables))
	for _, t := range tables {
		present[t] = true
	}
	out := make([]string, 0, len(tables))
	placed := map[string]bool{}
	for _, name := range e.opts.CategoryOrder {
		if present[name] && !placed[name] {
			out = append(out, name)
			placed[name] = true
		}
	}
	for _, t := range tables {
		if !placed[t] {
			out = append(out, t)
		}
	}
	return out
}

func (e *emitter) keyValue(path []string, key string, v any) error {
	namespace := strings.Join(path, ".")
	v = normalizeValue(v)
	if list, ok := v.([]any); ok && len(list) > 0 && !e.opts.InlineLists {
		e.b.WriteString(formatKey(key) + " = [\n")
		for _, item := range list {
			text, err := inlineValue(item)
			if err != nil {
				return fmt.Errorf("%s: %w", key, err)
			}
			e.b.WriteString("  " + text + ",")
			e.b.WriteString(e.commentFor(namespace, key, item))
			e.b.WriteByte('\n')
		}
		e.b.WriteString("]\n")
		return nil
	}
	text, err := inlineValue(v)
	if err != nil {
		return fmt.Errorf("%s: %w", key, err)
	}
	e.b.WriteString(formatKey(key) + " = " + text + e.commentFor(namespace, key, v) + "\n")
	return nil
}

func (e *emitter) commentFor(namespace, key string, v any) string {
	s, ok := v.(string)
	if !ok || e.comments == nil {
		return ""
	}
	c, ok := e.comments[CommentKey(namespace, key, s)]
	if !ok {
		return ""
	}
	return " # " + strings.NewReplacer("\r", " ", "\n", " ").Replace(c)
}

func joinKeys(path []string) string {
	parts := make([]string, len(path))
	for i, p := range path {
		parts[i] = formatKey(p)
	}
	return strings.Join(parts, ".")
}

func formatKey(k string) string {
	if k == "" {
		return `""`
	}
	for _, r := range k {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_' || r == '-') {
			return quoteString(k)
		}
	}
	return k
}

// normalizeValue converts typed slices and maps (for example []string) to the
// canonical []any and Data shapes.
func normalizeValue(v any) any {
	switch t := v.(type) {
	case nil, string, bool, []any, Data, map[string]any, time.Time:
		return v
	case []string:
		return stringsToAny(t)
	}
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Slice, reflect.Array:
		out := make([]any, rv.Len())
		for i := range out {
			out[i] = rv.Index(i).Interface()
		}
		return out
	case reflect.Map:
		if rv.Type().Key().Kind() != reflect.String {
			return v
		}
		out := Data{}
		for _, k := range rv.MapKeys() {
			out[k.String()] = rv.MapIndex(k).Interface()
		}
		return out
	}
	return v
}

// inlineValue renders a value on one line.
func inlineValue(v any) (string, error) {
	v = normalizeValue(v)
	switch t := v.(type) {
	case nil:
		return "", fmt.Errorf("%w: nil", ErrUnsupportedValue)
	case string:
		return quoteString(t), nil
	case bool:
		return strconv.FormatBool(t), nil
	case time.Time:
		return t.Format(time.RFC3339Nano), nil
	case []any:
		parts := make([]string, len(t))
		for i, item := range t {
			s, err := inlineValue(item)
			if err != nil {
				return "", err
			}
			parts[i] = s
		}
		if len(parts) == 0 {
			return "[]", nil
		}
		return "[ " + strings.Join(parts, ", ") + " ]", nil
	case Data, map[string]any:
		m, _ := AsMap(t)
		keys := make([]string, 0, len(m))
		for k := range m {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		parts := make([]string, len(keys))
		for i, k := range keys {
			s, err := inlineValue(m[k])
			if err != nil {
				return "", err
			}
			parts[i] = formatKey(k) + " = " + s
		}
		if len(parts) == 0 {
			return "{}", nil
		}
		return "{ " + strings.Join(parts, ", ") + " }", nil
	case float32:
		return formatFloat(float64(t)), nil
	case float64:
		return formatFloat(t), nil
	case fmt.Stringer:
		// go-toml local date/time types render as valid TOML.
		return t.String(), nil
	}
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.FormatInt(rv.Int(), 10), nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return strconv.FormatUint(rv.Uint(), 10), nil
	}
	return "", fmt.Errorf("%w: %T", ErrUnsupportedValue, v)
}

func formatFloat(f float64) string {
	switch {
	case math.IsNaN(f):
		return "nan"
	case math.IsInf(f, 1):
		return "inf"
	case math.IsInf(f, -1):
		return "-inf"
	}
	s := strconv.FormatFloat(f, 'g', -1, 64)
	if !strings.ContainsAny(s, ".eE") {
		s += ".0"
	}
	return s
}

// quoteString renders s as a TOML basic string.
func quoteString(s string) string {
	var b strings.Builder
	b.Grow(len(s) + 2)
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\b':
			b.WriteString(`\b`)
		case '\t':
			b.WriteString(`\t`)
		case '\n':
			b.WriteString(`\n`)
		case '\f':
			b.WriteString(`\f`)
		case '\r':
			b.WriteString(`\r`)
		default:
			if r < 0x20 || r == 0x7f {
				fmt.Fprintf(&b, `\u%04X`, r)
			} else {
				b.WriteRune(r)
			}
		}
	}
	b.WriteByte('"')
	return b.String()
}
