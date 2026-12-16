// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_mcp

type RootMeta struct {
	Directory   string          `json:"directory"`
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Apack       string          `json:"apack"`
	Tool        []*ToolMeta     `json:"tool"`
	Prompt      []*PromptMeta   `json:"prompt"`
	Resource    []*ResourceMeta `json:"resource"`
}

type ToolFunctionArg struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	Description string `json:"description"`
}

type ToolFunction struct {
	Name string            `json:"name"`
	Args []ToolFunctionArg `json:"args"`
}
type ToolMeta struct {
	Type        ToolType     `json:"type"`
	Name        string       `json:"name"`
	Description string       `json:"description"`
	Function    ToolFunction `json:"function"`
}

type PromptMeta struct {
	Name        string `json:"name"`
	Role        string `json:"role"`
	Description string `json:"description"`
}

type ResourceMeta struct {
	Name        string `json:"name"`
	Path        string `json:"path"`
	Description string `json:"description"`
}

type McpContext struct {
	Name        string
	Description string
	Version     string
	Roots       []*RootMeta
}

type ToolType string

const (
	CreateApplication ToolType = "create-application"
	BuildApplication  ToolType = "build-application"
)
