// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

// ValidateApackJson checks apack.json content against the Adapter Pack Specification
// (version 2 / 3 metadata). It returns validity, a
// newline-separated warnings string, and an error listing hard failures.

package w_apack

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"sort"
	"strings"
)

var validPackAiVisibility = map[string]struct{}{
	string(AiVisibilityDisable):     {},
	string(AiVisibilityRestrictive): {},
	string(AiVisibilityPermissive):  {},
}

var validFunctionAiVisibility = map[string]struct{}{
	"enable":  {},
	"disable": {},
}

var validEngines = map[string]struct{}{
	"java":   {},
	"node":   {},
	"python": {},
	"go":     {},
}

var validOptionTypes = map[string]struct{}{
	"boolean": {},
	"integer": {},
	"string":  {},
}

var validAiServerTypes = map[string]struct{}{
	"stdio": {},
	"http":  {},
}

// knownTopLevelKeys are the top-level keys defined by the Adapter Pack Specification
// (metadata §3.1, link format §5.2, and documented extensions §7).
var knownTopLevelKeys = map[string]struct{}{
	"id":                   {},
	"label":                {},
	"description":          {},
	"aiVisibility":         {},
	"path":                 {},
	"featureLevel":         {},
	"requiredFeatureLevel": {},
	"executable":           {},
	"function":             {},
	"test":                 {},
	"export":               {},
	"option":               {},
	"aiServer":             {},
	"resource":             {},
	"ui":                   {},
	"slt":                  {},
	"version":              {},
	"link":                 {},
}

type validationProblems []string

func (p *validationProblems) add(format string, args ...any) {
	*p = append(*p, fmt.Sprintf(format, args...))
}

func (p validationProblems) err() error {
	if len(p) == 0 {
		return nil
	}
	return errors.New(strings.Join(p, "\n"))
}

// ValidateApackJson validates an adapter-pack metafile at apackJsonOrDirectoryPath
// (a path to apack.json / apack-link.json, or a directory containing one).
// It first checks the JSON against the Adapter Pack Specification, then loads the
// pack with LoadAdapterPack. Load failures are hard errors (not warnings).
// On success it returns (true, warnings, nil) where warnings is a newline-separated
// list of non-fatal issues (empty when there are none). On failure it returns
// (false, warnings, error) where the error message lists every problem found, one per line.
func ValidateApackJson(apackJsonOrDirectoryPath string) (bool, string, error) {
	path, err := resolveApackJSONPath(apackJsonOrDirectoryPath)
	if err != nil {
		return false, "", fmt.Errorf("resolve apack path: %w", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return false, "", fmt.Errorf("failed to read apack JSON: %w", err)
	}
	if len(strings.TrimSpace(string(data))) == 0 {
		return false, "", errors.New("apack JSON content is empty")
	}

	var root any
	dec := json.NewDecoder(strings.NewReader(string(data)))
	dec.UseNumber()
	if err := dec.Decode(&root); err != nil {
		return false, "", fmt.Errorf("invalid JSON: %w", err)
	}

	var problems validationProblems
	var warnings validationProblems

	switch v := root.(type) {
	case []any:
		// Bare link array (supported by the management layer).
		validateLinkArray(&problems, "link", v)
	case map[string]any:
		validateRootObject(&problems, &warnings, v)
	default:
		problems.add("root value must be a JSON object or a link array, got %s", jsonTypeName(root))
	}

	// After structural/spec checks, attempt a full load. Load failures are hard errors:
	// both a returned error and isValid=false count as load failure.
	pack, err := LoadAdapterPack(path)
	if err != nil {
		problems.add("load adapter pack: %v", err)
	} else if !pack.isValid {
		problems.add("load adapter pack: adapter pack is not valid (isValid=false)")
	}

	warnMsg := strings.Join(warnings, "\n")
	if err := problems.err(); err != nil {
		return false, warnMsg, err
	}
	return true, warnMsg, nil
}

func validateRootObject(problems *validationProblems, warnings *validationProblems, root map[string]any) {
	warnUnknownTopLevelKeys(warnings, root)

	_, hasLink := root["link"]
	hasRegularContent := false
	for _, k := range []string{"executable", "function", "test", "export", "option", "aiServer", "resource", "path", "label", "id", "featureLevel"} {
		if _, ok := root[k]; ok {
			hasRegularContent = true
			break
		}
	}

	if hasLink {
		validateLinkSection(problems, root)
	}
	if hasRegularContent || !hasLink {
		validateRegularApack(problems, warnings, root)
	}
}

func warnUnknownTopLevelKeys(warnings *validationProblems, root map[string]any) {
	var unknown []string
	for k := range root {
		if _, ok := knownTopLevelKeys[k]; !ok {
			unknown = append(unknown, k)
		}
	}
	sort.Strings(unknown)
	for _, k := range unknown {
		warnings.add("unknown top-level key %q (not defined in the Adapter Pack Specification)", k)
	}
}

func validateRegularApack(problems *validationProblems, warnings *validationProblems, root map[string]any) {
	for _, key := range []string{"id", "label", "description"} {
		if _, ok := root[key]; !ok {
			warnings.add(`missing top-level %q key`, key)
		}
	}

	_, hasExecutable := root["executable"]
	_, hasFunction := root["function"]
	if !hasExecutable || !hasFunction {
		warnings.add(`apack.json without top-level "executable" and "function" keys is probably not useful, even though it is technically valid`)
	}

	if id, ok := root["id"]; ok {
		expectString(problems, "id", id)
	}
	if label, ok := root["label"]; ok {
		expectString(problems, "label", label)
	}
	if desc, ok := root["description"]; ok {
		expectString(problems, "description", desc)
	}
	if vis, ok := root["aiVisibility"]; ok {
		s, ok := expectString(problems, "aiVisibility", vis)
		if ok {
			if _, valid := validPackAiVisibility[s]; !valid {
				problems.add(`aiVisibility: invalid value %q (expected "disable", "restrictive", or "permissive")`, s)
			}
		}
	}
	if path, ok := root["path"]; ok {
		validateStringArray(problems, "path", path)
	}
	if fl, ok := root["featureLevel"]; ok {
		expectInteger(problems, "featureLevel", fl)
	}
	if rfl, ok := root["requiredFeatureLevel"]; ok {
		expectString(problems, "requiredFeatureLevel", rfl)
	}
	if version, ok := root["version"]; ok {
		// Allowed on regular packs as well (often present on link packs).
		switch version.(type) {
		case string, json.Number, float64, int, int64:
			// ok
		default:
			problems.add("version: expected string or number, got %s", jsonTypeName(version))
		}
	}

	exeNames := map[string]struct{}{}
	if exe, ok := root["executable"]; ok {
		exeNames = validateExecutables(problems, exe)
	}
	if fn, ok := root["function"]; ok {
		validateFunctions(problems, fn, exeNames)
	}
	if test, ok := root["test"]; ok {
		validateTests(problems, test, root["function"])
	}
	if exp, ok := root["export"]; ok {
		validateExports(problems, exp)
	}
	if opt, ok := root["option"]; ok {
		validateOptions(problems, opt)
	}
	if ai, ok := root["aiServer"]; ok {
		validateAiServer(problems, "aiServer", ai)
	}
	if res, ok := root["resource"]; ok {
		validateResources(problems, res)
	}
	if ui, ok := root["ui"]; ok {
		if _, isObj := ui.(map[string]any); !isObj {
			problems.add("ui: expected object, got %s", jsonTypeName(ui))
		}
	}
	if slt, ok := root["slt"]; ok {
		if _, isObj := slt.(map[string]any); !isObj {
			problems.add("slt: expected object, got %s", jsonTypeName(slt))
		}
	}
}

func validateLinkSection(problems *validationProblems, root map[string]any) {
	if version, ok := root["version"]; ok {
		switch version.(type) {
		case string, json.Number, float64, int, int64:
			// ok
		default:
			problems.add("version: expected string or number, got %s", jsonTypeName(version))
		}
	}
	link, ok := root["link"]
	if !ok {
		return
	}
	arr, ok := link.([]any)
	if !ok {
		problems.add("link: expected array, got %s", jsonTypeName(link))
		return
	}
	validateLinkArray(problems, "link", arr)
}

func validateLinkArray(problems *validationProblems, path string, arr []any) {
	if len(arr) == 0 {
		problems.add("%s: array must not be empty", path)
		return
	}
	for i, item := range arr {
		itemPath := fmt.Sprintf("%s[%d]", path, i)
		switch v := item.(type) {
		case string:
			if strings.TrimSpace(v) == "" {
				problems.add("%s: link path string must not be empty", itemPath)
			}
		case map[string]any:
			validateSearchLink(problems, itemPath, v)
		default:
			problems.add("%s: expected string or search object, got %s", itemPath, jsonTypeName(item))
		}
	}
}

func validateSearchLink(problems *validationProblems, path string, obj map[string]any) {
	typeVal, ok := obj["type"]
	if !ok {
		problems.add(`%s: missing required "type" field`, path)
	} else if s, ok := expectString(problems, path+".type", typeVal); ok && s != "search" {
		problems.add(`%s.type: invalid value %q (expected "search")`, path, s)
	}

	if fp, ok := obj["file_pattern"]; ok {
		switch v := fp.(type) {
		case string:
			if strings.TrimSpace(v) == "" {
				problems.add("%s.file_pattern: must not be empty", path)
			}
		case map[string]any:
			if len(v) == 0 {
				problems.add("%s.file_pattern: object must not be empty", path)
			}
			for k, val := range v {
				expectString(problems, fmt.Sprintf("%s.file_pattern.%s", path, k), val)
			}
		default:
			problems.add("%s.file_pattern: expected string or object, got %s", path, jsonTypeName(fp))
		}
	}

	if depth, ok := obj["depth"]; ok {
		switch d := depth.(type) {
		case string:
			if strings.TrimSpace(d) == "" {
				problems.add("%s.depth: must not be empty", path)
			}
		case json.Number, float64, int, int64:
			if n, ok := asFloat(depth); ok && n < 0 {
				problems.add("%s.depth: must be >= 0", path)
			}
		default:
			problems.add("%s.depth: expected number or string, got %s", path, jsonTypeName(depth))
		}
	}
}

func validateExecutables(problems *validationProblems, raw any) map[string]struct{} {
	names := map[string]struct{}{}
	obj, ok := raw.(map[string]any)
	if !ok {
		problems.add("executable: expected object, got %s", jsonTypeName(raw))
		return names
	}
	if len(obj) == 0 {
		problems.add("executable: object must not be empty")
		return names
	}
	for key, val := range obj {
		base := executableBaseName(key)
		if strings.TrimSpace(base) == "" {
			problems.add("executable: key %q has empty executable name", key)
			continue
		}
		names[base] = struct{}{}
		entryPath := fmt.Sprintf("executable.%s", key)
		entry, ok := val.(map[string]any)
		if !ok {
			problems.add("%s: expected object, got %s", entryPath, jsonTypeName(val))
			continue
		}
		validateExecutableEntry(problems, entryPath, entry)
	}
	return names
}

func validateExecutableEntry(problems *validationProblems, path string, entry map[string]any) {
	exe, hasExe := entry["exe"]
	engine, hasEngine := entry["engine"]

	if hasExe {
		expectString(problems, path+".exe", exe)
	}
	if hasEngine {
		s, ok := expectString(problems, path+".engine", engine)
		if ok {
			if _, valid := validEngines[s]; !valid {
				problems.add(`%s.engine: invalid value %q (expected "java", "node", "python", or "go")`, path, s)
			}
		}
	}
	if !hasExe {
		problems.add(`%s: missing required "exe" field`, path)
	}

	if lib, ok := entry["lib"]; ok {
		switch lib.(type) {
		case string:
			// Common in existing packs (single library / export reference).
		case []any:
			validateStringArray(problems, path+".lib", lib)
		default:
			problems.add("%s.lib: expected string or array of strings, got %s", path, jsonTypeName(lib))
		}
	}

	// Spec uses "args"; some loaders historically read "arg". Accept both.
	if args, ok := entry["args"]; ok {
		validateStringArray(problems, path+".args", args)
	}
	if arg, ok := entry["arg"]; ok {
		switch arg.(type) {
		case string:
			// single default arg
		case []any:
			validateStringArray(problems, path+".arg", arg)
		default:
			problems.add("%s.arg: expected string or array of strings, got %s", path, jsonTypeName(arg))
		}
	}

	if lp, ok := entry["localPath"]; ok {
		if _, isBool := lp.(bool); !isBool {
			problems.add("%s.localPath: expected boolean, got %s", path, jsonTypeName(lp))
		}
	}
	if opt, ok := entry["optional"]; ok {
		// Widely used extension; type-check only.
		if _, isBool := opt.(bool); !isBool {
			problems.add("%s.optional: expected boolean, got %s", path, jsonTypeName(opt))
		}
	}
}

func validateFunctions(problems *validationProblems, raw any, exeNames map[string]struct{}) {
	obj, ok := raw.(map[string]any)
	if !ok {
		problems.add("function: expected object, got %s", jsonTypeName(raw))
		return
	}
	if len(obj) == 0 {
		problems.add("function: object must not be empty")
		return
	}
	for name, val := range obj {
		path := fmt.Sprintf("function.%s", name)
		entry, ok := val.(map[string]any)
		if !ok {
			problems.add("%s: expected object, got %s", path, jsonTypeName(val))
			continue
		}
		cmd, hasCmd := entry["cmd"]
		script, hasScript := entry["script"]
		if !hasCmd && !hasScript {
			problems.add(`%s: must contain "cmd" or "script"`, path)
		}
		if hasCmd {
			s, ok := expectString(problems, path+".cmd", cmd)
			if ok {
				if strings.TrimSpace(s) == "" {
					problems.add("%s.cmd: must not be empty", path)
				} else {
					referent, err := extractExecutableReferent(s)
					if err != nil {
						problems.add("%s.cmd: %v", path, err)
					} else if len(exeNames) > 0 {
						if _, found := exeNames[referent]; !found {
							problems.add("%s.cmd: executable %q is not declared in executable", path, referent)
						}
					} else {
						problems.add("%s.cmd: executable %q is not declared in executable (no executable section)", path, referent)
					}
				}
			}
		}
		if hasScript {
			expectString(problems, path+".script", script)
		}
		if desc, ok := entry["description"]; ok {
			expectString(problems, path+".description", desc)
		}
		if vis, ok := entry["aiVisibility"]; ok {
			s, ok := expectString(problems, path+".aiVisibility", vis)
			if ok {
				if _, valid := validFunctionAiVisibility[s]; !valid {
					problems.add(`%s.aiVisibility: invalid value %q (expected "enable" or "disable")`, path, s)
				}
			}
		}
	}
}

func validateTests(problems *validationProblems, raw any, functionRaw any) {
	obj, ok := raw.(map[string]any)
	if !ok {
		problems.add("test: expected object, got %s", jsonTypeName(raw))
		return
	}
	fnNames := map[string]struct{}{}
	if fnObj, ok := functionRaw.(map[string]any); ok {
		for name := range fnObj {
			fnNames[name] = struct{}{}
		}
	}
	for name, val := range obj {
		path := fmt.Sprintf("test.%s", name)
		entry, ok := val.(map[string]any)
		if !ok {
			problems.add("%s: expected object, got %s", path, jsonTypeName(val))
			continue
		}
		run, hasRun := entry["run"]
		if !hasRun {
			problems.add(`%s: missing required "run" field`, path)
		} else if s, ok := expectString(problems, path+".run", run); ok {
			if strings.TrimSpace(s) == "" {
				problems.add("%s.run: must not be empty", path)
			} else if len(fnNames) > 0 {
				if _, found := fnNames[s]; !found {
					problems.add("%s.run: function %q is not declared in function", path, s)
				}
			}
		}
		if expect, ok := entry["expect"]; ok {
			expectString(problems, path+".expect", expect)
		} else {
			problems.add(`%s: missing required "expect" field`, path)
		}
		if method, ok := entry["method"]; ok {
			expectString(problems, path+".method", method)
		} else {
			problems.add(`%s: missing required "method" field`, path)
		}
	}
}

func validateExports(problems *validationProblems, raw any) {
	obj, ok := raw.(map[string]any)
	if !ok {
		problems.add("export: expected object, got %s", jsonTypeName(raw))
		return
	}
	for arch, val := range obj {
		path := fmt.Sprintf("export.%s", arch)
		entry, ok := val.(map[string]any)
		if !ok {
			problems.add("%s: expected object, got %s", path, jsonTypeName(val))
			continue
		}
		for k, v := range entry {
			if !strings.HasPrefix(k, "lib(") || !strings.HasSuffix(k, ")") {
				problems.add(`%s: key %q should use the "lib(name)" form`, path, k)
			}
			expectString(problems, fmt.Sprintf("%s.%s", path, k), v)
		}
	}
}

func validateOptions(problems *validationProblems, raw any) {
	obj, ok := raw.(map[string]any)
	if !ok {
		problems.add("option: expected object, got %s", jsonTypeName(raw))
		return
	}
	for name, val := range obj {
		path := fmt.Sprintf("option.%s", name)
		entry, ok := val.(map[string]any)
		if !ok {
			problems.add("%s: expected object, got %s", path, jsonTypeName(val))
			continue
		}
		if n, ok := entry["name"]; ok {
			expectString(problems, path+".name", n)
		}
		if d, ok := entry["description"]; ok {
			expectString(problems, path+".description", d)
		}
		if t, ok := entry["type"]; ok {
			s, ok := expectString(problems, path+".type", t)
			if ok {
				if _, valid := validOptionTypes[s]; !valid {
					problems.add(`%s.type: invalid value %q (expected "boolean", "integer", or "string")`, path, s)
				}
			}
		} else {
			problems.add(`%s: missing required "type" field`, path)
		}
		// "default" may be bool, number, or string depending on type.
		if def, ok := entry["default"]; ok {
			switch def.(type) {
			case string, bool, json.Number, float64, int, int64:
				// ok
			default:
				problems.add("%s.default: expected boolean, integer, or string, got %s", path, jsonTypeName(def))
			}
		}
	}
}

func validateAiServer(problems *validationProblems, path string, raw any) {
	entry, ok := raw.(map[string]any)
	if !ok {
		problems.add("%s: expected object, got %s", path, jsonTypeName(raw))
		return
	}
	// Single aiServer object, or a map of named servers.
	if _, hasCmd := entry["cmd"]; hasCmd || hasAiServerShape(entry) {
		validateAiServerEntry(problems, path, entry)
		return
	}
	for name, val := range entry {
		child, ok := val.(map[string]any)
		if !ok {
			problems.add("%s.%s: expected object, got %s", path, name, jsonTypeName(val))
			continue
		}
		validateAiServerEntry(problems, fmt.Sprintf("%s.%s", path, name), child)
	}
}

func hasAiServerShape(entry map[string]any) bool {
	_, hasType := entry["type"]
	_, hasPort := entry["port"]
	return hasType || hasPort
}

func validateAiServerEntry(problems *validationProblems, path string, entry map[string]any) {
	if cmd, ok := entry["cmd"]; ok {
		s, ok := expectString(problems, path+".cmd", cmd)
		if ok {
			if strings.TrimSpace(s) == "" {
				problems.add("%s.cmd: must not be empty", path)
			} else if _, err := extractExecutableReferent(s); err != nil {
				problems.add("%s.cmd: %v", path, err)
			}
		}
	} else {
		problems.add(`%s: missing required "cmd" field`, path)
	}
	if t, ok := entry["type"]; ok {
		s, ok := expectString(problems, path+".type", t)
		if ok {
			if _, valid := validAiServerTypes[s]; !valid {
				problems.add(`%s.type: invalid value %q (expected "stdio" or "http")`, path, s)
			}
		}
	} else {
		problems.add(`%s: missing required "type" field`, path)
	}
	if port, ok := entry["port"]; ok {
		expectInteger(problems, path+".port", port)
	}
}

func validateResources(problems *validationProblems, raw any) {
	switch v := raw.(type) {
	case map[string]any:
		if _, hasPath := v["path"]; hasPath || hasResourceShape(v) {
			validateResourceEntry(problems, "resource", v)
			return
		}
		for name, val := range v {
			path := fmt.Sprintf("resource.%s", name)
			entry, ok := val.(map[string]any)
			if !ok {
				problems.add("%s: expected object, got %s", path, jsonTypeName(val))
				continue
			}
			validateResourceEntry(problems, path, entry)
		}
	case []any:
		for i, item := range v {
			path := fmt.Sprintf("resource[%d]", i)
			entry, ok := item.(map[string]any)
			if !ok {
				problems.add("%s: expected object, got %s", path, jsonTypeName(item))
				continue
			}
			validateResourceEntry(problems, path, entry)
		}
	default:
		problems.add("resource: expected object or array, got %s", jsonTypeName(raw))
	}
}

func hasResourceShape(entry map[string]any) bool {
	_, hasDesc := entry["description"]
	_, hasPath := entry["path"]
	return hasDesc || hasPath
}

func validateResourceEntry(problems *validationProblems, path string, entry map[string]any) {
	if desc, ok := entry["description"]; ok {
		expectString(problems, path+".description", desc)
	}
	if p, ok := entry["path"]; ok {
		s, ok := expectString(problems, path+".path", p)
		if ok {
			if strings.TrimSpace(s) == "" {
				problems.add("%s.path: must not be empty", path)
			} else if strings.Contains(s, "://") {
				problems.add("%s.path: must be a relative path, not a URL", path)
			}
		}
	} else {
		problems.add(`%s: missing required "path" field`, path)
	}
}

func extractExecutableReferent(cmd string) (string, error) {
	fields := strings.Fields(cmd)
	if len(fields) == 0 {
		return "", fmt.Errorf("must not be empty")
	}
	first := fields[0]
	if !strings.HasPrefix(first, "$(") || !strings.HasSuffix(first, ")") {
		return "", fmt.Errorf(`first word must have the pattern "$(<something>)", got %q`, first)
	}
	name := first[2 : len(first)-1]
	if strings.TrimSpace(name) == "" {
		return "", fmt.Errorf(`empty name in "$(...)"`)
	}
	if strings.ContainsAny(name, "()") {
		return "", fmt.Errorf(`first word must have the pattern "$(<something>)", got %q`, first)
	}
	return name, nil
}

func executableBaseName(key string) string {
	if i := strings.IndexByte(key, ':'); i >= 0 {
		return key[:i]
	}
	return key
}

func expectString(problems *validationProblems, path string, v any) (string, bool) {
	s, ok := v.(string)
	if !ok {
		problems.add("%s: expected string, got %s", path, jsonTypeName(v))
		return "", false
	}
	return s, true
}

func expectInteger(problems *validationProblems, path string, v any) {
	switch n := v.(type) {
	case json.Number:
		if !strings.ContainsAny(n.String(), ".eE") {
			if _, err := n.Int64(); err == nil {
				return
			}
		}
		f, err := n.Float64()
		if err != nil || f != math.Trunc(f) {
			problems.add("%s: expected integer, got %s", path, n.String())
		}
	case float64:
		if n != math.Trunc(n) {
			problems.add("%s: expected integer, got %v", path, n)
		}
	case int, int32, int64:
		// ok
	default:
		problems.add("%s: expected integer, got %s", path, jsonTypeName(v))
	}
}

func validateStringArray(problems *validationProblems, path string, v any) {
	arr, ok := v.([]any)
	if !ok {
		problems.add("%s: expected array of strings, got %s", path, jsonTypeName(v))
		return
	}
	for i, item := range arr {
		expectString(problems, fmt.Sprintf("%s[%d]", path, i), item)
	}
}

func asFloat(v any) (float64, bool) {
	switch n := v.(type) {
	case json.Number:
		f, err := n.Float64()
		return f, err == nil
	case float64:
		return n, true
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	default:
		return 0, false
	}
}

func jsonTypeName(v any) string {
	if v == nil {
		return "null"
	}
	switch v.(type) {
	case string:
		return "string"
	case bool:
		return "boolean"
	case json.Number, float64, int, int32, int64:
		return "number"
	case []any:
		return "array"
	case map[string]any:
		return "object"
	default:
		return fmt.Sprintf("%T", v)
	}
}
