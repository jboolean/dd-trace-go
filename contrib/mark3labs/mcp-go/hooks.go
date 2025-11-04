// Unless explicitly stated otherwise all files in this repository are licensed
// under the Apache License Version 2.0.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2016 Datadog, Inc.

package mcpgo // import "github.com/DataDog/dd-trace-go/contrib/mark3labs/mcp-go/v2"

import (
	"context"
	"encoding/json"
	"time"

	"github.com/DataDog/dd-trace-go/v2/instrumentation"
	"github.com/DataDog/dd-trace-go/v2/llmobs"

	"github.com/jellydator/ttlcache/v3"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

var instr *instrumentation.Instrumentation

func init() {
	instr = instrumentation.Load(instrumentation.PackageMark3LabsMcpGo)
}

// Hooks provides Datadog tracing for MCP servers.
type Hooks struct {
	toolCache *ttlcache.Cache[any, *llmobs.ToolSpan]
}

// NewHooks creates hooks for tracing MCP tool calls.
func NewHooks() *Hooks {
	toolCache := ttlcache.New[any, *llmobs.ToolSpan](
		ttlcache.WithTTL[any, *llmobs.ToolSpan](5 * time.Minute),
	)
	toolCache.OnEviction(func(ctx context.Context, reason ttlcache.EvictionReason, item *ttlcache.Item[any, *llmobs.ToolSpan]) {
		if span := item.Value(); span != nil {
			if reason == ttlcache.EvictionReasonExpired {
				span.Finish()
			}
		}
	})
	go toolCache.Start()

	return &Hooks{
		toolCache: toolCache,
	}
}

// AddHooks adds Datadog tracing hooks to an existing server.Hooks object.
func (h *Hooks) AddHooks(hooks *server.Hooks) {
	// Add tool call hooks
	hooks.AddBeforeCallTool(h.onBeforeCallTool)
	hooks.AddAfterCallTool(h.onAfterCallTool)

	// Add error hook for tool errors
	hooks.AddOnError(h.onError)
}

// onBeforeCallTool is called before a tool is executed.
func (h *Hooks) onBeforeCallTool(ctx context.Context, id any, request *mcp.CallToolRequest) {
	toolSpan, _ := llmobs.StartToolSpan(ctx, request.Params.Name)
	h.toolCache.Set(id, toolSpan, ttlcache.DefaultTTL)
}

// onAfterCallTool is called after a tool is successfully executed.
func (h *Hooks) onAfterCallTool(ctx context.Context, id any, request *mcp.CallToolRequest, result *mcp.CallToolResult) {
	if item := h.toolCache.Get(id); item != nil {
		span := item.Value()
		if span != nil {
			inputJSON, _ := json.Marshal(request)
			var outputText string
			if result != nil {
				resultJSON, _ := json.Marshal(result)
				outputText = string(resultJSON)
			}

			span.AnnotateTextIO(string(inputJSON), outputText)
			span.Finish()
		}
		h.toolCache.Delete(id)
	}
}

// onError is called when an error occurs during request handling.
func (h *Hooks) onError(ctx context.Context, id any, method mcp.MCPMethod, message any, err error) {
	// Only handle tool call errors
	if method == mcp.MethodToolsCall {
		if item := h.toolCache.Get(id); item != nil {
			span := item.Value()
			if span != nil {
				if request, ok := message.(*mcp.CallToolRequest); ok {
					inputJSON, _ := json.Marshal(request)
					span.AnnotateTextIO(string(inputJSON), err.Error())
				}
				span.Finish(llmobs.WithError(err))
			}
			h.toolCache.Delete(id)
		}
	}
}

// Stop stops the background cleanup goroutines.
func (h *Hooks) Stop() {
	h.toolCache.Stop()
}
