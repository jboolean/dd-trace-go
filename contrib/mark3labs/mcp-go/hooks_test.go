// Unless explicitly stated otherwise all files in this repository are licensed
// under the Apache License Version 2.0.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2016 Datadog, Inc.

package mcpgo

import (
	"testing"

	"github.com/DataDog/dd-trace-go/v2/ddtrace/mocktracer"
	"github.com/mark3labs/mcp-go/server"
	"github.com/stretchr/testify/assert"
)

func TestNewHooks(t *testing.T) {
	mt := mocktracer.Start()
	defer mt.Stop()

	hooks := NewHooks()
	assert.NotNil(t, hooks)
	assert.NotNil(t, hooks.sessionCache)
	assert.NotNil(t, hooks.toolCache)

	hooks.Stop()
}

func TestAddHooks(t *testing.T) {
	mt := mocktracer.Start()
	defer mt.Stop()

	ddHooks := NewHooks()
	defer ddHooks.Stop()

	serverHooks := &server.Hooks{}
	ddHooks.AddHooks(serverHooks)

	// Verify hooks were added
	assert.Len(t, serverHooks.OnRegisterSession, 1)
	assert.Len(t, serverHooks.OnUnregisterSession, 1)
	assert.Len(t, serverHooks.OnBeforeCallTool, 1)
	assert.Len(t, serverHooks.OnAfterCallTool, 1)
	assert.Len(t, serverHooks.OnError, 1)
}
