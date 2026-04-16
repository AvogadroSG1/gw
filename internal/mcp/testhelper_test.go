package mcp_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"

	"github.com/poconnor/gw/internal/jsonrpc"
)

// mcpHandler is a function that processes a JSON-RPC method and returns the
// result payload (marshaled as the "result" field) or a JSON-RPC error.
type mcpHandler func(method string, params json.RawMessage) (any, *jsonrpc.Error)

// newMCPTestServer creates an httptest.Server that speaks the MCP HTTP+SSE
// protocol. The handler receives decoded JSON-RPC requests and returns either
// a result or an error. The server always sets the Mcp-Session-Id header.
func newMCPTestServer(handler mcpHandler) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "bad body", http.StatusBadRequest)
			return
		}
		defer r.Body.Close()

		var req jsonrpc.Request
		if err := json.Unmarshal(body, &req); err != nil {
			http.Error(w, "bad json", http.StatusBadRequest)
			return
		}

		paramsBytes, err := json.Marshal(req.Params)
		if err != nil {
			http.Error(w, "bad params", http.StatusBadRequest)
			return
		}

		result, rpcErr := handler(req.Method, paramsBytes)

		// Build JSON-RPC response.
		resp := jsonrpc.Response{
			JSONRPC: "2.0",
			ID:      req.ID,
		}

		if rpcErr != nil {
			resp.Error = rpcErr
		} else {
			resultBytes, err := json.Marshal(result)
			if err != nil {
				http.Error(w, "marshal error", http.StatusInternalServerError)
				return
			}
			resp.Result = resultBytes
		}

		respBytes, err := json.Marshal(resp)
		if err != nil {
			http.Error(w, "marshal response error", http.StatusInternalServerError)
			return
		}

		// Always set the session ID header.
		w.Header().Set("Mcp-Session-Id", "test-session-123")

		// Write as SSE.
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)

		fmt.Fprintf(w, "event: message\ndata: %s\n\n", string(respBytes))

		// Flush to ensure the SSE frame is delivered.
		if flusher, ok := w.(http.Flusher); ok {
			flusher.Flush()
		}
	}))
}
