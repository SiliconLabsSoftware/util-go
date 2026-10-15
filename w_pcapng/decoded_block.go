/*
Copyright © 2023 Silicon Labs
Author: timotej.ecimovic@silabs.com
*/

// Decoding for the blocks

package w_pcapng

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"reflect"
	"sort"
)

type DecodedBlock map[string]any

// This function reasonably formats the map.
//
// Limitations:
//
//	map should contains only atomic values and submaps.
//	submap should contain only atomic values or arrays.
//
// This is primarily used for configuration lists.
// Do not attempt to use for arbitrary maps.
func (m DecodedBlock) Format() string {
	return formatRecursively(m, "", 0)
}

func formatRecursively(m DecodedBlock, ident string, depth int) string {
	if depth > 20 {
		return fmt.Sprintf("%s<Depth limit reached>", ident)
	}
	var b bytes.Buffer

	// First let's sort the keys
	keys := make([]string, 0)
	for key, _ := range m {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	for _, key := range keys {
		element := m[key]
		if element == nil {
			fmt.Fprintf(&b, "%s%s = nil\n", ident, key)
			continue
		}

		// Iterate over the entire list of entries....
		elementType := reflect.TypeOf(element)
		if elementType.Kind() == reflect.Map {
			fmt.Fprintf(&b, "%s%s = {\n", ident, key)
			submap := element.(map[string]interface{})
			s := formatRecursively(submap, ident+"  ", depth+1)
			fmt.Fprintf(&b, "%s", s)
			fmt.Fprintf(&b, "%s}\n", ident)
		} else if elementType.Kind() == reflect.Slice {
			// If it contains slices, then ....
			var nl string
			s := reflect.ValueOf(element)
			if s.Len() > 0 {
				nl = "\n"
			} else {
				nl = ""
			}
			fmt.Fprintf(&b, "%s%s = [%s", ident, key, nl)
			if elementType.Elem().Kind() == reflect.Uint8 {
				fmt.Fprintf(&b, "%s\n", hex.Dump(element.([]byte)))
			} else {
				for i := 0; i < s.Len(); i++ {
					// ... iterate over elements, printing them out.
					fmt.Fprintf(&b, "%s  %v\n", ident, s.Index(i))
				}
			}
			fmt.Fprintf(&b, "  ]\n")
		} else {
			// It's not a submap, just print out the element
			fmt.Fprintf(&b, "%s%s = %v\n", ident, key, element)
		}
	}
	return b.String()
}
