package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/poconnor/gw/internal/jsonrpc"
	"github.com/poconnor/gw/internal/sse"
)

// Client communicates with an MCP server over HTTP+SSE.
type Client struct {
	httpClient *http.Client
	baseURL    string
	userEmail  string
	maxSSEBuf  int

	mu        sync.Mutex
	sessionID string

	// nextID is an atomic counter for JSON-RPC request IDs.
	nextID atomic.Int64
}

// Option configures a Client.
type Option func(*Client)

// WithTimeout sets the HTTP client timeout.
func WithTimeout(d time.Duration) Option {
	return func(c *Client) {
		c.httpClient.Timeout = d
	}
}

// WithHTTPClient replaces the default HTTP client (useful for testing).
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) {
		c.httpClient = hc
	}
}

// WithMaxSSEBuffer sets the maximum buffer size for SSE parsing.
func WithMaxSSEBuffer(size int) Option {
	return func(c *Client) {
		c.maxSSEBuf = size
	}
}

// NewClient creates an MCP client pointed at the given base URL.
func NewClient(baseURL, userEmail string, opts ...Option) *Client {
	c := &Client{
		httpClient: &http.Client{Timeout: 30 * time.Second},
		baseURL:    strings.TrimRight(baseURL, "/"),
		userEmail:  userEmail,
		maxSSEBuf:  sse.DefaultMaxBuf,
	}
	for _, o := range opts {
		o(c)
	}
	return c
}

// Email returns the user email this client was configured with.
func (c *Client) Email() string {
	return c.userEmail
}

// mcpResponse is the parsed result from an MCP server response.
type mcpResponse struct {
	Result json.RawMessage
}

// ensureSession lazily initializes the MCP session, returning the cached
// session ID. It is safe for concurrent use.
func (c *Client) ensureSession(ctx context.Context) (string, error) {
	c.mu.Lock()
	if c.sessionID != "" {
		sid := c.sessionID
		c.mu.Unlock()
		return sid, nil
	}
	// Release lock before making the network call to avoid holding it for
	// the duration of the HTTP round-trip.
	c.mu.Unlock()

	sid, err := c.initialize(ctx)
	if err != nil {
		return "", err
	}

	c.mu.Lock()
	// Another goroutine may have raced us; prefer the first writer.
	if c.sessionID == "" {
		c.sessionID = sid
	}
	result := c.sessionID
	c.mu.Unlock()

	return result, nil
}

// clearSession invalidates the cached session, forcing re-initialization.
func (c *Client) clearSession() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.sessionID = ""
}

// initialize sends the MCP "initialize" handshake and returns the session ID
// from the Mcp-Session-Id response header.
func (c *Client) initialize(ctx context.Context) (string, error) {
	params := map[string]any{
		"protocolVersion": "2025-03-26",
		"capabilities":    map[string]any{},
		"clientInfo": map[string]string{
			"name":    "gw",
			"version": "0.1.0",
		},
	}

	resp, sid, err := c.postRaw(ctx, "initialize", params, "")
	if err != nil {
		return "", fmt.Errorf("initialize: %w", err)
	}

	if _, err := parseResponse(resp, c.maxSSEBuf); err != nil {
		return "", fmt.Errorf("initialize: %w", err)
	}

	if sid == "" {
		return "", fmt.Errorf("initialize: %w: server did not return Mcp-Session-Id", ErrConnection)
	}
	return sid, nil
}

// postRaw sends a JSON-RPC request and returns the raw HTTP response along
// with any Mcp-Session-Id header value. The caller owns closing resp.Body.
func (c *Client) postRaw(ctx context.Context, method string, params any, sessionID string) (resp *http.Response, mcpSessionID string, err error) {
	id := int(c.nextID.Add(1))
	req := jsonrpc.Request{
		JSONRPC: "2.0",
		ID:      id,
		Method:  method,
		Params:  params,
	}

	body, err := json.Marshal(req)
	if err != nil {
		return nil, "", fmt.Errorf("%w: marshal request: %s", ErrConnection, err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/mcp", bytes.NewReader(body))
	if err != nil {
		return nil, "", fmt.Errorf("%w: build request: %s", ErrConnection, err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json, text/event-stream")
	if sessionID != "" {
		httpReq.Header.Set("Mcp-Session-Id", sessionID)
	}

	httpResp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, "", fmt.Errorf("%w: %s", ErrConnection, err)
	}

	return httpResp, httpResp.Header.Get("Mcp-Session-Id"), nil
}

// doRequest builds a JSON-RPC request, POSTs it to /mcp, and parses the SSE
// (or JSON) response. It returns the JSON-RPC result payload.
func (c *Client) doRequest(ctx context.Context, method string, params any, sessionID string) (*mcpResponse, error) {
	resp, _, err := c.postRaw(ctx, method, params, sessionID)
	if err != nil {
		return nil, err
	}
	return parseResponse(resp, c.maxSSEBuf)
}

// parseResponse reads an HTTP response body and extracts the JSON-RPC result.
// It handles both application/json and text/event-stream content types.
// It always closes resp.Body.
func parseResponse(resp *http.Response, maxSSEBuf int) (*mcpResponse, error) {
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return nil, fmt.Errorf("%w: HTTP %d", ErrAuth, resp.StatusCode)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("%w: HTTP %d: %s", ErrConnection, resp.StatusCode, string(bodyBytes))
	}

	ct := resp.Header.Get("Content-Type")
	var rpcResp jsonrpc.Response

	switch {
	case strings.Contains(ct, "text/event-stream"):
		events, err := sse.ParseWithBuffer(resp.Body, sse.DefaultInitialBuf, maxSSEBuf)
		if err != nil {
			return nil, fmt.Errorf("%w: parse SSE: %s", ErrConnection, err)
		}

		// Find the last "message" event (or untyped event with data).
		var data string
		for _, ev := range events {
			if ev.Type == "message" || ev.Type == "" {
				data = ev.Data
			}
		}
		if data == "" {
			return nil, fmt.Errorf("%w: no message event in SSE response", ErrConnection)
		}

		if err := json.Unmarshal([]byte(data), &rpcResp); err != nil {
			return nil, fmt.Errorf("%w: unmarshal SSE payload: %s", ErrConnection, err)
		}

	default:
		if err := json.NewDecoder(resp.Body).Decode(&rpcResp); err != nil {
			return nil, fmt.Errorf("%w: unmarshal JSON response: %s", ErrConnection, err)
		}
	}

	if rpcResp.Error != nil {
		return nil, rpcResp.Error
	}

	return &mcpResponse{Result: rpcResp.Result}, nil
}
