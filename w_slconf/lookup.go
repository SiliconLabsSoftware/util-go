// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_slconf

import "fmt"

// Lookup returns the raw value at namespace.key.
func (d Data) Lookup(namespace, key string) (any, bool) {
	ns, ok := d.Namespace(namespace)
	if !ok {
		return nil, false
	}
	v, ok := ns[key]
	return v, ok
}

// Has reports whether namespace.key is set to a non-nil value. It does not
// inspect the value itself.
func (d Data) Has(namespace, key string) bool {
	v, ok := d.Lookup(namespace, key)
	return ok && v != nil
}

// LookupString returns a string, or the first element of a string list. Other
// scalar types (booleans, numbers, dates) are formatted with fmt.Sprint. A
// table reports false.
func (d Data) LookupString(namespace, key string) (string, bool) {
	v, ok := d.Lookup(namespace, key)
	if !ok || v == nil {
		return "", false
	}
	switch t := v.(type) {
	case string:
		return t, true
	case []any:
		if len(t) == 0 {
			return "", false
		}
		s, ok := t[0].(string)
		return s, ok
	case []string:
		if len(t) == 0 {
			return "", false
		}
		return t[0], true
	default:
		if _, isTable := AsMap(t); isTable {
			return "", false
		}
		return fmt.Sprint(t), true
	}
}

// LookupStrings returns a string list. A non-empty string reads as a list of
// one. An empty list, a list with a non-string item, and any other kind of
// value (numbers, booleans, tables) report false.
func (d Data) LookupStrings(namespace, key string) ([]string, bool) {
	v, ok := d.Lookup(namespace, key)
	if !ok || v == nil {
		return nil, false
	}
	switch t := v.(type) {
	case string:
		if t == "" {
			return nil, false
		}
		return []string{t}, true
	case []string:
		if len(t) == 0 {
			return nil, false
		}
		out := make([]string, len(t))
		copy(out, t)
		return out, true
	case []any:
		return anyStrings(t)
	default:
		return nil, false
	}
}

func anyStrings(items []any) ([]string, bool) {
	if len(items) == 0 {
		return nil, false
	}
	out := make([]string, 0, len(items))
	for _, item := range items {
		s, ok := item.(string)
		if !ok {
			return nil, false
		}
		out = append(out, s)
	}
	return out, true
}

// LookupBool returns a boolean value. Only TOML booleans qualify.
func (d Data) LookupBool(namespace, key string) (bool, bool) {
	v, ok := d.Lookup(namespace, key)
	if !ok || v == nil {
		return false, false
	}
	b, ok := v.(bool)
	return b, ok
}

// LookupInt returns an integer value. Strings, floats, and other types report
// false, so a mistyped key is not read as zero. TOML integers decode as int64.
func (d Data) LookupInt(namespace, key string) (int, bool) {
	v, ok := d.Lookup(namespace, key)
	if !ok || v == nil {
		return 0, false
	}
	switch n := v.(type) {
	case int64:
		return int(n), true
	case int:
		return n, true
	}
	return 0, false
}
