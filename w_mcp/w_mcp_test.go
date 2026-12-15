// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_mcp

import (
	"encoding/json"
	"testing"
)

func TestToolTypeConstants(t *testing.T) {
	if CreateApplication != "create-application" {
		t.Fatalf("CreateApplication = %q", CreateApplication)
	}
	if BuildApplication != "build-application" {
		t.Fatalf("BuildApplication = %q", BuildApplication)
	}
}

func TestRootMetaJSONRoundTrip(t *testing.T) {
	in := RootMeta{
		Directory:   "roots/demo",
		Name:        "demo",
		Description: "a demo root",
		Apack:       "apack.json",
		Tool: []*ToolMeta{{
			Type:        CreateApplication,
			Name:        "create",
			Description: "creates an application",
			Function: ToolFunction{
				Name: "create_app",
				Args: []ToolFunctionArg{{
					Name:        "name",
					Type:        "string",
					Description: "application name",
				}},
			},
		}},
		Prompt: []*PromptMeta{{
			Name:        "review",
			Role:        "user",
			Description: "review the project",
		}},
		Resource: []*ResourceMeta{{
			Name:        "readme",
			Path:        "README.md",
			Description: "project readme",
		}},
	}

	raw, err := json.Marshal(in)
	if err != nil {
		t.Fatal(err)
	}
	var got RootMeta
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	if got.Name != in.Name || got.Directory != in.Directory || got.Apack != in.Apack {
		t.Fatalf("root fields = %+v", got)
	}
	if len(got.Tool) != 1 || got.Tool[0].Type != CreateApplication || got.Tool[0].Function.Name != "create_app" {
		t.Fatalf("tool = %+v", got.Tool)
	}
	if len(got.Tool[0].Function.Args) != 1 || got.Tool[0].Function.Args[0].Name != "name" {
		t.Fatalf("args = %+v", got.Tool[0].Function.Args)
	}
	if len(got.Prompt) != 1 || got.Prompt[0].Role != "user" {
		t.Fatalf("prompt = %+v", got.Prompt)
	}
	if len(got.Resource) != 1 || got.Resource[0].Path != "README.md" {
		t.Fatalf("resource = %+v", got.Resource)
	}
}
