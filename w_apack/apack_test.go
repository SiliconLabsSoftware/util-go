/*
Copyright © 2026 Silicon Labs

Tests ported from wing-daemon test/adapter-pack.test.js:
  - parserTests table (parseCommandLine expectations on args)
  - "Negative groupings" test expecting an error
*/

package w_apack

import (
	"fmt"
	"reflect"
	"testing"
)

func TestParseCommandLine_parserTests(t *testing.T) {
	tests := []struct {
		input    string
		args     ArgMap
		opts     Options
		expected []string
	}{
		{
			input: `$(exe) b1 b2 ${x} ${y ? 1 : 2} ( --a ${a} | --b ${b} ) middle [ c:${c} | d:${d} | e:${e} ]`,
			args: ArgMap{
				"x": "vX",
				"y": false,
				"a": "valA",
				"d": "valD",
				"e": "valE",
			},
			expected: []string{"b1", "b2", "vX", "2", "--a", "valA", "middle", "d:valD"},
		},
		{
			input: `$(exe) abc ( --a ${a} | --b ${b} ) ${blip}`,
			args: ArgMap{
				"b":    "x",
				"blip": "blop",
			},
			expected: []string{"abc", "--b", "x", "blop"},
		},
		{
			input:    `$(exe) [ ${a} | ${b} ]`,
			args:     ArgMap{},
			expected: nil,
		},
		{
			input: `$(x) ${a}${b} ${c d}`,
			args: ArgMap{
				"a":   "1",
				"b":   "2",
				"c d": "3",
			},
			expected: []string{"12", "3"},
		},
		{
			input: `$(x) ${...a}${b}`,
			args: ArgMap{
				"a": []string{"1", "2", "3"},
				"b": "x",
			},
			expected: []string{"1x", "2x", "3x"},
		},
		{
			input: `$(x) ${...a}${b}`,
			args: ArgMap{
				"a": "1",
				"b": "x",
			},
			expected: []string{"1x"},
		},
		{
			input: `$(x) ${array:a}${...b}`,
			args: ArgMap{
				"a": []string{"1", "2", "3"},
				"b": []string{"x", "y", "z"},
			},
			expected: []string{"1x", "1y", "1z", "2x", "2y", "2z", "3x", "3y", "3z"},
		},
		{
			input: `$(x) a:${a} b:${b} c:${option:c}`,
			args: ArgMap{
				"a": 1,
				"b": 2,
			},
			opts:     Options{"c": {Default: "3"}},
			expected: []string{"a:1", "b:2", "c:3"},
		},
		{
			input:    `$(x) ${array:arg}`,
			args:     ArgMap{"arg": "1"},
			expected: []string{"1"},
		},
		{
			input:    `$(x) ${array:arg}`,
			args:     ArgMap{"arg": []string{"1", "2", "3"}},
			expected: []string{"1", "2", "3"},
		},
		{
			input: `$(x) ${array:a} ${...b}`,
			args: ArgMap{
				"a": []string{"1", "2", "3"},
				"b": []string{"x", "y", "z"},
			},
			expected: []string{"1", "2", "3", "x", "y", "z"},
		},
		{
			input: `$(x) ${a} ${b}`,
			args: ArgMap{
				"a": []string{"1", "2", "3"},
				"b": []string{"x", "y", "z"},
			},
			expected: []string{"1,2,3", "x,y,z"},
		},
		{
			input: `$(x) [ --as ${...a} | --bs ${...b} ]`,
			args: ArgMap{
				"a": []string{"1", "2", "3"},
				"b": []string{"x", "y", "z"},
			},
			expected: []string{"--as", "1", "2", "3"},
		},
		{
			input: `$(x) [ --as ${...a} | --bs ${...b} ]`,
			args: ArgMap{
				"b": []string{"x", "y", "z"},
			},
			expected: []string{"--bs", "x", "y", "z"},
		},
		{
			input:    `$(x) arg${a}ment`,
			args:     ArgMap{"a": "u"},
			expected: []string{"argument"},
		},
		{
			input: `$(x) arg${...a}ment`,
			args: ArgMap{
				"a": []string{"u", "a", "e"},
			},
			expected: []string{"argument", "argament", "argement"},
		},
		{
			input:    `$(x) ${ x ? haveX : notHaveX }`,
			args:     ArgMap{"x": true},
			expected: []string{"haveX"},
		},
		{
			input:    `$(x) ${ x ? haveX : notHaveX }`,
			args:     ArgMap{"y": true},
			expected: []string{"notHaveX"},
		},
		{
			input:    `$(x) ${ arg == yay ? itsAYay : notAYay }`,
			args:     ArgMap{"arg": "not yay at all!"},
			expected: []string{"notAYay"},
		},
		{
			input:    `$(x) ${ arg == yay ? itsAYay : notAYay }`,
			args:     ArgMap{"arg": "yay"},
			expected: []string{"itsAYay"},
		},
		{
			input:    `$(x) ${ arg != 2 ? notATwo : two }`,
			args:     ArgMap{"arg": "2"},
			expected: []string{"two"},
		},
		{
			input:    `$(x) ${ arg != 2 ? notATwo : two }`,
			args:     ArgMap{"arg": "1"},
			expected: []string{"notATwo"},
		},
		{
			input:    `$(x) ${json?:--json}`,
			args:     ArgMap{"json": false},
			expected: []string{"--json"},
		},
		{
			input:    `$(x) ${json?--json:}`,
			args:     ArgMap{"json": false},
			expected: nil,
		},
		{
			input:    `$(commander) adapter list [ ${json?--json:} ] more args`,
			args:     ArgMap{"json": true},
			expected: []string{"adapter", "list", "--json", "more", "args"},
		},
		{
			input:    `$(commander) adapter list [ ${json?:--json} ] more args`,
			args:     ArgMap{"json": false},
			expected: []string{"adapter", "list", "--json", "more", "args"},
		},
		{
			input:    `$(commander) adapter list [ ${json?:--json} ] more args`,
			args:     ArgMap{"json": true},
			expected: []string{"adapter", "list", "more", "args"},
		},
		{
			input:    `$(commander) adapter list ${json?:--json} more args`,
			args:     ArgMap{"json": true},
			expected: []string{"adapter", "list", "more", "args"},
		},
		{
			input:    `$(commander) adapter list ${json?:--json} more args`,
			args:     ArgMap{"json": false},
			expected: []string{"adapter", "list", "--json", "more", "args"},
		},
	}

	for i, tt := range tests {
		name := fmt.Sprintf("%03d_%s", i, shortTestName(tt.input))
		t.Run(name, func(t *testing.T) {
			_, got, err := ParseCommandLine(tt.input, tt.args, tt.opts)
			if err != nil {
				t.Fatalf("ParseCommandLine: %v", err)
			}
			if !reflect.DeepEqual(got, tt.expected) {
				t.Fatalf("args mismatch\ngot:  %#v\nwant: %#v", got, tt.expected)
			}
		})
	}
}

func TestParseCommandLine_negativeGroupings(t *testing.T) {
	_, _, err := ParseCommandLine(`$(exe) ( ${a} | ${b} )`, ArgMap{}, nil)
	if err == nil {
		t.Fatal("expected error for empty grouping choice")
	}
}

// shortTestName keeps subtest names readable (full command is still in failure output via t.Run name).
func shortTestName(input string) string {
	const max = 80
	if len(input) <= max {
		return input
	}
	return input[:max] + "…"
}
