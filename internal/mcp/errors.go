package mcp

import "errors"

// Sentinel errors for MCP operations.
var (
	// ErrConnection indicates a failure to connect to the MCP server.
	ErrConnection = errors.New("mcp: connection failed")

	// ErrAuth indicates an authentication or authorization failure.
	ErrAuth = errors.New("mcp: authentication failed")

	// ErrToolCall indicates the MCP server returned an error from a tool invocation.
	ErrToolCall = errors.New("mcp: tool call failed")

	// ErrUsage indicates incorrect usage of the CLI (missing args, bad flags).
	ErrUsage = errors.New("mcp: usage error")
)
