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
	apackJsonPath  string
	apackDirectory string
	apackId        string
	apackJson      ApackJson
	isValid        bool // True when apack.json was parsed successfully; false otherwise.
	isLink         bool // Some apack.json files are links to other apack.json files. This is true for those.
}

type AdapterPackRegistry struct {
	apacks []AdapterPack // All loaded toplevel adapter packs. This does not include linked apacks. Just the ones that were explicitely loaded.
}

// Parsed apack.json root as gjson.Result for unstructured access (Query with .Get, etc.).
type ApackJson struct {
	gjson.Result
}

func (ap *AdapterPack) String(noEmoji bool) string {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("%s Adapter Pack: %s\n", w_go.EmojiPackage.Emoji(noEmoji), ap.apackId))
	sb.WriteString(fmt.Sprintf("  %s JSON path: %s\n", w_go.EmojiSubtree.Emoji(noEmoji), ap.apackJsonPath))
	sb.WriteString(fmt.Sprintf("  %s directory: %s\n", w_go.EmojiSubtree.Emoji(noEmoji), ap.apackDirectory))
	return sb.String()
}
