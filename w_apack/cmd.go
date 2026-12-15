// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

// Command-line parsing for APACK run templates (ported from wing-daemon apack-util.js).

package w_apack

import (
	"fmt"
	"sort"
	"strings"
)

// Option holds default metadata for ${option:name} placeholders (matches option[k].default in JS).
type Option struct {
	Default string
}

// Options maps option keys to their definitions.
type Options map[string]Option

// ArgMap holds replacement values for ${key} placeholders. Values may be string or []string
// (for ${array:key} / ${...key} expansion). Other types are converted with fmt.Sprint when needed.
type ArgMap map[string]any

// ParseCommandLine parses a trimmed APACK command template into the executable referent (key for
// executable.{referent}[...]) and expanded argument tokens, matching parseCommandLine().args in wing-daemon apack-util.js.
func ParseCommandLine(cmd string, argMap ArgMap, options Options) (executable string, args []string, err error) {
	if options == nil {
		options = Options{}
	}
	c := strings.TrimSpace(cmd)
	if !strings.HasPrefix(c, "$(") {
		return "", nil, fmt.Errorf("commands need to start with \"$(executable)\"")
	}
	i := strings.IndexByte(c, ')')
	if i < 0 {
		return "", nil, fmt.Errorf("missing ')' after \"$(\"")
	}
	executable = c[2:i]
	rem := strings.TrimSpace(c[i+1:])
	toks := tokenize(rem)
	out, perr := parseArguments(toks, argMap, options)
	if perr != nil {
		return "", nil, perr
	}
	return executable, out, nil
}

// tokenize splits the remainder of the command line into tokens, respecting ${...} so spaces
// inside substitutions are preserved.
func tokenize(cli string) []string {
	var tokens []string
	var currentToken strings.Builder
	state := 0 // 0 = normal, 1 = $, 2 = inside ${
	appendRune := func(r rune) { currentToken.WriteRune(r) }

	for _, ch := range cli {
		switch ch {
		case ' ':
			if currentToken.Len() == 0 {
				continue
			}
			switch state {
			case 2:
				appendRune(ch)
			case 1:
				appendRune('$')
				fallthrough
			case 0:
				tokens = append(tokens, currentToken.String())
				currentToken.Reset()
				state = 0
			}
		case '$':
			switch state {
			case 0:
				state = 1
			case 1, 2:
				appendRune('$')
				state = 0
			}
		case '{':
			switch state {
			case 1:
				state = 2
				appendRune('$')
				appendRune('{')
			case 0, 2:
				appendRune(ch)
			}
		case '}':
			switch state {
			case 0:
				appendRune(ch)
			case 1:
				appendRune('$')
				fallthrough
			case 2:
				appendRune(ch)
				state = 0
			}
		default:
			appendRune(ch)
		}
	}
	if currentToken.Len() > 0 {
		tokens = append(tokens, currentToken.String())
	}
	return tokens
}

func replaceArgs(s string, argMap ArgMap, options Options) []string {
	output := s

	var argKeys []string
	for k := range argMap {
		argKeys = append(argKeys, k)
	}
	for _, k := range argKeys {
		placeholder := "${" + k + "}"
		val := replaceValueString(argMap[k])
		output = strings.ReplaceAll(output, placeholder, val)
	}

	var optKeys []string
	for k := range options {
		optKeys = append(optKeys, k)
	}
	for _, k := range optKeys {
		placeholder := "${option:" + k + "}"
		output = strings.ReplaceAll(output, placeholder, options[k].Default)
	}

	a := strings.Index(output, "${")
	b := strings.Index(output, "?")
	c := strings.Index(output, ":")
	d := strings.Index(output, "}")
	if a != -1 && b > a && c > b && d > c {
		key := strings.TrimSpace(output[a+2 : b])
		firstValue := strings.TrimSpace(output[b+1 : c])
		secondValue := strings.TrimSpace(output[c+1 : d])

		doubleEq := strings.Index(key, "==")
		notEq := strings.Index(key, "!=")

		var val string
		if doubleEq != -1 {
			k := strings.TrimSpace(key[:doubleEq])
			v := strings.TrimSpace(key[doubleEq+2:])
			if mapCompareEq(argMap, k, v) {
				val = firstValue
			} else {
				val = secondValue
			}
		} else if notEq != -1 {
			k := strings.TrimSpace(key[:notEq])
			v := strings.TrimSpace(key[notEq+2:])
			if mapCompareNe(argMap, k, v) {
				val = firstValue
			} else {
				val = secondValue
			}
		} else {
			if argTruthy(argMap, strings.TrimSpace(key)) {
				val = firstValue
			} else {
				val = secondValue
			}
		}
		output = output[:a] + val + output[d+1:]
	}

	var expandedPositionals []string
	if len(output) > 0 {
		expandedPositionals = append(expandedPositionals, output)
	}

	// Expand left to right. Map iteration order would swap the outer and inner loops
	// of a combination such as ${array:a}${...b}.
	for _, k := range arrayExpandOrder(output, argKeys) {
		var expanded []string
		subTok := []string{"${array:" + k + "}", "${..." + k + "}"}
		for _, subT := range subTok {
			for _, item := range expandedPositionals {
				if strings.Contains(item, subT) {
					sub := argMap[k]
					if arr, ok := stringSliceValue(sub); ok {
						for _, singleSub := range arr {
							expanded = append(expanded, strings.ReplaceAll(item, subT, singleSub))
						}
					} else {
						expanded = append(expanded, strings.ReplaceAll(item, subT, replaceValueString(sub)))
					}
				}
			}
		}
		if len(expanded) > 0 {
			expandedPositionals = expanded
		}
	}

	return expandedPositionals
}

// arrayExpandOrder returns keys so the leftmost ${array:key} or ${...key} in s is expanded first.
func arrayExpandOrder(s string, keys []string) []string {
	ordered := append([]string(nil), keys...)
	sort.SliceStable(ordered, func(i, j int) bool {
		return arrayPlaceholderIndex(s, ordered[i]) < arrayPlaceholderIndex(s, ordered[j])
	})
	return ordered
}

func arrayPlaceholderIndex(s, key string) int {
	i := strings.Index(s, "${array:"+key+"}")
	j := strings.Index(s, "${..."+key+"}")
	switch {
	case i < 0 && j < 0:
		return len(s) + 1
	case i < 0:
		return j
	case j < 0:
		return i
	case i < j:
		return i
	default:
		return j
	}
}

func stringSliceValue(v any) ([]string, bool) {
	if v == nil {
		return nil, false
	}
	switch t := v.(type) {
	case []string:
		return t, true
	case []any:
		out := make([]string, len(t))
		for i, x := range t {
			out[i] = fmt.Sprint(x)
		}
		return out, true
	default:
		return nil, false
	}
}

// replaceValueString mirrors JS String(argMap[k]) for simple substitutions: arrays join with ",".
func replaceValueString(v any) string {
	if v == nil {
		return ""
	}
	switch t := v.(type) {
	case string:
		return t
	case []string:
		return strings.Join(t, ",")
	case []any:
		parts := make([]string, len(t))
		for i, x := range t {
			parts[i] = fmt.Sprint(x)
		}
		return strings.Join(parts, ",")
	default:
		return fmt.Sprint(t)
	}
}

func mapCompareEq(m ArgMap, k, v string) bool {
	if m == nil {
		return false
	}
	got, ok := m[k]
	if !ok {
		return false
	}
	return strings.TrimSpace(fmt.Sprint(got)) == strings.TrimSpace(v)
}

func mapCompareNe(m ArgMap, k, v string) bool {
	if m == nil {
		return true
	}
	got, ok := m[k]
	if !ok {
		return true
	}
	return strings.TrimSpace(fmt.Sprint(got)) != strings.TrimSpace(v)
}

func argTruthy(m ArgMap, key string) bool {
	if m == nil {
		return false
	}
	v, ok := m[key]
	if !ok {
		return false
	}
	switch t := v.(type) {
	case string:
		return t != ""
	case bool:
		return t
	case int:
		return t != 0
	case int64:
		return t != 0
	case float64:
		return t != 0
	default:
		return v != nil
	}
}

func areAllResolved(group []string) bool {
	for _, g := range group {
		if strings.Contains(g, "${") {
			return false
		}
	}
	return true
}

func parseArguments(tokens []string, argMap ArgMap, options Options) ([]string, error) {
	var output []string
	for _, tok := range tokens {
		args := replaceArgs(tok, argMap, options)
		output = append(output, args...)
	}

	var ungrouped []string
	state := 0 // 0 normal, 1 inside (), 2 inside []
	var lastGrouping []string
	groupingPushed := false

	for _, tok := range output {
		switch state {
		case 0:
			if tok == "(" {
				state = 1
				groupingPushed = false
			} else if tok == "[" {
				state = 2
				groupingPushed = false
			} else {
				ungrouped = append(ungrouped, tok)
			}
		case 1:
			if tok == ")" || tok == "|" {
				if !groupingPushed && areAllResolved(lastGrouping) {
					ungrouped = append(ungrouped, lastGrouping...)
					groupingPushed = true
				}
				if tok == ")" {
					if !groupingPushed {
						return nil, fmt.Errorf("none of the args in a ( ... ) group was present")
					}
					state = 0
				}
				lastGrouping = lastGrouping[:0]
			} else {
				lastGrouping = append(lastGrouping, tok)
			}
		case 2:
			if tok == "]" || tok == "|" {
				if !groupingPushed && areAllResolved(lastGrouping) {
					ungrouped = append(ungrouped, lastGrouping...)
					groupingPushed = true
				}
				if tok == "]" {
					state = 0
				}
				lastGrouping = lastGrouping[:0]
			} else {
				lastGrouping = append(lastGrouping, tok)
			}
		}
	}
	return ungrouped, nil
}
