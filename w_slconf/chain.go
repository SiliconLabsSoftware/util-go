// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_slconf

import (
	"fmt"
	"path/filepath"
	"strings"
)

// Unit is one file of an include chain: its own content, before any
// inheritance is applied.
type Unit struct {
	// Path is the absolute path of the file, or empty when the unit was built
	// from parsed data whose file is unknown.
	Path string
	// Dir is the directory that relative paths found in this unit resolve
	// against.
	Dir string
	// Data is the unit's own content without its include and prepend keys.
	Data Data
	// Prepend is the unit's [prepend] table.
	Prepend Data
}

// Config is a resolved configuration that remembers which file each value came
// from, so that relative paths can be resolved against the file that defined
// them.
type Config struct {
	// Units lists the files in precedence order: the root file first, then each
	// include followed by its own includes (depth first), so an earlier unit
	// always wins over a later one.
	Units []Unit
	// Data is the effective configuration, identical to what ResolveFile
	// returns.
	Data Data
}

// PathOptions controls how Config path lookups render their result.
type PathOptions struct {
	// ToSlash replaces every backslash in the result with a forward slash, for
	// consumers that mishandle Windows separators.
	ToSlash bool
}

// ResolveFileChain is like ResolveFile but keeps the include chain.
func ResolveFileChain(path string) (*Config, error) { return defaultHandler.ResolveFileChain(path) }

// ResolveFileChain is the Handler form of ResolveFileChain.
func (h *Handler) ResolveFileChain(path string) (*Config, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	var units []Unit
	if err := h.loadUnit(abs, map[string]struct{}{}, &units); err != nil {
		return nil, err
	}
	return newConfig(units), nil
}

// ResolveDataChain is like Data.ResolveIncludes but keeps the include chain.
// home has the same meaning as for ResolveIncludes.
func ResolveDataChain(d Data, home string) (*Config, error) {
	return defaultHandler.ResolveDataChain(d, home)
}

// ResolveDataChain is the Handler form of ResolveDataChain.
func (h *Handler) ResolveDataChain(d Data, home string) (*Config, error) {
	if d == nil {
		return nil, fmt.Errorf("%w: cannot resolve includes of nil configuration data", ErrBadInclude)
	}
	absHome, err := filepath.Abs(home)
	if err != nil {
		return nil, err
	}
	path, dir := "", absHome
	stack := map[string]struct{}{}
	if strings.HasSuffix(strings.ToLower(absHome), Extension) {
		path, dir = absHome, filepath.Dir(absHome)
		stack[path] = struct{}{}
	}
	var units []Unit
	if err := h.addUnit(normalizeCase(deepCopyMap(d)), path, dir, absHome, stack, &units); err != nil {
		return nil, err
	}
	return newConfig(units), nil
}

// loadUnit reads the file at path (absolute) and appends it, then its
// includes, to units.
func (h *Handler) loadUnit(path string, stack map[string]struct{}, units *[]Unit) error {
	if _, seen := stack[path]; seen {
		return fmt.Errorf("%w: %s", ErrCircularInclude, path)
	}
	stack[path] = struct{}{}
	defer delete(stack, path)

	raw, err := h.readData(path)
	if err != nil {
		return err
	}
	return h.addUnit(raw, path, fileDir(path), path, stack, units)
}

// addUnit appends the unit for raw and then the units of its includes
// (depth first, in listed order). label names the source in errors.
func (h *Handler) addUnit(raw Data, path, dir, label string, stack map[string]struct{}, units *[]Unit) error {
	includes, err := stringList(raw[KeyInclude])
	if err != nil {
		return fmt.Errorf("%w: %s: %w", ErrBadInclude, label, err)
	}
	data, prepend := splitPrepend(raw)
	*units = append(*units, Unit{Path: path, Dir: dir, Data: data, Prepend: prepend})

	for _, inc := range includes {
		abs := resolvePath(dir, inc)
		if !isAbsLike(abs) {
			var err error
			if abs, err = filepath.Abs(abs); err != nil {
				return err
			}
		}
		if err := h.loadUnit(abs, stack, units); err != nil {
			return err
		}
	}
	return nil
}

// newConfig merges the units, earliest (highest precedence) last, and applies
// the collected prepend tables.
func newConfig(units []Unit) *Config {
	data, prepend := Data{}, Data{}
	for i := len(units) - 1; i >= 0; i-- {
		data = mergeMaps(data, units[i].Data, false)
		prepend = mergeMaps(prepend, units[i].Prepend, false)
	}
	return &Config{Units: units, Data: applyPrepend(data, prepend)}
}

// DefiningUnit returns the first unit, in precedence order, that sets
// namespace.key to a non-nil value.
func (c *Config) DefiningUnit(namespace, key string) (*Unit, bool) {
	for i := range c.Units {
		if c.Units[i].Data.Has(namespace, key) {
			return &c.Units[i], true
		}
	}
	return nil, false
}

// LookupPaths returns namespace.key as a list of paths. A relative path is
// resolved against the directory of the file that contains it and cleaned;
// absolute paths are only cleaned. A string value reads as a list of one.
//
// Path syntax: a backslash is a separator on every host, a leading ~ (~/ or
// ~\) is the user's home directory, and whether a path is absolute is decided
// by the host, so a Windows drive path such as C:\x read on Linux or macOS is
// treated as relative. UNC paths (\\server\share\dir) are absolute everywhere
// and come back as //server/share/dir (the prefix is kept and ".." never
// climbs above the share); Windows verbatim paths (\\?\C:\dir) are returned
// unchanged.
//
// List values follow the specification's prepend rules: items from the
// nearest [prepend] definition come first, and each item is resolved against
// the file that wrote it, which may differ from the file that wrote the
// list. A prepend with no list to attach to is ignored. It reports false when
// the key is unset or holds anything but strings.
func (c *Config) LookupPaths(namespace, key string, o PathOptions) ([]string, bool) {
	unit, ok := c.DefiningUnit(namespace, key)
	if !ok {
		return nil, false
	}
	v, _ := unit.Data.Lookup(namespace, key)

	if s, isString := v.(string); isString {
		return []string{resolveAgainst(unit.Dir, s, o)}, true
	}
	items, ok := stringItems(v)
	if !ok {
		return nil, false
	}
	out := make([]string, 0, len(items))
	for _, item := range c.prependItems(namespace, key) {
		out = append(out, resolveAgainst(item.dir, item.value, o))
	}
	for _, item := range items {
		out = append(out, resolveAgainst(unit.Dir, item, o))
	}
	return out, true
}

// LookupPath returns the first value of LookupPaths.
func (c *Config) LookupPath(namespace, key string, o PathOptions) (string, bool) {
	paths, ok := c.LookupPaths(namespace, key, o)
	if !ok || len(paths) == 0 {
		return "", false
	}
	return paths[0], true
}

type sourcedItem struct{ value, dir string }

// prependItems returns the items of the nearest prepend list for
// namespace.key, tagged with the directory of the unit that defined it.
func (c *Config) prependItems(namespace, key string) []sourcedItem {
	for i := range c.Units {
		v, ok := c.Units[i].Prepend.Lookup(namespace, key)
		if !ok {
			continue
		}
		list, ok := v.([]any)
		if !ok {
			return nil
		}
		items, ok := stringItems(list)
		if !ok {
			return nil
		}
		out := make([]sourcedItem, len(items))
		for j, s := range items {
			out[j] = sourcedItem{value: s, dir: c.Units[i].Dir}
		}
		return out
	}
	return nil
}

func stringItems(v any) ([]string, bool) {
	list, ok := asSlice(v)
	if !ok {
		return nil, false
	}
	out := make([]string, len(list))
	for i, item := range list {
		s, ok := item.(string)
		if !ok {
			return nil, false
		}
		out[i] = s
	}
	return out, true
}

// resolveAgainst resolves a path read from a file in dir. See resolvePath for
// the rules; o.ToSlash then turns every backslash in the result into a slash.
func resolveAgainst(dir, p string, o PathOptions) string {
	p = resolvePath(dir, p)
	if o.ToSlash {
		p = strings.ReplaceAll(p, `\`, "/")
	}
	return p
}
