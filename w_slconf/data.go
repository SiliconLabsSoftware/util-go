// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_slconf

import (
	"fmt"
	"slices"
	"sort"
	"strings"
)

// Data is a parsed slconf tree: a TOML table whose values are strings, bools,
// int64s, float64s, date/time values, []any lists, and nested Data tables.
type Data map[string]any

// AsMap reports whether v is a table and returns it as Data.
func AsMap(v any) (Data, bool) {
	switch t := v.(type) {
	case Data:
		return t, true
	case map[string]any:
		return Data(t), true
	default:
		return nil, false
	}
}

func asSlice(v any) ([]any, bool) {
	switch t := v.(type) {
	case []any:
		return t, true
	case []string:
		out := make([]any, len(t))
		for i, s := range t {
			out[i] = s
		}
		return out, true
	default:
		return nil, false
	}
}

// Clone returns a deep copy of d.
func (d Data) Clone() Data { return deepCopyMap(d) }

func deepCopyMap(m Data) Data {
	out := make(Data, len(m))
	for k, v := range m {
		out[k] = deepCopy(v)
	}
	return out
}

// deepCopy copies tables and lists. Tables always come back as Data and
// string lists as []any so a tree has one shape regardless of its source.
func deepCopy(v any) any {
	if m, ok := AsMap(v); ok {
		return deepCopyMap(m)
	}
	if s, ok := asSlice(v); ok {
		out := make([]any, len(s))
		for i := range s {
			out[i] = deepCopy(s[i])
		}
		return out
	}
	return v
}

// Merge returns a new tree holding d overlaid with other. Tables merge
// recursively; table (namespace) names are matched case insensitively and the
// merged table keeps d's spelling, while option names match exactly. Any other value in other (including a list) replaces the value
// in d. Neither input is modified. The reserved prepend table is treated like
// any other table; it is applied only by ResolveFile and ResolveIncludes.
func (d Data) Merge(other Data) Data { return mergeMaps(d, other, false) }

// MergeAppend is like Merge but lists present in both trees are concatenated
// (d's items first, then other's) instead of replaced. Use it to combine
// independently generated files, such as the slconf of several install
// engines, into one.
func (d Data) MergeAppend(other Data) Data { return mergeMaps(d, other, true) }

func mergeMaps(dst, src Data, appendLists bool) Data {
	out := deepCopyMap(dst)
	for k, v := range src {
		key, ok := mergeKey(out, k, v)
		if !ok {
			out[k] = deepCopy(v)
			continue
		}
		out[key] = mergeValue(out[key], v, appendLists)
	}
	return out
}

// mergeKey finds the key in dst that v merges into. Option names match
// exactly; a table also matches a table of the same name in another case
// (namespace names are case insensitive), and then keeps dst's spelling.
func mergeKey(dst Data, k string, v any) (string, bool) {
	if _, ok := dst[k]; ok {
		return k, true
	}
	if _, isTable := AsMap(v); !isTable {
		return "", false
	}
	for existing, ev := range dst {
		if _, isTable := AsMap(ev); isTable && strings.EqualFold(existing, k) {
			return existing, true
		}
	}
	return "", false
}

func mergeValue(dst, src any, appendLists bool) any {
	dstMap, dstOK := AsMap(dst)
	srcMap, srcOK := AsMap(src)
	if dstOK && srcOK {
		return mergeMaps(dstMap, srcMap, appendLists)
	}
	if appendLists {
		dstList, dstOK := asSlice(dst)
		srcList, srcOK := asSlice(src)
		if dstOK && srcOK {
			out := make([]any, 0, len(dstList)+len(srcList))
			for _, item := range dstList {
				out = append(out, deepCopy(item))
			}
			for _, item := range srcList {
				out = append(out, deepCopy(item))
			}
			return out
		}
	}
	return deepCopy(src)
}

// normalizeCase lower cases every top-level key and the name of every table
// at every depth, including inside the prepend table, as the specification
// requires for namespaces. Colliding names are merged. Option names (keys of
// scalar and list values below the top level) are left alone.
func normalizeCase(in Data) Data {
	out := make(Data, len(in))
	for k, v := range in {
		lk := strings.ToLower(k)
		v = lowerTableNames(v)
		if existing, ok := out[lk]; ok {
			out[lk] = mergeValue(existing, v, false)
			continue
		}
		out[lk] = v
	}
	return out
}

// lowerTableNames returns v with the names of all nested tables lower cased.
func lowerTableNames(v any) any {
	m, ok := AsMap(v)
	if !ok {
		return v
	}
	out := make(Data, len(m))
	for k, child := range m {
		if _, isTable := AsMap(child); isTable {
			lk := strings.ToLower(k)
			child = lowerTableNames(child)
			if existing, dup := out[lk]; dup {
				out[lk] = mergeValue(existing, child, false)
				continue
			}
			out[lk] = child
			continue
		}
		out[k] = child
	}
	return out
}

// findKey returns the actual key in m that matches name: exact, then lower
// case, then any case-insensitive match.
func findKey(m Data, name string) (string, bool) {
	if _, ok := m[name]; ok {
		return name, true
	}
	if lower := strings.ToLower(name); lower != name {
		if _, ok := m[lower]; ok {
			return lower, true
		}
	}
	for k := range m {
		if strings.EqualFold(k, name) {
			return k, true
		}
	}
	return "", false
}

// Namespace returns the table for a namespace. Namespace names are case
// insensitive. A dotted name such as "mytool.other" selects a nested table.
func (d Data) Namespace(namespace string) (Data, bool) {
	if key, ok := findKey(d, namespace); ok {
		if m, ok := AsMap(d[key]); ok {
			return m, true
		}
		return nil, false
	}
	if !strings.Contains(namespace, ".") {
		return nil, false
	}
	cur := d
	for _, part := range strings.Split(namespace, ".") {
		key, ok := findKey(cur, part)
		if !ok {
			return nil, false
		}
		next, ok := AsMap(cur[key])
		if !ok {
			return nil, false
		}
		cur = next
	}
	return cur, true
}

// ensureNamespace returns the table for namespace, creating it (and any
// parents of a dotted name) when missing.
func (d Data) ensureNamespace(namespace string) (Data, error) {
	if key, ok := findKey(d, namespace); ok {
		m, ok := AsMap(d[key])
		if !ok {
			return nil, fmt.Errorf("slconf namespace %q is not a table", namespace)
		}
		d[key] = m
		return m, nil
	}
	cur := d
	parts := []string{namespace}
	if strings.Contains(namespace, ".") {
		parts = strings.Split(namespace, ".")
	}
	for _, part := range parts {
		key, ok := findKey(cur, part)
		if !ok {
			key = strings.ToLower(part)
			cur[key] = Data{}
		}
		next, ok := AsMap(cur[key])
		if !ok {
			return nil, fmt.Errorf("slconf namespace %q is not a table", namespace)
		}
		cur[key] = next
		cur = next
	}
	return cur, nil
}

// Walk calls fn on every scalar value (strings, numbers, bools, date/times)
// in the tree, including those inside lists, and replaces the value with the
// result. Tables and lists are traversed, not passed to fn. d is modified in
// place; Clone first to keep the original.
func (d Data) Walk(fn func(value any) any) { walkMap(d, fn) }

func walkMap(m Data, fn func(any) any) {
	for k, v := range m {
		m[k] = walkValue(v, fn)
	}
}

func walkValue(v any, fn func(any) any) any {
	if m, ok := AsMap(v); ok {
		walkMap(m, fn)
		return m
	}
	if s, ok := asSlice(v); ok {
		out := make([]any, len(s))
		for i := range s {
			out[i] = walkValue(s[i], fn)
		}
		return out
	}
	return fn(v)
}

// WalkStrings is Walk restricted to string values. It is the hook for
// rewriting paths (for example stripping a Windows UNC prefix) before a write.
func (d Data) WalkStrings(fn func(string) string) {
	d.Walk(func(v any) any {
		if s, ok := v.(string); ok {
			return fn(s)
		}
		return v
	})
}

// AllStrings returns every distinct string value in the tree (including list
// elements), sorted. Values are returned as written: nothing is classified
// as a path or cleaned.
func (d Data) AllStrings() []string {
	seen := map[string]struct{}{}
	var visit func(v any)
	visit = func(v any) {
		if m, ok := AsMap(v); ok {
			for _, x := range m {
				visit(x)
			}
			return
		}
		if s, ok := asSlice(v); ok {
			for _, x := range s {
				visit(x)
			}
			return
		}
		if s, ok := v.(string); ok {
			seen[s] = struct{}{}
		}
	}
	visit(d)
	out := make([]string, 0, len(seen))
	for s := range seen {
		out = append(out, s)
	}
	sort.Strings(out)
	return out
}

// SortStringLists sorts, in place, every list in the tree whose items are all
// strings. Lists nested inside lists are not visited.
func (d Data) SortStringLists() { sortStringLists(d) }

func sortStringLists(m Data) {
	for k, v := range m {
		if sub, ok := AsMap(v); ok {
			sortStringLists(sub)
			continue
		}
		list, ok := v.([]any)
		if !ok {
			if s, isStrs := v.([]string); isStrs {
				slices.Sort(s)
			}
			continue
		}
		strs := make([]string, len(list))
		all := true
		for i, item := range list {
			s, isStr := item.(string)
			if !isStr {
				all = false
				break
			}
			strs[i] = s
		}
		if !all {
			continue
		}
		slices.Sort(strs)
		for i, s := range strs {
			list[i] = s
		}
		m[k] = list
	}
}

// ListOp selects a list modification.
type ListOp int

const (
	// ListSet replaces the list with the given values.
	ListSet ListOp = iota
	// ListAppend adds the values after the existing items.
	ListAppend
	// ListPrepend adds the values before the existing items.
	ListPrepend
	// ListRemove removes every item equal to one of the values.
	ListRemove
	// ListAddUnique appends each value that is not already in the list.
	ListAddUnique
)

// ApplyListOp modifies the list at namespace.key, creating the namespace and
// key as needed. A string value is treated as a list of one item.
//
//   - ListSet replaces whatever value is there (even a non-list) with the
//     values; with no values it sets an empty list, which clears an inherited
//     list.
//   - The other operations with no values change nothing and create nothing.
//   - ListRemove on a missing namespace or key, or on a string that is not one
//     of the values, changes nothing (the string stays a string).
//   - Any other non-list value fails the other operations with ErrNotList.
func (d Data) ApplyListOp(namespace, key string, op ListOp, values ...string) error {
	if op < ListSet || op > ListAddUnique {
		return fmt.Errorf("unknown list operation %d", op)
	}
	if op != ListSet && len(values) == 0 {
		return nil
	}

	var ns Data
	if op == ListRemove {
		found, ok := d.Namespace(namespace)
		if !ok {
			return nil
		}
		ns = found
		existing, has := ns[key]
		if !has {
			return nil
		}
		if s, isString := existing.(string); isString && !slices.Contains(values, s) {
			return nil
		}
	} else {
		created, err := d.ensureNamespace(namespace)
		if err != nil {
			return err
		}
		ns = created
	}
	if op == ListSet {
		ns[key] = stringsToAny(values)
		return nil
	}

	current, err := existingList(ns[key])
	if err != nil {
		return fmt.Errorf("%w: %s.%s", err, namespace, key)
	}

	var out []any
	switch op {
	case ListAppend:
		out = append(current, stringsToAny(values)...)
	case ListPrepend:
		out = append(stringsToAny(values), current...)
	case ListRemove:
		drop := map[string]struct{}{}
		for _, v := range values {
			drop[v] = struct{}{}
		}
		out = make([]any, 0, len(current))
		for _, item := range current {
			if s, ok := item.(string); ok {
				if _, remove := drop[s]; remove {
					continue
				}
			}
			out = append(out, item)
		}
	case ListAddUnique:
		have := map[string]struct{}{}
		for _, item := range current {
			if s, ok := item.(string); ok {
				have[s] = struct{}{}
			}
		}
		out = current
		for _, v := range values {
			if _, dup := have[v]; dup {
				continue
			}
			have[v] = struct{}{}
			out = append(out, v)
		}
	}
	if out == nil {
		out = []any{}
	}
	ns[key] = out
	return nil
}

// SetList replaces the list at namespace.key.
func (d Data) SetList(namespace, key string, values ...string) error {
	return d.ApplyListOp(namespace, key, ListSet, values...)
}

// AppendList appends values to the list at namespace.key.
func (d Data) AppendList(namespace, key string, values ...string) error {
	return d.ApplyListOp(namespace, key, ListAppend, values...)
}

// PrependList prepends values to the list at namespace.key.
func (d Data) PrependList(namespace, key string, values ...string) error {
	return d.ApplyListOp(namespace, key, ListPrepend, values...)
}

// RemoveFromList removes the values from the list at namespace.key.
func (d Data) RemoveFromList(namespace, key string, values ...string) error {
	return d.ApplyListOp(namespace, key, ListRemove, values...)
}

// AddUnique appends the values that are not yet in the list at namespace.key.
func (d Data) AddUnique(namespace, key string, values ...string) error {
	return d.ApplyListOp(namespace, key, ListAddUnique, values...)
}

func existingList(v any) ([]any, error) {
	if v == nil {
		return []any{}, nil
	}
	if s, ok := asSlice(v); ok {
		out := make([]any, len(s))
		copy(out, s)
		return out, nil
	}
	if s, ok := v.(string); ok {
		return []any{s}, nil
	}
	return nil, ErrNotList
}

func stringsToAny(in []string) []any {
	out := make([]any, len(in))
	for i, s := range in {
		out[i] = s
	}
	return out
}
