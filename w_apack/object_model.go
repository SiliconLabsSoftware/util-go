/*
Copyright © 2026 Silicon Labs

Package w_apack defines types for the APACK object model.
*/
package w_apack

import (
	"github.com/tidwall/gjson"
)

type AiVisibility string

const (
	AiVisibilityDisable     AiVisibility = "disable"
	AiVisibilityRestrictive AiVisibility = "restrictive"
	AiVisibilityPermissive  AiVisibility = "permissive"
)

type ApackPlatform struct {
	os   string
	arch string
}
type AdapterPack struct {
	apackJsonPath string   // This is always present and contains data used to try to read apack, even if it's invalid.
	isValid       bool     // True when apack.json was parsed successfully; false otherwise. Remaining data is trusted only when this is true.
	path          []string // List of relative paths inside the adapter pack for the global PATH string.

	apackId        string
	apackDirectory string

	label        string
	description  string
	aiVisibility AiVisibility

	featureLevel         string
	requiredFeatureLevel string

	apackJson          ApackJson
	linkedAdapterPacks []AdapterPack

	executables []ApackExecutable
	functions   map[string]ApackFunction
	tests       []ApackTest
}

type AdapterPackRegistry struct {
	apacks []AdapterPack // All loaded toplevel adapter packs. This does not include linked apacks. Just the ones that were explicitely loaded.
}

// Parsed apack.json root as gjson.Result for unstructured access (Query with .Get, etc.).
type ApackJson struct {
	gjson.Result
}

type ApackExecutable struct {
	name     string // This is the name how this is in JSON and contains both binary and the platform. Not very useful.
	platform *ApackPlatform
	exe      string   // Name of binary
	lib      []string // Names of libraries required
	arg      []string // Name of default argument that always need to be passed
}

type ApackFunction struct {
	name         string
	cmd          string
	aiVisibility AiVisibility
}

type ApackTest struct {
	name string
}
