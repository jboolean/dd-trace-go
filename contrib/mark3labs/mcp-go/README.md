# MCP-Go Integration

This integration provides Datadog tracing for the [mark3labs/mcp-go](https://github.com/mark3labs/mcp-go) library.

## Usage

```go
import (
    mcpgo "github.com/DataDog/dd-trace-go/contrib/mark3labs/mcp-go/v2"
    "github.com/DataDog/dd-trace-go/v2/ddtrace/tracer"
    "github.com/mark3labs/mcp-go/server"
)

func main() {
    tracer.Start()
    // Cleanup internal caches
    defer tracer.Stop()

    // Create Datadog hooks
    ddHooks := mcpgo.NewHooks()
    defer ddHooks.Stop()

    // Add tracing to your existing hooks object
    hooks := &server.Hooks{}
    ddHooks.AddHooks(hooks)

    // Use hooks with your MCP server
    // srv := server.NewMCPServer("my-server", "1.0.0",
    //     server.WithHooks(hooks))
}
```

## Features

The integration automatically traces:
- **Tool calls**: Creates LLMObs tool spans with input/output annotation for all tool invocations
- **Sessions**: Tracks session lifecycle with automatic span cleanup via TTL cache
