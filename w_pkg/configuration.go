// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_pkg

import (
	"encoding/json"
	"fmt"
)

// InitConfiguration installs path URLs from a combined configuration JSON
// document that contains a top-level "paths" object. It passes that object to
// InitRawConfiguration. Other keys are ignored.
func InitConfiguration(data []byte) error {
	var cfg struct {
		Paths json.RawMessage `json:"paths"`
	}
	if len(data) > 0 {
		if err := json.Unmarshal(data, &cfg); err != nil {
			return fmt.Errorf("parse configuration: %w", err)
		}
	}
	return InitRawConfiguration(cfg.Paths)
}

// InitRawConfiguration installs path URLs from an already-extracted "paths"
// JSON object. Callers that parse a larger configuration document once can
// pass the paths fragment here without re-parsing the whole document.
func InitRawConfiguration(paths json.RawMessage) error {
	var values map[string]string
	if len(paths) > 0 {
		if err := json.Unmarshal(paths, &values); err != nil {
			return fmt.Errorf("parse paths: %w", err)
		}
	}
	InitPaths(values)
	return nil
}
