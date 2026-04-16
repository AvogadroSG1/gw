package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/poconnor/gw/internal/jsonrpc"
)

// CallTool invokes an MCP tool by name with the given arguments. It handles
// session initialization, JSON-RPC errors, and one retry on session expiry.
func (c *Client) CallTool(ctx context.Context, tool string, args map[string]any) (*ToolResult, error) {
	sid, err := c.ensureSession(ctx)
	if err != nil {
		return nil, err
	}

	result, err := c.callToolOnce(ctx, tool, args, sid)
	if err != nil {
		// If the result was populated (e.g. isError=true), return it
		// alongside the error so callers can inspect content.
		if result != nil {
			return result, err
		}

		// Retry once if the error looks like a stale session (JSON-RPC
		// error from server, not a transport failure).
		var rpcErr *jsonrpc.Error
		if errors.As(err, &rpcErr) {
			c.clearSession()
			sid2, err2 := c.ensureSession(ctx)
			if err2 != nil {
				return nil, err2
			}
			return c.callToolOnce(ctx, tool, args, sid2)
		}
		return nil, err
	}
	return result, nil
}

// callToolOnce performs a single tools/call request without retry logic.
func (c *Client) callToolOnce(ctx context.Context, tool string, args map[string]any, sessionID string) (*ToolResult, error) {
	params := map[string]any{
		"name":      tool,
		"arguments": args,
	}

	resp, err := c.doRequest(ctx, "tools/call", params, sessionID)
	if err != nil {
		var rpcErr *jsonrpc.Error
		if errors.As(err, &rpcErr) {
			return nil, fmt.Errorf("%w: %s", ErrToolCall, rpcErr.Message)
		}
		return nil, err
	}

	var result ToolResult
	if err := json.Unmarshal(resp.Result, &result); err != nil {
		return nil, fmt.Errorf("%w: unmarshal tool result: %s", ErrConnection, err)
	}

	if result.IsError {
		return &result, fmt.Errorf("%w: %s", ErrToolCall, result.TextContent())
	}

	return &result, nil
}

// toolsListResult is the envelope for a tools/list response.
type toolsListResult struct {
	Tools []Tool `json:"tools"`
}

// ListTools returns all tools available on the MCP server.
func (c *Client) ListTools(ctx context.Context) ([]Tool, error) {
	sid, err := c.ensureSession(ctx)
	if err != nil {
		return nil, err
	}

	resp, err := c.doRequest(ctx, "tools/list", map[string]any{}, sid)
	if err != nil {
		var rpcErr *jsonrpc.Error
		if errors.As(err, &rpcErr) {
			return nil, fmt.Errorf("%w: %s", ErrToolCall, rpcErr.Message)
		}
		return nil, err
	}

	var list toolsListResult
	if err := json.Unmarshal(resp.Result, &list); err != nil {
		return nil, fmt.Errorf("%w: unmarshal tools list: %s", ErrConnection, err)
	}

	return list.Tools, nil
}
