// Unless explicitly stated otherwise all files in this repository are licensed
// under the Apache License Version 2.0.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2025 Datadog, Inc.

package mcpgo

import (
	"slices"

	"github.com/mark3labs/mcp-go/mcp"
)

// isModelCallable reports whether a tool's _meta permits the model to call it.
// Absent _meta.ui.visibility means model-callable (MCP Apps spec default); a
// visibility list that omits "model" means UI-only and the model should not
// be asked to supply telemetry/intent for it.
func isModelCallable(meta *mcp.Meta) bool {
	if meta == nil {
		return true
	}
	uiMap, ok := meta.AdditionalFields["ui"].(map[string]any)
	if !ok {
		return true
	}
	raw, ok := uiMap["visibility"]
	if !ok {
		return true
	}
	switch v := raw.(type) {
	case []string:
		return slices.Contains(v, "model")
	case []any:
		for _, item := range v {
			if s, ok := item.(string); ok && s == "model" {
				return true
			}
		}
		return false
	default:
		return true
	}
}
