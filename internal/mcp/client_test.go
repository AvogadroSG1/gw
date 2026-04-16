package mcp_test

import (
	"encoding/json"
	"errors"
	"sync/atomic"
	"testing"

	"github.com/poconnor/gw/internal/jsonrpc"
	"github.com/poconnor/gw/internal/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInitializeAndCallTool(t *testing.T) {
	var initCalled atomic.Bool

	srv := newMCPTestServer(func(method string, params json.RawMessage) (any, *jsonrpc.Error) {
		switch method {
		case "initialize":
			initCalled.Store(true)
			return map[string]any{"protocolVersion": "2025-03-26"}, nil
		case "tools/call":
			return map[string]any{
				"content": []map[string]any{
					{"type": "text", "text": "hello world"},
				},
				"isError": false,
			}, nil
		default:
			return nil, &jsonrpc.Error{Code: -32601, Message: "method not found"}
		}
	})
	defer srv.Close()

	client := mcp.NewClient(srv.URL, "test@example.com")

	result, err := client.CallTool(t.Context(), "echo", map[string]any{"msg": "hi"})
	require.NoError(t, err)

	assert.True(t, initCalled.Load(), "initialize should have been called")
	assert.Equal(t, "hello world", result.TextContent())
	assert.False(t, result.IsError)
}

func TestSessionReuse(t *testing.T) {
	var initCount atomic.Int64

	srv := newMCPTestServer(func(method string, _ json.RawMessage) (any, *jsonrpc.Error) {
		switch method {
		case "initialize":
			initCount.Add(1)
			return map[string]any{"protocolVersion": "2025-03-26"}, nil
		case "tools/call":
			return map[string]any{
				"content": []map[string]any{
					{"type": "text", "text": "ok"},
				},
				"isError": false,
			}, nil
		default:
			return nil, &jsonrpc.Error{Code: -32601, Message: "method not found"}
		}
	})
	defer srv.Close()

	client := mcp.NewClient(srv.URL, "test@example.com")
	ctx := t.Context()

	_, err := client.CallTool(ctx, "tool1", nil)
	require.NoError(t, err)

	_, err = client.CallTool(ctx, "tool2", nil)
	require.NoError(t, err)

	assert.Equal(t, int64(1), initCount.Load(), "initialize should be called exactly once")
}

func TestConnectionError(t *testing.T) {
	// Point at a port that nothing is listening on.
	client := mcp.NewClient("http://127.0.0.1:1", "test@example.com")

	_, err := client.CallTool(t.Context(), "anything", nil)
	require.Error(t, err)
	assert.True(t, errors.Is(err, mcp.ErrConnection), "expected ErrConnection, got: %v", err)
}

func TestToolCallError(t *testing.T) {
	srv := newMCPTestServer(func(method string, _ json.RawMessage) (any, *jsonrpc.Error) {
		switch method {
		case "initialize":
			return map[string]any{"protocolVersion": "2025-03-26"}, nil
		case "tools/call":
			return nil, &jsonrpc.Error{Code: -32000, Message: "tool exploded"}
		default:
			return nil, &jsonrpc.Error{Code: -32601, Message: "method not found"}
		}
	})
	defer srv.Close()

	client := mcp.NewClient(srv.URL, "test@example.com")

	_, err := client.CallTool(t.Context(), "boom", nil)
	require.Error(t, err)
	assert.True(t, errors.Is(err, mcp.ErrToolCall), "expected ErrToolCall, got: %v", err)
	assert.Contains(t, err.Error(), "tool exploded")
}

func TestToolIsError(t *testing.T) {
	srv := newMCPTestServer(func(method string, _ json.RawMessage) (any, *jsonrpc.Error) {
		switch method {
		case "initialize":
			return map[string]any{"protocolVersion": "2025-03-26"}, nil
		case "tools/call":
			return map[string]any{
				"content": []map[string]any{
					{"type": "text", "text": "permission denied: cannot access calendar"},
				},
				"isError": true,
			}, nil
		default:
			return nil, &jsonrpc.Error{Code: -32601, Message: "method not found"}
		}
	})
	defer srv.Close()

	client := mcp.NewClient(srv.URL, "test@example.com")

	result, err := client.CallTool(t.Context(), "calendar_read", nil)
	require.Error(t, err)
	assert.True(t, errors.Is(err, mcp.ErrToolCall), "expected ErrToolCall, got: %v", err)
	assert.Contains(t, err.Error(), "permission denied")
	// The result is still returned so callers can inspect the full content.
	require.NotNil(t, result)
	assert.True(t, result.IsError)
}

func TestListTools(t *testing.T) {
	srv := newMCPTestServer(func(method string, _ json.RawMessage) (any, *jsonrpc.Error) {
		switch method {
		case "initialize":
			return map[string]any{"protocolVersion": "2025-03-26"}, nil
		case "tools/list":
			return map[string]any{
				"tools": []map[string]any{
					{"name": "gmail_send", "description": "Send an email"},
					{"name": "calendar_list", "description": "List calendar events"},
				},
			}, nil
		default:
			return nil, &jsonrpc.Error{Code: -32601, Message: "method not found"}
		}
	})
	defer srv.Close()

	client := mcp.NewClient(srv.URL, "test@example.com")

	tools, err := client.ListTools(t.Context())
	require.NoError(t, err)
	require.Len(t, tools, 2)

	assert.Equal(t, "gmail_send", tools[0].Name)
	assert.Equal(t, "Send an email", tools[0].Description)
	assert.Equal(t, "calendar_list", tools[1].Name)
}

func TestEmail(t *testing.T) {
	client := mcp.NewClient("http://localhost", "user@corp.com")
	assert.Equal(t, "user@corp.com", client.Email())
}
