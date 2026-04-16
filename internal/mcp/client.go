package mcp

import (
	"context"
	"time"
)

// Client communicates with an MCP server over HTTP+SSE.
// This is a stub that will be fully implemented in Task 5.
type Client struct {
	baseURL string
	timeout time.Duration
}

// NewClient creates an MCP client pointed at the given base URL with the specified timeout.
func NewClient(baseURL string, timeout time.Duration) *Client {
	return &Client{
		baseURL: baseURL,
		timeout: timeout,
	}
}

// Close releases any resources held by the client.
func (c *Client) Close(_ context.Context) error {
	return nil
}
