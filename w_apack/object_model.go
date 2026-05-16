/*
Copyright © 2026 Silicon Labs

Package w_apack defines types for the APACK object model.
*/
package w_apack

import (
	"fmt"
	"strings"

	"github.com/SiliconLabsSoftware/util-go/w_go"
	"github.com/tidwall/gjson"
)

type AdapterPack struct {
	apackJsonPath string // This is always present and contains data used to try to read apack, even if it's invalid.
	isValid       bool   // True when apack.json was parsed successfully; false otherwise. Remaining data is trusted only when this is true.

	apackId        string
	apackDirectory string

	apackJson          ApackJson
	linkedAdapterPacks []AdapterPack
}

type AdapterPackRegistry struct {
	apacks []AdapterPack // All loaded toplevel adapter packs. This does not include linked apacks. Just the ones that were explicitely loaded.
}

// Parsed apack.json root as gjson.Result for unstructured access (Query with .Get, etc.).
type ApackJson struct {
	gjson.Result
}

func (ap *AdapterPack) HasLinks() bool {
	return len(ap.linkedAdapterPacks) > 0
}

func (ap *AdapterPack) String(noEmoji bool) string {
	var sb strings.Builder

	var validString string
	if ap.isValid {
		validString = w_go.EmojiPackage.Emoji(noEmoji)
	} else {
		validString = w_go.EmojiOneWayStreet.Emoji(noEmoji)
	}
	sb.WriteString(fmt.Sprintf("%s Adapter Pack: %s\n", validString, ap.apackId))
	sb.WriteString(fmt.Sprintf("  %s JSON path: %s\n", w_go.EmojiSubtree.Emoji(noEmoji), ap.apackJsonPath))
	sb.WriteString(fmt.Sprintf("  %s directory: %s\n", w_go.EmojiSubtree.Emoji(noEmoji), ap.apackDirectory))
	sb.WriteString(fmt.Sprintf("  %s has links: %t\n", w_go.EmojiSubtree.Emoji(noEmoji), ap.HasLinks()))

	if ap.HasLinks() {
		sb.WriteString(fmt.Sprintf("  %s link count: %d\n", w_go.EmojiSubtree.Emoji(noEmoji), len(ap.linkedAdapterPacks)))

		// Now write subtrees for linked apacks, if any.
		for _, linked := range ap.linkedAdapterPacks {
			sb.WriteString(linked.String(noEmoji))
		}
	}

	return sb.String()
}
