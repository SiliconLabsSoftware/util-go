// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_slconf

import (
	"fmt"

	toml "github.com/pelletier/go-toml/v2"
)

// Parse decodes slconf (TOML) text without following includes. Top-level
// namespace names are lower cased. The label is used only in error messages.
func Parse(label string, content []byte) (Data, Comments, error) {
	return defaultHandler.Parse(label, content)
}

// Parse is the Handler form of Parse.
func (h *Handler) Parse(label string, content []byte) (Data, Comments, error) {
	data, err := parseData(label, content)
	if err != nil {
		return nil, nil, err
	}
	return data, collectComments(content, h.logf), nil
}

func parseData(label string, content []byte) (Data, error) {
	var raw map[string]any
	if err := toml.Unmarshal(content, &raw); err != nil {
		return nil, fmt.Errorf("%w: %s: %w", ErrParse, label, err)
	}
	return normalizeCase(deepCopyMap(Data(raw))), nil
}

// readData is ReadFile without comment collection.
func (h *Handler) readData(path string) (Data, error) {
	content, err := h.fs.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	return parseData(path, content)
}

// ReadFile loads one slconf file without following its includes. The
// returned Data still contains the include and prepend keys exactly as
// written (namespaces lower cased). Comments holds the trailing comments of
// string values so they can be written back. A missing file returns an error
// that wraps fs.ErrNotExist.
func ReadFile(path string) (Data, Comments, error) { return defaultHandler.ReadFile(path) }

// ReadFile is the Handler form of ReadFile.
func (h *Handler) ReadFile(path string) (Data, Comments, error) {
	content, err := h.fs.ReadFile(path)
	if err != nil {
		return nil, nil, fmt.Errorf("read %s: %w", path, err)
	}
	return h.Parse(path, content)
}

// ResolveFile loads path and everything it includes and returns the
// effective configuration: includes merged under the file, prepend tables
// applied, and the include and prepend keys removed.
func ResolveFile(path string) (Data, error) { return defaultHandler.ResolveFile(path) }

// ResolveFile is the Handler form of ResolveFile.
func (h *Handler) ResolveFile(path string) (Data, error) {
	cfg, err := h.ResolveFileChain(path)
	if err != nil {
		return nil, err
	}
	return cfg.Data, nil
}

// ResolveIncludes resolves d, which has already been parsed from a file, the
// same way ResolveFile does. home is the directory that relative include
// paths are resolved against; a path ending in .slconf is taken to be the
// file itself and its directory is used. d is not modified.
func (d Data) ResolveIncludes(home string) (Data, error) {
	return defaultHandler.ResolveData(d, home)
}

// ResolveData is the Handler form of Data.ResolveIncludes.
func (h *Handler) ResolveData(d Data, home string) (Data, error) {
	cfg, err := h.ResolveDataChain(d, home)
	if err != nil {
		return nil, err
	}
	return cfg.Data, nil
}

func splitPrepend(in Data) (data Data, prepend Data) {
	data = Data{}
	prepend = Data{}
	for k, v := range in {
		switch k {
		case KeyInclude:
			continue
		case KeyPrepend:
			if m, ok := AsMap(v); ok {
				prepend = deepCopyMap(m)
			}
		default:
			data[k] = deepCopy(v)
		}
	}
	return data, prepend
}

// applyPrepend places each prepend list in front of the effective list of the
// same name. A prepend list with no effective list to attach to is dropped:
// the key stays absent (and no namespace is created for it), so a caller's
// default still applies.
func applyPrepend(data, prepend Data) Data {
	out := deepCopyMap(data)
	for ns, nsVal := range prepend {
		nsPrepend, ok := AsMap(nsVal)
		if !ok {
			continue
		}
		if cur, ok := AsMap(out[ns]); ok {
			prependInto(cur, nsPrepend)
		}
	}
	return out
}

// prependInto modifies cur in place.
func prependInto(cur, pre Data) {
	for key, pv := range pre {
		existing, has := cur[key]
		if !has {
			continue
		}
		if sub, ok := AsMap(pv); ok {
			if child, ok := AsMap(existing); ok {
				prependInto(child, sub)
			}
			continue
		}
		preSlice, ok := asSlice(pv)
		if !ok {
			continue
		}
		base, ok := asSlice(existing)
		if !ok {
			continue
		}
		combined := make([]any, 0, len(preSlice)+len(base))
		combined = append(combined, preSlice...)
		combined = append(combined, base...)
		cur[key] = combined
	}
}

func stringList(v any) ([]string, error) {
	switch t := v.(type) {
	case nil:
		return nil, nil
	case string:
		return []string{t}, nil
	case []string:
		return t, nil
	case []any:
		out := make([]string, 0, len(t))
		for _, item := range t {
			s, ok := item.(string)
			if !ok {
				return nil, fmt.Errorf("include entry must be a string, got %T", item)
			}
			out = append(out, s)
		}
		return out, nil
	default:
		return nil, fmt.Errorf("include must be a string or list of strings, got %T", v)
	}
}
